package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type Client struct {
	Endpoint string
	Token    string
	HTTP     *http.Client
}
type APIError struct {
	Status int
	Detail string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("NextDigi returned HTTP %d: %s", e.Status, e.Detail)
}
func (c *Client) request(ctx context.Context, method, path string, body any) (map[string]any, error) {
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reader = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.Endpoint+"/api/iac"+path, reader)
	if err != nil {
		return nil, fmt.Errorf("cannot construct API request")
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("X-NextDigi", "console")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("NextDigi request failed; verify the endpoint and network connection")
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 2*1024*1024+1))
	if err != nil || len(data) > 2*1024*1024 {
		return nil, fmt.Errorf("NextDigi response exceeded the permitted size")
	}
	var value map[string]any
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		detail := "Request rejected. Check permissions, current configuration and retained state in NextDigi."
		if resp.StatusCode == 401 {
			detail = "Provider token is missing, expired or revoked."
		}
		if resp.StatusCode == 409 {
			detail = "Resource is busy or retains state. Review the workspace before retrying. No infrastructure was deleted."
		}
		return nil, &APIError{resp.StatusCode, detail}
	}
	if err := json.Unmarshal(data, &value); err != nil {
		return nil, fmt.Errorf("NextDigi returned invalid JSON")
	}
	return value, nil
}
