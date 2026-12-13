package porkdns

import (
	"fmt"
)

func (c *Client) GetIp() (string, error) {
	var target map[string]any
	_, err := c.get("/ip", &target)
	if err != nil {
		return "", fmt.Errorf("failed to query for IP address: %w", err)
	}
	return target["yourIp"].(string), nil
}
