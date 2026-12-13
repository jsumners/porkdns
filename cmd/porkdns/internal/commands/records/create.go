package records

import (
	"fmt"
	"os"
	"sync"

	"github.com/MakeNowJust/heredoc"
	"github.com/jsumners/go-zone"
	"github.com/jsumners/porkdns"
	"github.com/jsumners/porkdns/cmd/porkdns/internal/app"
	"github.com/spf13/cobra"
)

func createRecordsCmd(app *app.App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create <fqdn> <records_zone.file>",
		Short: "Create all records listed in the specified zone file.",
		Long: heredoc.Doc(`
			Given a loose zone file, i.e. one parseable by https://github.com/jsumners/go-zone,
			iterate all records therein and add them to the DNS set identified by
			the provided FQDN.

			That is, if you want to add an A record to a domain, provide a file
			that contains a single line like: "foo A 10.0.0.1".
		`),
		Args: cobra.ExactArgs(2),
		Example: heredoc.Doc(`
			porkdns --dry-run records create example.com some_records.zone
			porkdns records create example.com some_records.zone
			porkdns records create example.com <(echo "foo a 10.0.0.1")
		`),
		RunE: func(cmd *cobra.Command, args []string) error {
			return createRecords(app.Client, app.ZP, args[0], args[1], app.DryRun)
		},
	}

	return cmd
}

func createRecords(
	client *porkdns.Client,
	parser *zone.ZoneParser,
	fqdn string,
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

	limiter := make(chan bool, 5)
	wg := sync.WaitGroup{}
	for _, record := range z.Records {
		wg.Add(1)
		go func(r zone.ResourceRecord) {
			defer wg.Done()
			defer func() { <-limiter }()
			limiter <- true

			recordString := r.String()
			fmt.Print("Adding record: ", recordString)

			res, err := client.CreateRecord(
				fqdn,
				porkdns.DnsRecord{
					Name:    record.Name,
					Content: record.Values[0],
					Type:    record.Type,
					Ttl:     record.TTL,
				},
				dryRun,
			)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %s\n", err)
				return
			}

			if res.DryRun != nil && *res.DryRun == true {
				fmt.Fprintf(os.Stdout, "%s\n", res.Message)
			} else {
				fmt.Fprintf(os.Stdout, "Record created: %s\n", res.Id)
			}
		}(record)
	}
	wg.Wait()

	return nil
}
