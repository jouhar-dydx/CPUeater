package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// One app over seven scans: a short peak, a real problem, and the recovery.
func TestAlertOnlyWhenSomethingChanges(t *testing.T) {
	scans := []struct {
		throttled float64
		want      string // part of the message, or empty for no message
	}{
		{40, ""}, // only a short peak
		{0, ""},
		{40, ""},
		{40, "web is throttled in 40%"}, // the second in a row
		{40, ""},                        // it has already been told
		{10, ""},                        // better, but not over yet
		{0, "web is no longer throttled"},
	}
	var now status
	for i, scan := range scans {
		var text string
		now, text = compare(now, App{Rates: Rates{Throttled: scan.throttled}}, "web")
		if (text == "") != (scan.want == "") || !strings.Contains(text, scan.want) {
			t.Errorf("scan %d: got %q, want %q", i+1, text, scan.want)
		}
	}
}

func TestEachToolGetsItsOwnForm(t *testing.T) {
	tests := []struct{ webhook, want string }{
		{"https://hooks.slack.com/services/x", `{"text":"hello"}`},
		{"https://discord.com/api/webhooks/x", `{"content":"hello"}`},
		{"https://x.environment.api.powerplatform.com:443/x", `"type":"AdaptiveCard"`},
		{"https://prod-1.westeurope.logic.azure.com:443/x", `"type":"AdaptiveCard"`},
	}
	for _, test := range tests {
		got, err := json.Marshal(message(test.webhook, "hello"))
		if err != nil || !strings.Contains(string(got), test.want) {
			t.Errorf("%s: got %s, want %s in it", test.webhook, got, test.want)
		}
	}
}

func TestAlertIsSent(t *testing.T) {
	var got string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		got = string(body)
		if r.URL.Path == "/broken" {
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	if err := alert(server.URL, "hello"); err != nil || got != `{"text":"hello"}` {
		t.Errorf("got %q, error %v", got, err)
	}
	if err := alert(server.URL+"/broken", "hello"); err == nil {
		t.Error("a webhook that answers 404 should give an error")
	}
}

// The webhook address is a secret, so it must never end up in an error.
func TestAddressStaysSecret(t *testing.T) {
	for _, webhook := range []string{"http://127.0.0.1:1/SECRET", "hooks.slack.com/SECRET", "http://127.0.0.1:x/SECRET"} {
		err := alert(webhook, "hello")
		if err == nil || strings.Contains(err.Error(), "SECRET") {
			t.Errorf("want an error without the address, got: %v", err)
		}
	}
}
