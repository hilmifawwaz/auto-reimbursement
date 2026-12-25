package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalCredentials(t *testing.T) {
	dir := t.TempDir()
	s, err := newStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { s.db.Close() }()
	path := filepath.Join(dir, ".masterkey")
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0600 || info.Size() != 32 {
		t.Fatal("expected private 32-byte key")
	}
	cfg := Config{Provider: openAICompatible, URL: "https://model.invalid/v1", Model: "test"}
	const key = "synthetic-secret-for-test"
	if err = s.Configure(cfg, key, false); err != nil {
		t.Fatal(err)
	}
	first, err := s.readConfig()
	if err != nil || len(first.EncryptedKey) == 0 {
		t.Fatal("missing ciphertext")
	}
	if err = s.Configure(cfg, key, false); err != nil {
		t.Fatal(err)
	}
	second, _ := s.readConfig()
	if bytes.Equal(first.EncryptedKey, second.EncryptedKey) {
		t.Fatal("nonce reused")
	}
	public, _ := json.Marshal(s.Settings())
	raw, err := os.ReadFile(filepath.Join(dir, "data.sqlite"))
	if err != nil || bytes.Contains(raw, []byte(key)) || bytes.Contains(public, []byte(key)) || bytes.Contains(public, []byte("EncryptedKey")) {
		t.Fatal("credential exposure")
	}
	s.db.Close()
	reopened, err := newStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	s = reopened
	cfg = s.Settings()
	if !cfg.HasKey || cfg.KeyUnavailable {
		t.Fatal("credential lost on restart")
	}
	cfg.Meal = 40000
	if err = s.Configure(cfg, "", false); err != nil {
		t.Fatal(err)
	}
	previous := http.DefaultTransport
	defer func() { http.DefaultTransport = previous }()
	calls := 0
	http.DefaultTransport = mockTransport(func(req *http.Request) (*http.Response, error) {
		calls++
		if req.Header.Get("Authorization") != "Bearer "+key {
			t.Error("missing credential")
		}
		req.Body.Close()
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"choices":[{"message":{"content":"OK"}}]}`))}, nil
	})
	if err = s.Configure(cfg, "", true); err != nil || calls != 1 {
		t.Fatal("cannot reuse saved key", err)
	}
	changed := second
	changed.URL = "https://other.invalid/v1"
	if _, err = s.unlock(changed); err == nil {
		t.Fatal("wrong URL accepted")
	}
	changed = second
	changed.Provider = openCodeGo
	if _, err = s.unlock(changed); err == nil {
		t.Fatal("wrong provider accepted")
	}
	second.EncryptedKey[0] ^= 1
	if _, err = s.unlock(second); err == nil {
		t.Fatal("corrupted ciphertext accepted")
	}
	if err = os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if !s.Settings().KeyUnavailable {
		t.Fatal("missing key not reported")
	}
	if err = s.Configure(cfg, "", true); err == nil || calls != 1 {
		t.Fatal("request sent without stored key")
	}
	if err = s.Configure(cfg, "replacement", false); err != nil {
		t.Fatal(err)
	}
	if s.Settings().KeyUnavailable {
		t.Fatal("re-entry failed")
	}
	cfg.URL = "https://other.invalid/v1"
	if err = s.Configure(cfg, "", false); err != nil || s.Settings().HasKey {
		t.Fatal("credential carried to another server")
	}
}

func TestOldKeychainSetting(t *testing.T) {
	s, err := newStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.db.Close()
	_, err = s.db.Exec(`INSERT INTO settings VALUES(1,'{"HasKey":true,"Model":"old","URL":"https://model.invalid/v1"}')`)
	if err != nil {
		t.Fatal(err)
	}
	cfg := s.Settings()
	if !cfg.KeyUnavailable || cfg.Model != "old" {
		t.Fatal("expected re-entry notice and preserved settings")
	}
	if err = s.Configure(cfg, "", false); err != errCredential {
		t.Fatal("missing credential not detected")
	}
	if err = s.Configure(cfg, "new", false); err != nil {
		t.Fatal(err)
	}
	cfg = s.Settings()
	if !cfg.HasKey || cfg.KeyUnavailable {
		t.Fatal("credential not replaced")
	}
	cfg.HasKey = false
	if err = s.Configure(cfg, "", false); err != nil {
		t.Fatal(err)
	}
	saved, err := s.readConfig()
	if err != nil || saved.HasKey || len(saved.EncryptedKey) != 0 {
		t.Fatal("credential retained after removal")
	}
}
