package records

import (
	"fmt"
	"os"

	"github.com/MakeNowJust/heredoc"
	"github.com/jsumners/go-zone"
	"github.com/jsumners/porkdns"
	"github.com/jsumners/porkdns/cmd/porkdns/internal/app"
	"github.com/spf13/cobra"
)

func updateRecordCmd(app *app.App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update <fqdn> <id> <records_zone.file>",
		Short: "Update record with id using the specified zone file.",
		Long: heredoc.Doc(`
			Given a record id and a loose zone file, i.e. one parseable
			by https://github.com/jsumners/go-zone, update the record identified
			with the information in the provided zone file.
		`),
		Args: cobra.ExactArgs(3),
		Example: heredoc.Doc(`
			porkdns --dry-run records update example.com 1234 some_record.zone
			porkdns records update example.com 1234 some_record.zone
			porkdns records update example.com 1234 <(echo "foo 300 a 10.0.0.1")
		`),
		RunE: func(cmd *cobra.Command, args []string) error {
			return updateRecord(app.Client, app.ZP, args[0], args[1], args[2], app.DryRun)
		},
	}

	return cmd
}

func updateRecord(
	client *porkdns.Client,
	parser *zone.ZoneParser,
	fqdn string,
	id string,
	file string,
	dryRun bool,
) error {
	fd, err := os.Open(file)
	if err != nil {
		return err
	}
	defer fd.Close()

	z, err := parser.Parse(fd)
	if err != nil {
		return err
	}

	record := z.Records[0]
	recordString := record.String()
	fmt.Print("Adding record: ", recordString)

	res, err := client.UpdateRecord(
		fqdn,
		id,
		porkdns.DnsRecord{
			Name:    record.Name,
			Content: record.Values[0],
			Type:    record.Type,
			Ttl:     record.TTL,
		},
		dryRun,
	)
	if err != nil {
		return fmt.Errorf("failed to create record: %w", err)
	}

	if res.DryRun != nil && *res.DryRun == true {
		fmt.Fprintf(os.Stdout, "%s\n", res.Message)
	} else {
		fmt.Fprintf(os.Stdout, "Record updated: %s\n", res.Status)
	}

	return nil
}
