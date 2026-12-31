package mysql

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

type recordedRequest struct {
	action  string
	payload map[string]any
}

type mockTransport struct {
	requests []recordedRequest
	respond  func(action string, payload map[string]any) string
}

func (m *mockTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	body, _ := io.ReadAll(req.Body)
	var payload map[string]any
	_ = json.Unmarshal(body, &payload)
	action := req.Header.Get("X-TC-Action")
	m.requests = append(m.requests, recordedRequest{action: action, payload: payload})
	return &http.Response{
		StatusCode: http.StatusOK,
		Status:     "200 OK",
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(m.respond(action, payload))),
	}, nil
}
