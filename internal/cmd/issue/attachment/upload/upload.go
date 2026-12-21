package upload

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/ankitpokhrel/jira-cli/api"
	"github.com/ankitpokhrel/jira-cli/internal/cmdutil"
	"github.com/ankitpokhrel/jira-cli/pkg/jira"
)

const (
	helpText = `Upload attaches one or more local files to a Jira issue.`
	examples = `$ jira issue attachment upload ISSUE-1 ./screenshot.png

# Upload several files
$ jira issue attachment upload ISSUE-1 ./a.png ./b.log`
)

// NewCmdUpload is an attachment upload command.
func NewCmdUpload() *cobra.Command {
	return &cobra.Command{
		Use:     "upload ISSUE-KEY FILE...",
		Short:   "Upload files to an issue",
		Long:    helpText,
		Example: examples,
		Aliases: []string{"add"},
		Annotations: map[string]string{
			"help:args": `ISSUE-KEY	Issue key, eg: ISSUE-1
FILE	Path of a local file to attach`,
		},
		Args: cobra.MinimumNArgs(2),
		RunE: run,
	}
}

func run(cmd *cobra.Command, args []string) error {
	debug, err := cmd.Flags().GetBool("debug")
	if err != nil {
		return err
	}

	issueKey := cmdutil.GetJiraIssueKey(viper.GetString("project.key"), args[0])
	client := api.DefaultClient(debug)

	paths := args[1:]
	if err := validatePaths(paths); err != nil {
		return err
	}

	for i, path := range paths {
		if err := uploadFile(client, issueKey, path); err != nil {
			if i > 0 {
				return fmt.Errorf("%w (already attached: %s)", err, strings.Join(paths[:i], ", "))
			}
			return err
		}
	}
	return nil
}

// validatePaths checks every path first so a bad one does not leave a partial upload.
func validatePaths(paths []string) error {
	for _, path := range paths {
		info, err := os.Stat(path)
		if err != nil {
			return err
		}
		if info.IsDir() {
			return fmt.Errorf("jira: %q is a directory", path)
		}
		// Opening a FIFO blocks and a device never ends.
		if !info.Mode().IsRegular() {
			return fmt.Errorf("jira: %q is not a regular file", path)
		}
		// Stat does not check permissions; opening does.
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		_ = f.Close()
	}
	return nil
}

func uploadFile(client *jira.Client, issueKey, path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()

	s := cmdutil.Info(fmt.Sprintf("Uploading %q...", filepath.Base(path)))
	defer s.Stop()

	if _, err := api.ProxyUploadAttachment(client, issueKey, path, file); err != nil {
		return err
	}
	s.Stop()
	cmdutil.Success("Attached %s to %s", filepath.Base(path), issueKey)
	return nil
}
