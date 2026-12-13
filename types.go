package porkdns

import (
	"encoding/json"
	"encoding/json/jsontext"
	"net/url"
	"strconv"
	"strings"
)

type QueryParams interface {
	Values() url.Values
}

type RequestOptions struct {
	DryRun bool
}

// Priority models the priority value in a [DnsRecord]. The Porkbun API returns
// this as a string, but expects to receive it as an integer. This type
// facilitates this terrible design transparently.
type Priority int

func (p Priority) MarshalJSONTo(encoder *jsontext.Encoder) error {
	return encoder.WriteToken(jsontext.Int(int64(p)))
}

func (p *Priority) UnmarshalJSONFrom(decoder *jsontext.Decoder) error {
	v, err := decoder.ReadValue()
	if err != nil {
		return err
	}

	strV := strings.ReplaceAll(v.String(), `"`, "")
	intV, err := strconv.Atoi(strV)
	if err != nil {
		return err
	}
	*p = Priority(intV)

	return nil
}

type ApiResponse struct {
	Status    string `json:"status"`
	RequestId string `json:"requestId"`

	// Create success response fields:
	Id string `json:"id,omitempty"`

	// Retrieve success fields:
	Records []DnsRecord `json:"records,omitempty"`

	// Error-like response fields:
	Message    string          `json:"message,omitempty"`
	NextAction json.RawMessage `json:"next_action,omitempty"`

	// Dry-run response fields:
	DryRun       *bool `json:"dryRun,omitempty"`
	WouldSucceed *bool `json:"wouldSucceed,omitempty"`
}

type DnsRecord struct {
	Id       string    `json:"id"`
	Name     string    `json:"name"`
	Type     string    `json:"type"`
	Content  string    `json:"content"`
	Ttl      int       `json:"ttl,string"`
	Priority *Priority `json:"prio"`
	Notes    *string   `json:"notes"`
}
