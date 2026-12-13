package porkdns

import (
	"bytes"
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/go-resty/resty/v2"
)

type Client struct {
	http    *resty.Client
	BaseUrl url.URL

	apiKey       string
	secretApiKey string
}

func (c *Client) get(path string, target any) (any, error) {
	destUrl := c.BaseUrl
	destUrl.Path += path

	req := c.http.R()
	res, err := req.Get(destUrl.String())

	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrHttpReqFailed, err)
	}
	if res.IsSuccess() == false {
		return nil, fmt.Errorf("request failed with '%s': %w", res.Status(), ErrHttpReqFailed)
	}

	body := bytes.NewReader(res.Body())
	err = json.NewDecoder(body).Decode(target)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrParseResFailed, err)
	}

	return nil, nil
}

func (c *Client) post(path string, data any, opts RequestOptions) (int, []byte, error) {
	destUrl := c.BaseUrl
	destUrl.Path += path

	var body string
	switch opts.DryRun {
	case true:
		b, err := c.addDryRun(data)
		if err != nil {
			return 0, nil, fmt.Errorf("failed to add dry run flag: %w", err)
		}
		body = b
	case false:
		buf := strings.Builder{}
		err := json.NewEncoder(&buf).Encode(data)
		if err != nil {
			return 0, nil, err
		}
		body = buf.String()
	}

	req := c.http.R()
	req.Method = http.MethodPost
	req.URL = destUrl.String()
	req.SetBody(body)
	req.Header.Set("Content-Type", "application/json")
	res, err := req.Send()

	if err != nil {
		code := -1
		if res != nil {
			code = res.StatusCode()
		}
		return code, nil, fmt.Errorf("%w: %w", ErrHttpReqFailed, err)
	}

	if res.IsSuccess() == false {
		if res.StatusCode() == http.StatusBadRequest {
			return res.StatusCode(), res.Body(), errors.New("invalid request")
		}
		return res.StatusCode(),
			res.Body(),
			fmt.Errorf("request failed with '%s': %w", res.Status(), ErrHttpReqFailed)
	}

	return res.StatusCode(), res.Body(), nil
}

func (c *Client) addDryRun(data any) (string, error) {
	_json, err := json.Marshal(data)
	if err != nil {
		return "", err
	}

	var _map map[string]json.RawMessage
	err = json.Unmarshal(_json, &_map)
	if err != nil {
		return "", err
	}

	_map["dryRun"] = jsontext.Value(`true`)
	result := strings.Builder{}
	err = json.NewEncoder(&result).Encode(_map)
	if err != nil {
		return "", err
	}

	return result.String(), nil
}

func New(opts ...Option) (*Client, error) {
	client := &Client{
		http: resty.New(),
		BaseUrl: url.URL{
			Scheme: "https",
			Host:   "api.porkbun.com",
			Path:   "/api/json/v3",
		},
	}

	for _, opt := range opts {
		err := opt(client)
		if err != nil {
			return nil, err
		}
	}

	if client.apiKey == "" || client.secretApiKey == "" {
		return nil, ErrAuthRequired
	}

	client.http.SetTransport(
		InterceptorChain(nil, AuthInterceptor(client.apiKey, client.secretApiKey)),
	)

	return client, nil
}
