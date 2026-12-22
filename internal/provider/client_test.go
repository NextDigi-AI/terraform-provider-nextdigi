package provider

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestClientAuthAndSafeErrors(t *testing.T) {
	secret := "ndp_not-a-real-secret-this-is-an-isolated-test"
	c := &Client{Endpoint: "https://nextdigi.example", Token: secret, HTTP: &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
		if r.Header.Get("Authorization") != "Bearer "+secret || r.Header.Get("X-NextDigi") != "console" {
			t.Error("missing authentication contract")
		}
		return &http.Response{StatusCode: 409, Body: io.NopCloser(strings.NewReader(`{"detail":"` + secret + `"}`)), Header: make(http.Header)}, nil
	})}}
	_, err := c.request(context.Background(), "POST", "/projects/test", map[string]string{"name": "test"})
	if err == nil || strings.Contains(err.Error(), secret) {
		t.Fatal("provider error must not expose server response secrets")
	}
}
func TestClientRejectsOversizedPayload(t *testing.T) {
	c := &Client{Endpoint: "https://nextdigi.example", HTTP: &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(strings.Repeat("x", 2*1024*1024+1))), Header: make(http.Header)}, nil
	})}}
	if _, err := c.request(context.Background(), "GET", "/projects/test", nil); err == nil {
		t.Fatal("expected response limit")
	}
}
