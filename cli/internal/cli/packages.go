package cli

import (
	"cmp"
	"fmt"
	"path/filepath"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/teoeter/baukasten-factory/core/journal"
	"github.com/teoeter/baukasten-factory/core/ops"
	"github.com/teoeter/baukasten-factory/core/report"
	"github.com/teoeter/baukasten-factory/fgc/factory"
)

// packageJSON is one installed package as `factory packages --json` prints
// it.
type packageJSON struct {
	Name        string          `json:"name"`
	Version     string          `json:"version"`
	Description string          `json:"description"`
	Dir         string          `json:"dir"`
	Contract    bool            `json:"contract"`
	Factory     bool            `json:"factory"`
	Requires    []string        `json:"requires"`
	RequiredBy  []string        `json:"required_by"`
	RequiredAt  []string        `json:"required_at"`
	Components  []componentJSON `json:"components"`
	// Runs, Checks and Findings are there for one package only.
	Runs     *int `json:"runs,omitempty"`
	Checks   any  `json:"checks,omitempty"`
	Findings any  `json:"findings,omitempty"`
}

type componentJSON struct {
	ID          string   `json:"id"`
	Type        string   `json:"type"`
	Description string   `json:"description"`
	Threshold   float64  `json:"threshold,omitempty"`
	Steps       []string `json:"steps"`
}

func steps(addrs []factory.Address) []string {
	out := make([]string, len(addrs))
	for i, a := range addrs {
		out[i] = a.String()
	}
	return out
}

func toPackageJSON(p ops.PackageInfo) packageJSON {
	out := packageJSON{
		Name: p.Name, Version: p.Version, Description: p.Description, Dir: p.Dir, Contract: p.Contract, Factory: p.Factory,
		Requires: append([]string{}, p.Requires...), RequiredBy: append([]string{}, p.RequiredBy...), RequiredAt: steps(p.RequiredAt),
		Components: []componentJSON{},
	}
	for _, c := range p.Components {
		out.Components = append(out.Components, componentJSON{ID: c.ID, Type: c.Type, Description: c.Description, Threshold: c.Threshold, Steps: steps(c.Steps)})
	}
	return out
}

func (a App) packagesCmd(opts *options) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "packages [name]",
		Short: "Print the installed packages: what each adds to which step, and what needs it",
		Long: "Print every installed package in the order of the lock file: its components, each with its type and\n" +
			"the steps it sits on, the packages that it requires, and the packages and steps that require it.\n" +
			"Removing a package that is required leaves the factory not valid.\n\n" +
			"With a name, print that package alone, and how its checks did in the recorded runs: how often each\n" +
			"failed, the mean score of a judge against its threshold, and the findings that came back most often.",
		Args: cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			workspace, err := filepath.Abs(opts.workspace)
			if err != nil {
				return err
			}
			var list []ops.PackageInfo
			if sess, invalid := load(opts); invalid == nil {
				list, err = sess.PackageList()
			} else if list, err = ops.Packages(workspace); err == nil {
				// A person repairs a factory that is not valid by its
				// packages, so they are printed all the same.
				fmt.Fprintln(a.Stderr, "warning: the factory is not valid, so no step is named:", invalid)
			}
			if err != nil {
				return err
			}
			if len(args) == 0 {
				if opts.json {
					out := []packageJSON{}
					for _, p := range list {
						out = append(out, toPackageJSON(p))
					}
					return report.JSON(a.Stdout, out)
				}
				for _, p := range list {
					a.printPackage(p)
				}
				return nil
			}

			var one *ops.PackageInfo
			for i := range list {
				if list[i].Name == args[0] {
					one = &list[i]
				}
			}
			if one == nil {
				return fmt.Errorf("no package %q is installed: `factory packages` lists the packages", args[0])
			}
			runs, err := journal.All(workspace)
			if err != nil {
				return err
			}
			numbers := ops.NumbersOf(runs, one.Name)
			if opts.json {
				out := toPackageJSON(*one)
				out.Runs, out.Checks, out.Findings = &numbers.Runs, numbers.Checks, numbers.Findings
				return report.JSON(a.Stdout, out)
			}
			a.printPackage(*one)
			threshold := map[string]float64{}
			for _, c := range one.Components {
				threshold[one.Name+"/"+c.ID] = c.Threshold
			}
			switch {
			case numbers.Runs == 0:
				fmt.Fprintln(a.Stdout, "\nno run was recorded, so the runs have no numbers for this package yet")
			case len(numbers.Checks) == 0:
				fmt.Fprintf(a.Stdout, "\nno check of this package gave a verdict in %d run(s)\n", numbers.Runs)
			default:
				fmt.Fprintf(a.Stdout, "\nin %d run(s):\n", numbers.Runs)
				for _, c := range numbers.Checks {
					line := fmt.Sprintf("    %s failed %d of %d", c.Check, c.Failed, c.Ran)
					if c.MeanScore != nil {
						line += fmt.Sprintf(", mean score %.2f, needs %.2f", *c.MeanScore, threshold[c.Check])
					}
					fmt.Fprintln(a.Stdout, line)
				}
				for _, f := range numbers.Findings {
					fmt.Fprintf(a.Stdout, "    %s: %q came back %d time(s)\n", f.Check, cmp.Or(f.Key, "a finding without a rule"), f.Count)
				}
			}
			return nil
		},
	}
	cmd.AddCommand(a.packagesCommitCmd(opts))
	return cmd
}

// printPackage prints one package with its components.
func (a App) printPackage(p ops.PackageInfo) {
	head := p.Name
	if p.Version != "" {
		head += " " + p.Version
	}
	fmt.Fprintf(a.Stdout, "%s  %s\n", head, p.Dir)
	if p.Description != "" {
		fmt.Fprintf(a.Stdout, "    %s\n", p.Description)
	}
	if p.Factory {
		fmt.Fprintln(a.Stdout, "    ships the factory definition in use")
	}
	if len(p.Requires) > 0 {
		fmt.Fprintf(a.Stdout, "    requires: %s\n", strings.Join(p.Requires, ", "))
	}
	if needs := append(append([]string{}, p.RequiredBy...), steps(p.RequiredAt)...); len(needs) > 0 {
		fmt.Fprintf(a.Stdout, "    required by: %s\n", strings.Join(needs, ", "))
	}
	if !p.Contract {
		fmt.Fprintln(a.Stdout, "    no contract: it adds nothing to a step")
		return
	}
	w := tabwriter.NewWriter(a.Stdout, 0, 0, 2, ' ', 0)
	for _, c := range p.Components {
		kind := c.Type
		if c.Threshold > 0 {
			kind += fmt.Sprintf(", needs %.2f", c.Threshold)
		}
		fmt.Fprintf(w, "    %s\t%s\t%s\n", c.ID, kind, cmp.Or(strings.Join(steps(c.Steps), ", "), "on no step of this factory"))
	}
	_ = w.Flush()
}

func (a App) packagesCommitCmd(opts *options) *cobra.Command {
	var by, message string
	cmd := &cobra.Command{
		Use:   "commit [folder...]",
		Short: "Commit a change of the packages alone, after the package manager made it",
		Long: "Make one commit that holds what a change of the packages wrote: apm.yml, apm.lock.yaml, and the files\n" +
			"that the lock file names as put into the workspace by a package. Name the folder of a package of the\n" +
			"workspace to take it into the commit too, as after `factory pack`. Other changes of the workspace stay as\n" +
			"they are, and nothing is pushed. The author is the person that --by names.\n\n" +
			"The commit is made also when the factory is not valid after the change. Its message says so, and this\n" +
			"command prints the error and ends with exit code 1.",
		RunE: func(_ *cobra.Command, folders []string) error {
			workspace, err := filepath.Abs(opts.workspace)
			if err != nil {
				return err
			}
			saved, err := ops.CommitPackages(workspace, by, message, folders...)
			if err != nil {
				return err
			}
			_, invalid := ops.Open(workspace, opts.factoryFile)
			if opts.json {
				out := struct {
					Commit string   `json:"commit"`
					Files  []string `json:"files"`
					Valid  bool     `json:"valid"`
					Error  string   `json:"error,omitempty"`
				}{Commit: saved.Commit, Files: append([]string{}, saved.Files...), Valid: invalid == nil}
				if invalid != nil {
					out.Error = invalid.Error()
				}
				if err := report.JSON(a.Stdout, out); err != nil {
					return err
				}
			} else if saved.Commit == "" {
				fmt.Fprintln(a.Stdout, "nothing to commit: the files of the package manager did not change, or version control does not keep them")
			} else {
				fmt.Fprintf(a.Stdout, "committed %d file(s) alone as %.12s: %s\n", len(saved.Files), saved.Commit, strings.Join(saved.Files, ", "))
			}
			if invalid != nil {
				return fmt.Errorf("the factory is not valid after this change: %w", invalid)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&by, "by", "", "who changed the packages; the author of the commit (default: the user of version control)")
	cmd.Flags().StringVar(&message, "message", "Change the packages of the factory", "the first line of the message of the commit")
	return cmd
}

func (a App) packCmd(opts *options) *cobra.Command {
	var step, folder string
	var preview bool
	cmd := &cobra.Command{
		Use:   "pack [skill]",
		Short: "Put a skill of the workspace onto a step, through a package of the workspace",
		Long: "Without a skill, print the skills of the workspace that no installed package ships: each folder below\n" +
			".claude/skills that holds a SKILL.md.\n\n" +
			"With a skill and --step, copy the skill into a package of the workspace, by default team-skills/, add it\n" +
			"to the contract of that package as a component that extends the step, and add the package to apm.yml.\n" +
			"The agent of the step then loads the skill. No judge is written: a judge needs a rubric and samples.\n\n" +
			"This command starts no package manager. Run `apm install` after it, then `factory packages commit <folder>`.\n" +
			"With --preview nothing is written, and the entry of the contract is printed. Nothing is written when a\n" +
			"file that packing writes has changes that are not committed, or while a run of the workspace is at work.",
		Args: cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			if len(args) == 0 {
				workspace, err := filepath.Abs(opts.workspace)
				if err != nil {
					return err
				}
				skills, err := ops.Skills(workspace)
				if err != nil {
					return err
				}
				if opts.json {
					type row struct {
						Name        string `json:"name"`
						Description string `json:"description"`
						Dir         string `json:"dir"`
					}
					out := []row{}
					for _, s := range skills {
						out = append(out, row(s))
					}
					return report.JSON(a.Stdout, out)
				}
				if len(skills) == 0 {
					fmt.Fprintf(a.Stdout, "the workspace has no skill that no package ships: a skill is a folder with a SKILL.md below %s\n", ops.SkillsFolder)
					return nil
				}
				for _, s := range skills {
					fmt.Fprintf(a.Stdout, "%s  %s\n", s.Name, s.Dir)
					if s.Description != "" {
						fmt.Fprintf(a.Stdout, "    %s\n", s.Description)
					}
				}
				return nil
			}

			sess, err := load(opts)
			if err != nil {
				return err
			}
			if step == "" {
				return fmt.Errorf("name the step whose agent loads the skill: --step loop/step")
			}
			addr, err := sess.Address("step", step)
			if err != nil {
				return err
			}
			packed, err := sess.Pack(ops.PackRequest{Skill: args[0], Step: *addr, Folder: folder, Preview: preview})
			if err != nil {
				return err
			}
			if opts.json {
				return report.JSON(a.Stdout, struct {
					Package string   `json:"package"`
					Folder  string   `json:"folder"`
					Skill   string   `json:"skill"`
					Step    string   `json:"step"`
					Entry   string   `json:"entry"`
					Files   []string `json:"files"`
					Written bool     `json:"written"`
				}{packed.Package, packed.Folder, packed.Skill, packed.Step.String(), packed.Entry, packed.Files, packed.Written})
			}
			if !packed.Written {
				fmt.Fprintf(a.Stdout, "would write %s\n\n%s", strings.Join(packed.Files, ", "), packed.Entry)
				return nil
			}
			fmt.Fprintf(a.Stdout, "wrote %s\n\n%s\n", strings.Join(packed.Files, ", "), packed.Entry)
			fmt.Fprintf(a.Stdout, "The step loads the skill after the install. Run:\n    apm install\n    factory packages commit %s\n", packed.Folder)
			return nil
		},
	}
	cmd.Flags().StringVar(&step, "step", "", "the step whose agent loads the skill, as loop/step")
	cmd.Flags().StringVar(&folder, "package", "", "the folder of the package of the workspace to write into (default: "+ops.DefaultSkillsPackage+")")
	cmd.Flags().BoolVar(&preview, "preview", false, "write nothing and print the entry of the contract")
	return cmd
}
