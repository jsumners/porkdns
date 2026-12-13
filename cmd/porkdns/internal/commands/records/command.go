package records

import (
	"github.com/MakeNowJust/heredoc"
	"github.com/jsumners/porkdns/cmd/porkdns/internal/app"
	"github.com/spf13/cobra"
)

func New(app *app.App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "records",
		Short: "Work with DNS records.",
		Long: heredoc.Doc(`
			Commands for viewing, creating, updating, and deleting DNS records.
		`),
	}

	cmd.AddCommand(createRecordsCmd(app))
	cmd.AddCommand(deleteRecordCmd(app))
	cmd.AddCommand(listRecordsCmd(app))
	cmd.AddCommand(retrieveRecordCmd(app))
	cmd.AddCommand(updateRecordCmd(app))

	return cmd
}
