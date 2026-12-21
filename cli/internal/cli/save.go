package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/teoeter/baukasten-factory/core/ops"
	"github.com/teoeter/baukasten-factory/core/report"
)

func (a App) saveCmd(opts *options) *cobra.Command {
	var by, message, from string
	cmd := &cobra.Command{
		Use:   "save <file>",
		Short: "Commit a settings file of the workspace alone, as you edited it or with new content",
		Long: "Keep a settings file at the root of the workspace, such as notifications.json, as one commit that holds\n" +
			"that file alone, with the person that --by names as author. Other changes of the workspace stay as they are,\n" +
			"and nothing is pushed.\n\n" +
			"Without --from the file is committed as it is: you edited it by hand. With --from the content of that file,\n" +
			"or of standard input for `-`, is written first. Then nothing is written over changes of the file that are not\n" +
			"committed. Nothing is written while a run of the workspace is at work.\n\n" +
			"The factory checks nothing in the file. It does not save factory.yaml, runner.yaml, apm.yml or apm.lock.yaml:\n" +
			"use `factory limits` for the cost limits and `factory packages commit` for the packages.",
		Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			workspace, err := filepath.Abs(opts.workspace)
			if err != nil {
				return err
			}
			var content []byte
			switch from {
			case "":
			case "-":
				if content, err = io.ReadAll(os.Stdin); err != nil {
					return err
				}
			default:
				if content, err = os.ReadFile(from); err != nil {
					return err
				}
			}
			if from != "" && content == nil {
				content = []byte{}
			}
			saved, err := ops.SaveFile(workspace, args[0], content, by, message)
			if err != nil {
				return err
			}
			if opts.json {
				return report.JSON(a.Stdout, struct {
					File   string `json:"file"`
					Commit string `json:"commit"`
				}{saved.File, saved.Commit})
			}
			if saved.Commit == "" {
				fmt.Fprintf(a.Stdout, "%s has nothing to commit: it did not change, or version control does not keep it\n", saved.File)
				return nil
			}
			fmt.Fprintf(a.Stdout, "committed %s alone as %.12s\n", saved.File, saved.Commit)
			return nil
		},
	}
	cmd.Flags().StringVar(&by, "by", "", "who saves the file; the author of the commit (default: the user of version control)")
	cmd.Flags().StringVar(&message, "message", "Save a settings file of the factory", "the first line of the message of the commit")
	cmd.Flags().StringVar(&from, "from", "", "a file whose content is written to the settings file first; - reads standard input")
	return cmd
}
