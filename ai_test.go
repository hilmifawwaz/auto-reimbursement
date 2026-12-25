package main

import (
	"io"
	"net/http"
	"regexp"
	"strings"
	"testing"
)

type mockTransport func(*http.Request) (*http.Response, error)

func (fn mockTransport) RoundTrip(r *http.Request) (*http.Response, error) { return fn(r) }

func TestProviderRequests(t *testing.T) {
	s, err := newStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.db.Close()
	if s.Settings().Provider != openAICompatible {
		t.Fatal("unexpected default")
	}
	if _, err = s.db.Exec(`INSERT INTO settings VALUES(1,'{"URL":"http://localhost:11434/v1","Model":"legacy"}')`); err != nil {
		t.Fatal(err)
	}
	legacy := s.Settings()
	if legacy.Provider != openAICompatible || legacy.Model != "legacy" {
		t.Fatal(legacy)
	}

	previous := http.DefaultTransport
	defer func() { http.DefaultTransport = previous }()
	var sessions []string
	pattern := regexp.MustCompile(`^ses_[0-9a-f]{12}$`)
	http.DefaultTransport = mockTransport(func(r *http.Request) (*http.Response, error) {
		defer r.Body.Close()
		session := r.Header.Get("x-opencode-session")
		switch r.URL.String() {
		case legacy.URL + "/chat/completions":
			if session != "" {
				t.Error("unexpected session for OpenAI Compatible")
			}
		case "https://opencode.ai/inference/go/openai/v1/chat/completions":
			if !pattern.MatchString(session) || r.Header.Get("Authorization") != "Bearer dummy" {
				t.Error("incorrect OpenCode Go headers")
			}
			sessions = append(sessions, session)
		default:
			t.Errorf("unexpected URL %s", r.URL)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"choices":[{"message":{"content":"{\"Merchant\":\"KAI\",\"Date\":\"2026-01-01\",\"Amount\":50000}"}}]}`))}, nil
	})
	if err = s.Configure(legacy, "", true); err != nil {
		t.Fatal(err)
	}
	cfg := Config{Provider: openCodeGo, Model: "test"}
	if err = s.Configure(cfg, "dummy", true); err != nil {
		t.Fatal(err)
	}
	if s.Settings() != legacy {
		t.Fatal("connection test changed saved settings")
	}
	if err = s.Configure(cfg, "", false); err != nil {
		t.Fatal(err)
	}
	saved := s.Settings()
	if saved.Provider != openCodeGo || saved.URL != openCodeURL {
		t.Fatal(saved)
	}
	if _, err = s.infer(saved, "dummy", Trip{}, "nota", false, ""); err != nil {
		t.Fatal(err)
	}
	if len(sessions) != 2 || sessions[0] == sessions[1] {
		t.Fatalf("expected separate sessions: %v", sessions)
	}
}
