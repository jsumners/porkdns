package records

import (
	"fmt"

	"github.com/jsumners/porkdns"
	"github.com/jsumners/porkdns/cmd/porkdns/internal/app"
	"github.com/spf13/cobra"
)

func retrieveRecordCmd(app *app.App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "retrieve <fqdn> <id>",
		Short: "Retrieve a specific DNS record by id for a given domain.",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return retrieveRecord(app.Client, args[0], args[1])
		},
	}

	return cmd
}

func retrieveRecord(client *porkdns.Client, fqdn, id string) error {
	records, err := client.GetRecordById(fqdn, id)
	if err != nil {
		return err
	}

	for _, record := range records {
		fmt.Printf(
			"%s\t%d\t%s\t%s\n",
			record.Name,
			record.Ttl,
			record.Type,
			record.Content,
		)
	}

	return nil
}
