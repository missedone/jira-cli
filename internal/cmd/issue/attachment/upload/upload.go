package upload

import (
	"fmt"
	"os"
	"path/filepath"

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

	for _, path := range args[1:] {
		if err := uploadFile(client, issueKey, path); err != nil {
			return err
		}
	}
	return nil
}

func uploadFile(client *jira.Client, issueKey, path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()

	info, err := file.Stat()
	if err != nil {
		return err
	}
	if info.IsDir() {
		return fmt.Errorf("jira: %q is a directory", path)
	}

	s := cmdutil.Info(fmt.Sprintf("Uploading %q...", filepath.Base(path)))
	defer s.Stop()

	if _, err := api.ProxyUploadAttachment(client, issueKey, path, file); err != nil {
		return err
	}
	s.Stop()
	cmdutil.Success("Attached %s to %s", filepath.Base(path), issueKey)
	return nil
}
