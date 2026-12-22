package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// alert prints a message, and also sends it to the webhook if there is one.
// A webhook is a private web address from Slack, Teams or a similar tool.
// Everything that is sent there shows up as a message.
func alert(webhook, text string) error {
	fmt.Println(time.Now().Format("15:04:05"), text)
	if webhook == "" {
		return nil
	}

	body, err := json.Marshal(message(webhook, text))
	if err != nil {
		return err
	}
	client := http.Client{Timeout: 10 * time.Second}
	answer, err := client.Post(webhook, "application/json", bytes.NewReader(body))
	if err != nil {
		// Go puts the full address in this error. It's a secret, so keep
		// only the reason.
		var withAddress *url.Error
		if errors.As(err, &withAddress) {
			err = withAddress.Err
		}
		return fmt.Errorf("can't reach the webhook: %w", err)
	}
	defer answer.Body.Close()
	if answer.StatusCode >= 300 {
		return fmt.Errorf("the webhook answered %q", answer.Status)
	}
	return nil
}

// message puts the text in the form that the tool behind the webhook expects.
func message(webhook, text string) any {
	host := ""
	if address, err := url.Parse(webhook); err == nil {
		host = address.Hostname()
	}
	switch {
	case strings.HasSuffix(host, ".logic.azure.com"), strings.HasSuffix(host, ".powerplatform.com"):
		return teamsMessage(text)
	case host == "discord.com":
		return map[string]string{"content": text}
	default: // Slack, Mattermost, Google Chat and most others
		return map[string]string{"text": text}
	}
}

// teamsMessage wraps the text in an "adaptive card", the only form that
// Microsoft Teams takes.
func teamsMessage(text string) any {
	type object = map[string]any
	return object{
		"type": "message",
		"attachments": []object{{
			"contentType": "application/vnd.microsoft.card.adaptive",
			"content": object{
				"$schema": "http://adaptivecards.io/schemas/adaptive-card.json",
				"type":    "AdaptiveCard",
				"version": "1.4",
				"body": []object{{
					"type": "TextBlock",
					"text": strings.ReplaceAll(text, "\n", "\n\n"), // Teams needs two for a new line
					"wrap": true,
				}},
			},
		}},
	}
}
