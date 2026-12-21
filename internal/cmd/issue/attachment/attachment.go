package attachment

import (
	"github.com/spf13/cobra"

	"github.com/ankitpokhrel/jira-cli/internal/cmd/issue/attachment/download"
	"github.com/ankitpokhrel/jira-cli/internal/cmd/issue/attachment/upload"
)

const helpText = `Attachment command helps you manage issue attachments. See available commands below.`

// NewCmdAttachment is an attachment command.
func NewCmdAttachment() *cobra.Command {
	cmd := cobra.Command{
		Use:     "attachment",
		Short:   "Manage issue attachments",
		Long:    helpText,
		Aliases: []string{"attachments"},
		RunE:    attachment,
	}

	cmd.AddCommand(download.NewCmdDownload())
	cmd.AddCommand(upload.NewCmdUpload())

	return &cmd
}

func attachment(cmd *cobra.Command, _ []string) error {
	return cmd.Help()
}
