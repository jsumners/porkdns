package records

import (
	"fmt"

	"github.com/jsumners/porkdns"
	"github.com/jsumners/porkdns/cmd/porkdns/internal/app"
	"github.com/spf13/cobra"
)

func listRecordsCmd(app *app.App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list <fqdn>",
		Short: "Retrieve DNS records for a given domain.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return listRecords(app.Client, args[0])
		},
	}

	return cmd
}

func listRecords(client *porkdns.Client, fqdn string) error {
	records, err := client.GetDomainRecords(fqdn)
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
