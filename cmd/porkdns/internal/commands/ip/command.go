package ip

import (
	"fmt"

	"github.com/jsumners/porkdns"
	"github.com/jsumners/porkdns/cmd/porkdns/internal/app"
	"github.com/spf13/cobra"
)

func New(app *app.App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "ip",
		Short: "Echo the IP address the Porkbun API sees when receiving your request.",
		Args:  cobra.ExactArgs(0),
		RunE: func(cmd *cobra.Command, args []string) error {
			return getIp(app.Client)
		},
	}

	return cmd
}

func getIp(client *porkdns.Client) error {
	ip, err := client.GetIp()
	if err != nil {
		return err
	}
	fmt.Println("IP address:", ip)
	return nil
}
