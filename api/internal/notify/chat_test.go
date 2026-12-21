package notify

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTheWebhookPostsOneTextAsJSONAndSaysWhyItFailed(t *testing.T) {
	var got struct {
		Text string `json:"text"`
	}
	status := http.StatusOK
	channel := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		raw, _ := io.ReadAll(req.Body)
		_ = json.Unmarshal(raw, &got)
		if req.Method != http.MethodPost || req.Header.Get("Content-Type") != "application/json" {
			t.Errorf("the request is %s with %q", req.Method, req.Header.Get("Content-Type"))
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte("channel_not_found"))
	}))
	defer channel.Close()

	hook := Webhook{Address: channel.URL + "/services/secret-token"}
	if err := hook.Post(context.Background(), "A gate waits for a person."); err != nil || got.Text != "A gate waits for a person." {
		t.Errorf("posted %q, %v", got.Text, err)
	}

	status = http.StatusNotFound
	err := hook.Post(context.Background(), "again")
	if err == nil || !strings.Contains(err.Error(), "the chat channel answered 404: channel_not_found") {
		t.Errorf("the error is %v, want what the channel answered", err)
	}

	// A channel that is not there fails, and the error does not repeat the
	// address: it is a secret of the operator.
	channel.Close()
	err = hook.Post(context.Background(), "again")
	if err == nil || !strings.Contains(err.Error(), "the chat channel did not answer") || strings.Contains(err.Error(), "secret-token") {
		t.Errorf("the error is %v, want that the channel did not answer, without its address", err)
	}
}
