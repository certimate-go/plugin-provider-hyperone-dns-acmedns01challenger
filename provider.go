package main

import (
	"context"
	"encoding/json"
	"time"

	"github.com/certimate-go/certimate/pkg/core"
	"github.com/go-acme/lego/v5/platform/env"
	upstream "github.com/go-acme/lego/v5/providers/dns/hyperone"
)

const (
	providerType = "hyperone-dns"
	accessType   = "hyperone-dns"
)

type accessConfig struct {
}

func (c accessConfig) validate() error {
	return nil
}

type providerConfig struct {
	dnsSettings
	PassportLocation setting `json:"passportLocation"`
	ApiUrl           setting `json:"apiUrl"`
	LocationId       setting `json:"locationId"`
	HttpTimeout      setting `json:"httpTimeout"`
}

func newChallenger(access accessConfig, opts providerConfig) (core.ACMEChallenger, error) {
	if err := access.validate(); err != nil {
		return nil, err
	}
	config := upstream.NewDefaultConfig()
	config.PassportLocation = string(opts.PassportLocation)
	config.LocationID = string(opts.LocationId)
	config.APIEndpoint = string(opts.ApiUrl)
	config.HTTPClient.Timeout = 30 * time.Second
	if timeout, err := env.ParseSecond(string(opts.HttpTimeout)); err == nil {
		config.HTTPClient.Timeout = timeout
	}
	if opts.TTL > 0 {
		config.TTL = opts.TTL
	}
	return upstream.NewDNSProviderConfig(config)
}

func (*server) RuntimeConfig(context.Context) (json.RawMessage, error) {
	defaults := upstream.NewDefaultConfig()
	return json.Marshal(map[string]any{
		"propagation_timeout_seconds":          defaults.PropagationTimeout / time.Second,
		"propagation_polling_interval_seconds": defaults.PollingInterval / time.Second,
		"sequential":                           false,
		"sequence_interval_seconds":            0,
	})
}
