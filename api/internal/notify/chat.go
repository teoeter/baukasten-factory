package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Chat is a chat channel: one address that takes a message as an HTTP
// request. The operator gives the address when the web API starts. It is in
// no file of the workspace (ADR-0044).
type Chat interface {
	// Post sends one message. An error says why the channel did not take
	// it.
	Post(ctx context.Context, text string) error
}

// Webhook is a chat channel behind an address that takes JSON with one
// text, as the incoming webhooks of the common chat products do.
type Webhook struct {
	Address string
	// Client sends the request. Nil means a client that waits ten seconds.
	Client *http.Client
}

// Post sends {"text": ...} to the address.
func (w Webhook) Post(ctx context.Context, text string) error {
	body, err := json.Marshal(map[string]string{"text": text})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, w.Address, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("the address of the chat channel cannot be used: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	client := w.Client
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	res, err := client.Do(req)
	if err != nil {
		// The address is a secret of the operator: it is not repeated.
		if at, ok := err.(*url.Error); ok {
			err = at.Err
		}
		return fmt.Errorf("the chat channel did not answer: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		said, _ := io.ReadAll(io.LimitReader(res.Body, 200))
		return fmt.Errorf("the chat channel answered %d: %s", res.StatusCode, strings.TrimSpace(string(said)))
	}
	return nil
}

// Message is the text that the chat channel gets for a notification at one
// stage of its telling. It says what happened and ends with a link into the
// web UI. It holds nothing that records a decision (BR-0704).
func Message(n Notification, rule Rule, at int, base string) string {
	base = strings.TrimSuffix(base, "/")
	var b strings.Builder
	switch {
	case at == 3:
		b.WriteString("Nobody answered, so the factory operators are told. ")
	case at == 2:
		b.WriteString("Still waiting. ")
	}
	b.WriteString(rule.When)
	b.WriteString(".\n")
	b.WriteString(n.Text)
	if about := about(n); about != "" {
		b.WriteString("\n" + about)
	}
	switch {
	case n.Needs:
		b.WriteString("\nOpen the decision: " + base + "/inbox/" + url.PathEscape(n.Run))
		b.WriteString("\nA reply here records nothing: a person decides in the web UI.")
	case n.Run != "":
		b.WriteString("\nOpen the run: " + base + "/runs/" + url.PathEscape(n.Run))
	default:
		b.WriteString("\nOpen the design: " + base + "/design")
	}
	return b.String()
}

// about is the line of a message that names the run and what it is about.
func about(n Notification) string {
	var parts []string
	if n.Title != "" {
		parts = append(parts, "“"+n.Title+"”")
	}
	if n.Step != "" {
		parts = append(parts, n.Step)
	}
	if w := n.Wait; w != nil {
		switch {
		case w.Files > 0:
			parts = append(parts, plural(w.Files, "file"))
		case w.Findings > 0:
			parts = append(parts, plural(w.Findings, "finding"))
		}
		if w.LimitUSD > 0 {
			parts = append(parts, fmt.Sprintf("$%.2f of $%.2f", w.CostUSD, w.LimitUSD))
		} else if w.CostUSD > 0 {
			parts = append(parts, fmt.Sprintf("$%.2f", w.CostUSD))
		}
	} else if n.Detail != "" {
		parts = append(parts, n.Detail)
	}
	return strings.Join(parts, " · ")
}
