package service

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDeepSeekClientComplete(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		var requestBody map[string]any
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/chat/completions" {
				t.Errorf("path = %q, want /chat/completions", r.URL.Path)
			}
			if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
				t.Errorf("Authorization = %q, want Bearer test-key", got)
			}
			body, _ := io.ReadAll(r.Body)
			if err := json.Unmarshal(body, &requestBody); err != nil {
				t.Errorf("unmarshal request: %v", err)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"choices":[{"message":{"content":"{\"sql\":\"SELECT 1\"}"}}]}`)
		}))
		defer server.Close()

		client := &deepSeekClient{apiKey: "test-key", baseURL: server.URL, model: "deepseek-chat", httpClient: server.Client()}
		content, err := client.Complete(context.Background(), "system", "user")
		if err != nil {
			t.Fatalf("Complete() unexpected error: %v", err)
		}
		if content != `{"sql":"SELECT 1"}` {
			t.Fatalf("content = %q", content)
		}
		if requestBody["model"] != "deepseek-chat" {
			t.Fatalf("model = %v", requestBody["model"])
		}
		format, ok := requestBody["response_format"].(map[string]any)
		if !ok || format["type"] != "json_object" {
			t.Fatalf("response_format = %#v, want json_object", requestBody["response_format"])
		}
		messages, ok := requestBody["messages"].([]any)
		if !ok || len(messages) != 2 {
			t.Fatalf("messages = %#v", requestBody["messages"])
		}
	})

	statusTests := []struct {
		name       string
		statusCode int
		body       string
		wantError  error
		wantText   string
	}{
		{name: "invalid api key", statusCode: http.StatusUnauthorized, body: `{"error":{"message":"invalid key"}}`, wantError: ErrAIUnavailable, wantText: "API Key"},
		{name: "rate limited", statusCode: http.StatusTooManyRequests, body: `{"error":{"message":"too many requests"}}`, wantError: ErrAIUpstream, wantText: "过于频繁"},
		{name: "bad gateway", statusCode: http.StatusBadGateway, body: `{"error":{"message":"upstream down"}}`, wantError: ErrAIUpstream, wantText: "upstream down"},
	}
	for _, tt := range statusTests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.statusCode)
				_, _ = io.WriteString(w, tt.body)
			}))
			defer server.Close()
			client := &deepSeekClient{apiKey: "test-key", baseURL: server.URL, model: "deepseek-chat", httpClient: server.Client()}
			_, err := client.Complete(context.Background(), "system", "user")
			if !errors.Is(err, tt.wantError) {
				t.Fatalf("Complete() error = %v, want %v", err, tt.wantError)
			}
			if !strings.Contains(err.Error(), tt.wantText) {
				t.Fatalf("Complete() error = %v, want containing %q", err, tt.wantText)
			}
		})
	}

	t.Run("missing api key", func(t *testing.T) {
		client := &deepSeekClient{baseURL: "http://127.0.0.1:1", model: "deepseek-chat", httpClient: http.DefaultClient}
		_, err := client.Complete(context.Background(), "system", "user")
		if !errors.Is(err, ErrAIUnavailable) {
			t.Fatalf("Complete() error = %v, want %v", err, ErrAIUnavailable)
		}
		if !strings.Contains(err.Error(), "DEEPSEEK_API_KEY") {
			t.Fatalf("Complete() error = %v, want env hint", err)
		}
	})

	t.Run("malformed response", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = io.WriteString(w, `not-json`)
		}))
		defer server.Close()
		client := &deepSeekClient{apiKey: "test-key", baseURL: server.URL, model: "deepseek-chat", httpClient: server.Client()}
		_, err := client.Complete(context.Background(), "system", "user")
		if !errors.Is(err, ErrAIUpstream) {
			t.Fatalf("Complete() error = %v, want %v", err, ErrAIUpstream)
		}
	})
}
