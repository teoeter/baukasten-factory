// Command factory-api is the web API of the factory: it serves one workspace
// to the web UI over HTTP (ADR-0033). It has no sign-in. It listens on the
// local machine, and takes another address only when the operator names the
// header that their proxy sets to the person (ADR-0036, BR-0703).
package main

import (
	"cmp"
	"context"
	"crypto/sha1"
	"encoding/hex"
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
	"syscall"
	"time"

	"github.com/teoeter/baukasten-factory/api/internal/intents"
	"github.com/teoeter/baukasten-factory/api/internal/notify"
	"github.com/teoeter/baukasten-factory/api/internal/packages"
	"github.com/teoeter/baukasten-factory/api/internal/person"
	"github.com/teoeter/baukasten-factory/api/internal/runs"
	"github.com/teoeter/baukasten-factory/api/internal/server"
	"github.com/teoeter/baukasten-factory/api/internal/store"
	"github.com/teoeter/baukasten-factory/api/internal/view"
)

// options are the flags of the program.
type options struct {
	workspace  string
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
	flags.StringVar(&o.workspace, "workspace", ".", "the workspace to serve")
	flags.StringVar(&o.listen, "listen", "127.0.0.1:8321", "the address to listen on")
	flags.StringVar(&o.userHeader, "user-header", "", "the header that the sign-in proxy of the operator sets to the name of the person")
	flags.StringVar(&o.web, "web", "", "the folder of the built web UI, as `npm run build` writes it to web/dist")
	flags.StringVar(&o.data, "data", "", "the data folder: what each person read and put aside, and what was sent (default: below the configuration folder of the user)")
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
	if info, err := os.Stat(o.workspace); err != nil || !info.IsDir() {
		fmt.Fprintf(stderr, "factory-api: the workspace %s is not a folder. Name the workspace with --workspace.\n", o.workspace)
		return 2
	}
	if o.web != "" {
		if _, err := os.Stat(filepath.Join(o.web, "index.html")); err != nil {
			fmt.Fprintf(stderr, "factory-api: the folder %s has no index.html. Build the web UI with `npm run build` in web/ and name web/dist with --web.\n", o.web)
			return 2
		}
	}

	if serve == nil {
		serve = func(o options) error {
			fmt.Fprintf(stdout, "factory-api serves %s at http://%s\n", o.workspace, o.listen)
			return listen(o)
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
func listen(o options) error {
	workspace, err := filepath.Abs(o.workspace)
	if err != nil {
		return err
	}
	people := person.Resolver{Header: o.userHeader}
	if o.userHeader == "" {
		people.Local = person.FromVersionControl(workspace)
	}
	manager := &runs.Manager{Workspace: workspace}
	data := o.data
	if data == "" {
		if data, err = dataFolder(workspace); err != nil {
			return err
		}
	}
	desk := &notify.Desk{
		Workspace: view.Workspace{Dir: workspace},
		Store:     &store.Store{Dir: data},
		URL:       cmp.Or(o.url, "http://"+o.listen),
		Started:   time.Now(),
		Idle:      manager.Idle,
	}
	if o.chat != "" {
		desk.Chat = notify.Webhook{Address: o.chat}
	}
	s := &server.Server{
		Workspace: view.Workspace{Dir: workspace},
		Person:    people,
		Runs:      manager,
		Intents:   intents.Desk{Workspace: workspace},
		Packages:  packages.Desk{Workspace: workspace, Idle: manager.Idle},
		Notify:    desk,
		Web:       o.web,
	}
	// No limit on the time of an answer: a browser follows a run for hours.
	srv := &http.Server{Addr: o.listen, Handler: s.Handler(), ReadHeaderTimeout: 10 * time.Second}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	// The chat channel is told what waits, also while no browser is open.
	go desk.Run(ctx, postEvery)
	closed := make(chan struct{})
	go func() {
		defer close(closed)
		<-ctx.Done()
		manager.Close()
		_ = srv.Close()
	}()
	err = srv.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		<-closed
		return nil
	}
	return err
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
	sum := sha1.Sum([]byte(workspace))
	return filepath.Join(config, "factory-api", filepath.Base(workspace)+"-"+hex.EncodeToString(sum[:4])), nil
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
