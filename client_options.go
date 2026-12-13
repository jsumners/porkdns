package porkdns

import (
	"net/url"
)

type Option func(c *Client) error

func WithApiKey(key string) Option {
	return func(c *Client) error {
		c.apiKey = key
		return nil
	}
}

func WithSecretApiKey(key string) Option {
	return func(c *Client) error {
		c.secretApiKey = key
		return nil
	}
}

func WithBaseUrl(value url.URL) Option {
	return func(c *Client) error {
		c.BaseUrl = value
		return nil
	}
}

func WithHttpDebug() Option {
	return func(c *Client) error {
		c.http.SetDebug(true)
		return nil
	}
}
