package root

import "github.com/spf13/cobra"

type GlobalSwitches struct {
	DebugEnabled bool
	DryRun       bool
	ConfigFile   string
}

// InitFn functions are invoked prior to the command's [cobra.Command.Run]
// function. These functions can set values that will be used within the
// context of the run function. For example, a global app instance's fields
// can be updated ahead of the command being invoked.
type InitFn func() error

func New(switches *GlobalSwitches, initFns ...InitFn) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "porkdns <command> <subcommand> [flags]",
		Short: "Porkbun DNS Client",
		Long:  "Work with the Porkbun DNS service from the command line.",
		PersistentPreRunE: func(*cobra.Command, []string) error {
			for _, initFn := range initFns {
				err := initFn()
				if err != nil {
					return err
				}
			}
			return nil
		},
	}

	cmd.PersistentFlags().StringVarP(
		&switches.ConfigFile,
		"config-file",
		"c",
		"",
		"Set the file from which configuration will be loaded.",
	)

	cmd.PersistentFlags().BoolVarP(
		&switches.DebugEnabled,
		"verbose",
		"v",
		false,
		"Enable verbose/debug logging.",
	)

	cmd.PersistentFlags().BoolVarP(
		&switches.DryRun,
		"dry-run",
		"d",
		false,
		"Use dry-run mode for requests that mutate data.",
	)

	return cmd
}
