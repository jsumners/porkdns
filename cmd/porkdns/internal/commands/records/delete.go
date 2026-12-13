package records

import (
	"fmt"

	"github.com/MakeNowJust/heredoc"
	"github.com/jsumners/porkdns"
	"github.com/jsumners/porkdns/cmd/porkdns/internal/app"
	"github.com/spf13/cobra"
)

func deleteRecordCmd(app *app.App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete <fqdn> <id>",
		Short: "Delete record in FQDN with id.",
		Args:  cobra.ExactArgs(2),
		Example: heredoc.Doc(`
			porkdns --dry-run records delete example.com 1234
			porkdns records delete example.com 1234
		`),
		RunE: func(cmd *cobra.Command, args []string) error {
			return deleteRecord(app.Client, args[0], args[1], app.DryRun)
		},
	}

	return cmd
}

func deleteRecord(
	client *porkdns.Client,
	fqdn string,
	id string,
	dryRun bool,
) error {
	err := client.DeleteRecord(fqdn, id, dryRun)
	if err != nil {
		return err
	}

	fmt.Println("Record deleted.")
	return nil
}
