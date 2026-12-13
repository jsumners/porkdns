package app

import (
	"github.com/jsumners/go-zone"
	"github.com/jsumners/porkdns"
	"github.com/jsumners/porkdns/cmd/porkdns/internal/config"
)

type App struct {
	Config *config.PorkdnsConfig
	Client *porkdns.Client
	ZP     *zone.ZoneParser

	DryRun bool
}
