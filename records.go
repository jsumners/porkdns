package porkdns

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
)

func (c *Client) CreateRecord(fqdn string, record DnsRecord, dryRun bool) (ApiResponse, error) {
	var result ApiResponse
	path := fmt.Sprintf("/dns/create/%s", fqdn)

	code, payload, err := c.post(path, record, RequestOptions{DryRun: dryRun})
	if err != nil && payload == nil {
		return result, err
	}

	switch code {
	case http.StatusOK:
		err = json.Unmarshal(payload, &result)
		if err != nil {
			return result, fmt.Errorf("could not parse response body: %s", err)
		}
		return result, nil

	case http.StatusBadRequest:
		err = json.Unmarshal(payload, &result)
		if err != nil {
			return result, fmt.Errorf("could not parse error response: %s", err)
		}
		return result, fmt.Errorf("failed to create record: %s", result.Message)

	default:
		return result, errors.New("unhandled error")
	}
}

func (c *Client) DeleteRecord(fqdn, id string, dryRun bool) error {
	path := fmt.Sprintf("/dns/delete/%s/%s", fqdn, id)

	var result ApiResponse
	code, payload, err := c.post(path, nil, RequestOptions{DryRun: dryRun})
	if err != nil && payload == nil {
		return err
	}

	switch code {
	case http.StatusOK:
		return nil

	case http.StatusBadRequest:
		err = json.Unmarshal(payload, &result)
		if err != nil {
			return fmt.Errorf("could not delete record: %w", err)
		}
		return fmt.Errorf("failed to delete record: %s", result.Message)

	default:
		return errors.New("unhandled error")
	}
}

func (c *Client) GetDomainRecords(fqdn string) ([]DnsRecord, error) {
	path := fmt.Sprintf("/dns/retrieve/%s", url.PathEscape(fqdn))
	return getRecords(c, path)
}

func (c *Client) GetRecordById(fqdn, id string) ([]DnsRecord, error) {
	path := fmt.Sprintf("/dns/retrieve/%s/%s", url.PathEscape(fqdn), id)
	return getRecords(c, path)
}

func getRecords(client *Client, path string) ([]DnsRecord, error) {
	var result ApiResponse

	_, err := client.get(path, &result)
	if err != nil {
		return nil, err
	}

	return result.Records, nil
}

func (c *Client) UpdateRecord(fqdn, id string, record DnsRecord, dryRun bool) (ApiResponse, error) {
	var result ApiResponse
	path := fmt.Sprintf("/dns/edit/%s/%s", fqdn, id)

	code, payload, err := c.post(path, record, RequestOptions{DryRun: dryRun})
	if err != nil && payload == nil {
		return result, err
	}

	switch code {
	case http.StatusOK:
		err = json.Unmarshal(payload, &result)
		if err != nil {
			return result, fmt.Errorf("could not parse response body: %w", err)
		}
		return result, nil

	case http.StatusBadRequest:
		err = json.Unmarshal(payload, &result)
		if err != nil {
			return result, fmt.Errorf("could not parse error repsonse: %w", err)
		}
		return result, fmt.Errorf("failed to update record: %s", result.Message)

	default:
		return result, errors.New("unhandled error")
	}
}
