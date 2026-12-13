package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/jsumners/go-zone"
	"github.com/jsumners/porkdns"
	"github.com/jsumners/porkdns/cmd/porkdns/internal/app"
	"github.com/jsumners/porkdns/cmd/porkdns/internal/commands/conf"
	"github.com/jsumners/porkdns/cmd/porkdns/internal/commands/ip"
	"github.com/jsumners/porkdns/cmd/porkdns/internal/commands/records"
	"github.com/jsumners/porkdns/cmd/porkdns/internal/commands/root"
	"github.com/jsumners/porkdns/cmd/porkdns/internal/config"
)

var cliApp *app.App
var switches *root.GlobalSwitches

func main() {
	switches = &root.GlobalSwitches{}
	cliApp = &app.App{
		Config: config.New(),
	}
	cmd := root.New(
		switches,
		initConfig,
		initDryRun,
		initZoneParser,
		validateConfig,
		createClient,
	)
	cmd.AddCommand(conf.New(cliApp))
	cmd.AddCommand(ip.New(cliApp))
	cmd.AddCommand(records.New(cliApp))

	err := cmd.Execute()
	if err != nil {
		fmt.Fprintf(
			os.Stderr,
			"could not execute command: %s\n",
			err,
		)
		os.Exit(1)
	}
}

func initConfig() error {
	return cliApp.Config.ReadConfig(switches.ConfigFile)
}

func initDryRun() error {
	cliApp.DryRun = switches.DryRun
	return nil
}

func initZoneParser() error {
	// TODO: support adding ZoneParser options
	zp, err := zone.NewZoneParser()
	if err != nil {
		return err
	}
	cliApp.ZP = zp
	return nil
}

func validateConfig() error {
	ok, errs := cliApp.Config.ValidateConfig()
	if ok {
		return nil
	}
	return errors.Join(errs...)
}

func createClient() error {
	clientOpts := make([]porkdns.Option, 0)

	apiKeyOpt := porkdns.WithApiKey(cliApp.Config.GetString("api_key"))
	secretKeyOpt := porkdns.WithSecretApiKey(cliApp.Config.GetString("secret_api_key"))
	clientOpts = append(clientOpts, apiKeyOpt, secretKeyOpt)

	if switches.DebugEnabled == true {
		clientOpts = append(clientOpts, porkdns.WithHttpDebug())
	}

	c, err := porkdns.New(clientOpts...)
	if err != nil {
		return err
	}
	cliApp.Client = c

	return nil
}
