// Command factory-api is the web API of the factory: it serves workspaces
// to the web UI over HTTP (ADR-0033): the ones that the operator names, and
// the ones that a person opens in the file view of the web UI (ADR-0069).
// It has no sign-in. It listens on the local machine, and takes another
// address only when the operator names the header that their proxy sets to
// the person (ADR-0036, BR-0703).
package main

import (
	"cmp"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/teoeter/baukasten-factory/api/internal/intents"
	"github.com/teoeter/baukasten-factory/api/internal/notify"
	"github.com/teoeter/baukasten-factory/api/internal/packages"
	"github.com/teoeter/baukasten-factory/api/internal/person"
	"github.com/teoeter/baukasten-factory/api/internal/places"
	"github.com/teoeter/baukasten-factory/api/internal/runs"
	"github.com/teoeter/baukasten-factory/api/internal/server"
	"github.com/teoeter/baukasten-factory/api/internal/store"
	"github.com/teoeter/baukasten-factory/api/internal/view"
)

// options are the flags of the program.
type options struct {
	// workspaces is every workspace that the operator named, in their
	// order (ADR-0066). A path without a workspace means the first. It is
	// empty when the operator named none: people then open the workspaces
	// in the web UI (ADR-0069).
	workspaces []string
	// browse is the root of the file view: a person opens a workspace only
	// below it. Empty means the default of rootOf.
	browse string
	// runsFolder is where run workspaces are made. Empty means beside the
	// root of each repository.
	runsFolder string
	listen     string
	userHeader string
	web        string
	// data is the data folder, chat the address of the chat channel, and
	// url what a link in a message starts with.
	data string
	chat string
	url  string
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, nil))
}

// run reads the flags, checks them and starts the server. serve stands in
// for the server in a test; nil means the real one. The exit codes are those
// of the command factory: 0 for a clean end, 1 for a failure, 2 for a
// configuration that cannot be used.
func run(args []string, stdout, stderr io.Writer, serve func(options) error) int {
	var o options
	flags := flag.NewFlagSet("factory-api", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Func("workspace", "a workspace to serve; give it once for each workspace. A path without a workspace means the first (default: none, and people open the workspaces in the web UI)", func(dir string) error {
		o.workspaces = append(o.workspaces, dir)
		return nil
	})
	flags.StringVar(&o.browse, "browse", "", "the folder below which a person may open a workspace in the web UI (default: the home folder of the user on the local machine, and none on an address that other machines reach)")
	flags.StringVar(&o.runsFolder, "runs-folder", "", "where run workspaces are made (default: a folder beside the root of each repository, named after it with -runs at its end)")
	flags.StringVar(&o.listen, "listen", "127.0.0.1:8321", "the address to listen on")
	flags.StringVar(&o.userHeader, "user-header", "", "the header that the sign-in proxy of the operator sets to the name of the person")
	flags.StringVar(&o.web, "web", "", "the folder of the built web UI, as `npm run build` writes it to web/dist")
	flags.StringVar(&o.data, "data", "", "the data folder: what each person read and put aside, and what was sent. With more than one workspace each gets a folder of its own below it (default: below the configuration folder of the user)")
	flags.StringVar(&o.chat, "chat-webhook", os.Getenv("FACTORY_CHAT_WEBHOOK"), "the address of a chat channel that takes a message as JSON with one text (default: $FACTORY_CHAT_WEBHOOK)")
	flags.StringVar(&o.url, "url", "", "where people reach the web UI: what a link in a message starts with (default: the address it listens on)")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if o.chat != "" {
		if at, err := url.Parse(o.chat); err != nil || (at.Scheme != "https" && at.Scheme != "http") || at.Host == "" {
			// The address is a secret of the operator: it is not printed.
			fmt.Fprintln(stderr, "factory-api: the address of the chat channel is not an http or https address. Name it with --chat-webhook or in FACTORY_CHAT_WEBHOOK.")
			return 2
		}
	}

	if !local(o.listen) && o.userHeader == "" {
		fmt.Fprintf(stderr, "factory-api: %s can be reached from other machines, and nothing names the person of a request. Put a sign-in proxy in front and name its header with --user-header, or listen on 127.0.0.1.\n", o.listen)
		return 2
	}
	seen := map[string]bool{}
	for _, dir := range o.workspaces {
		if info, err := os.Stat(dir); err != nil || !info.IsDir() {
			fmt.Fprintf(stderr, "factory-api: the workspace %s is not a folder. Name the workspace with --workspace.\n", dir)
			return 2
		}
		abs, err := filepath.Abs(dir)
		if err != nil || seen[abs] {
			fmt.Fprintf(stderr, "factory-api: the workspace %s is named twice. Name each workspace once.\n", dir)
			return 2
		}
		seen[abs] = true
	}
	if o.browse != "" {
		if info, err := os.Stat(o.browse); err != nil || !info.IsDir() {
			fmt.Fprintf(stderr, "factory-api: the root of the file view %s is not a folder. Name a folder with --browse.\n", o.browse)
			return 2
		}
	}
	if o.web != "" {
		if _, err := os.Stat(filepath.Join(o.web, "index.html")); err != nil {
			fmt.Fprintf(stderr, "factory-api: the folder %s has no index.html. Build the web UI with `npm run build` in web/ and name web/dist with --web.\n", o.web)
			return 2
		}
	}

	if serve == nil {
		serve = func(o options) error {
			return listen(o, stdout, stderr)
		}
	}
	if err := serve(o); err != nil {
		fmt.Fprintf(stderr, "factory-api: %v\n", err)
		return 1
	}
	return 0
}

// listen serves until the program is stopped. A run that this program
// started is interrupted then, and its record says so: it can be continued.
func listen(o options, stdout, stderr io.Writer) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	site, err := build(ctx, o, stderr)
	if err != nil {
		return err
	}
	var served []string
	for _, home := range site.List() {
		served = append(served, home.Workspace.Dir)
	}
	if len(served) == 0 {
		fmt.Fprintf(stdout, "factory-api serves no workspace yet at http://%s: open one in the web UI\n", o.listen)
	} else {
		fmt.Fprintf(stdout, "factory-api serves %s at http://%s\n", strings.Join(served, ", "), o.listen)
	}
	// No limit on the time of an answer: a browser follows a run for hours.
	srv := &http.Server{Addr: o.listen, Handler: site.Handler(), ReadHeaderTimeout: 10 * time.Second}

	closed := make(chan struct{})
	go func() {
		defer close(closed)
		<-ctx.Done()
		for _, home := range site.List() {
			home.Stop()
		}
		_ = srv.Close()
	}()
	err = srv.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		<-closed
		return nil
	}
	return err
}

// build makes the list of the workspaces that the program serves: first the
// ones that the operator named, then the ones that people opened before,
// as the data folder keeps them (ADR-0069). A kept folder that is gone, or
// that is no longer below the root of the file view, is left out, and
// stderr says so. What runs for a workspace ends with ctx.
func build(ctx context.Context, o options, stderr io.Writer) (*server.Site, error) {
	start, _ := os.Getwd()
	desk := places.New(rootOf(o), start, listFile(o))
	people := person.Resolver{Header: o.userHeader}
	if o.userHeader == "" {
		// No workspace says who the person is: git says it for the folder
		// that the program started in.
		people.Local = person.FromVersionControl(start)
	}
	site := &server.Site{Places: desk, Person: people, Web: o.web}
	site.Open = func(dir string) (*server.Server, error) {
		return homeOf(ctx, o, dir, false)
	}
	served := map[string]bool{}
	for _, dir := range o.workspaces {
		workspace, err := filepath.Abs(dir)
		if err != nil {
			return nil, err
		}
		home, err := homeOf(ctx, o, workspace, true)
		if err != nil {
			return nil, err
		}
		site.Homes = append(site.Homes, home)
		if resolved, err := places.Resolve(workspace); err == nil {
			served[resolved] = true
		}
	}
	for _, dir := range desk.Kept() {
		resolved, err := places.Resolve(dir)
		info, statErr := os.Stat(dir)
		switch {
		case err != nil || statErr != nil || !info.IsDir():
			fmt.Fprintf(stderr, "factory-api: the workspace %s, which a person opened, is no folder now. It is left out.\n", dir)
			continue
		case served[resolved]:
			continue
		case !desk.Below(resolved):
			fmt.Fprintf(stderr, "factory-api: the workspace %s, which a person opened, is not below the folder that the web UI may browse. It is left out: name that folder with --browse, or the workspace with --workspace.\n", dir)
			continue
		}
		home, err := homeOf(ctx, o, resolved, false)
		if err != nil {
			return nil, err
		}
		site.Homes = append(site.Homes, home)
		served[resolved] = true
	}
	return site, nil
}

// rootOf names the root of the file view: the folder that the operator
// named, or on the local machine the home folder of the user. On an
// address that other machines reach there is none unless the operator
// names one, and the file view is off (BR-0710).
func rootOf(o options) string {
	if o.browse != "" {
		if abs, err := filepath.Abs(o.browse); err == nil {
			return abs
		}
		return o.browse
	}
	if !local(o.listen) {
		return ""
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return home
}

// listFile names the file that keeps the workspaces that people opened:
// workspaces.json in the data folder that the operator named, or below the
// configuration folder of the user. Empty means the list is not kept.
func listFile(o options) string {
	if o.data != "" {
		return filepath.Join(o.data, "workspaces.json")
	}
	config, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(config, "factory-api", "workspaces.json")
}

// homeOf builds what serves one workspace: its server, with the manager of
// its runs and the desk of its notifications. named says the operator named
// the workspace. The loop that posts to the chat channel starts here, also
// while no browser is open, and ends with ctx or with Stop of the server.
func homeOf(ctx context.Context, o options, workspace string, named bool) (*server.Server, error) {
	people := person.Resolver{Header: o.userHeader}
	if o.userHeader == "" {
		people.Local = person.FromVersionControl(workspace)
	}
	manager := &runs.Manager{Workspace: workspace, RunsFolder: o.runsFolder}
	data, err := dataOf(o, workspace, named)
	if err != nil {
		return nil, err
	}
	// A link of a message names its workspace. The first workspace that the
	// operator named keeps the address without one, as before.
	link := cmp.Or(o.url, "http://"+o.listen)
	if first := named && len(o.workspaces) > 0 && sameFolder(o.workspaces[0], workspace); !first {
		link += "/w/" + view.Workspace{Dir: workspace}.ID()
	}
	desk := &notify.Desk{
		Workspace: view.Workspace{Dir: workspace},
		Store:     &store.Store{Dir: data},
		URL:       link,
		Started:   time.Now(),
		Idle:      manager.Idle,
	}
	if o.chat != "" {
		desk.Chat = notify.Webhook{Address: o.chat}
	}
	work, end := context.WithCancel(ctx)
	go desk.Run(work, postEvery)
	return &server.Server{
		Workspace: view.Workspace{Dir: workspace},
		Person:    people,
		Runs:      manager,
		Intents:   intents.Desk{Workspace: workspace},
		Packages:  packages.Desk{Workspace: workspace, Idle: manager.Idle},
		Notify:    desk,
		Web:       o.web,
		Named:     named,
		// Closing the workspace ends its loop and interrupts the runs that
		// this program started there. Their records say so.
		Stop: sync.OnceFunc(func() {
			end()
			manager.Close()
		}),
	}, nil
}

// sameFolder reports whether two paths name one folder.
func sameFolder(a, b string) bool {
	one, err := filepath.Abs(a)
	if err != nil {
		return false
	}
	other, err := filepath.Abs(b)
	return err == nil && one == other
}

// dataOf names the data folder of a workspace. One workspace that the
// operator named has the folder that the operator named. Every other
// workspace has a folder of its own below it, named by the id of the
// workspace: one of several that the operator named, and each that a
// person opened.
func dataOf(o options, workspace string, named bool) (string, error) {
	switch {
	case o.data == "":
		return dataFolder(workspace)
	case named && len(o.workspaces) == 1:
		return o.data, nil
	}
	return filepath.Join(o.data, view.Workspace{Dir: workspace}.ID()), nil
}

// postEvery is how often the records are read for the chat channel.
const postEvery = 15 * time.Second

// dataFolder gives the default data folder of a workspace: below the
// configuration folder of the user, in a folder of its own for each
// workspace, so that two workspaces of the same name do not share it
// (ADR-0037).
func dataFolder(workspace string) (string, error) {
	config, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("the data folder has no default on this machine: name one with --data (%w)", err)
	}
	return filepath.Join(config, "factory-api", view.Workspace{Dir: workspace}.ID()), nil
}

// local reports whether only this machine reaches addr.
func local(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
