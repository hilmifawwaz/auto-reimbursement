package main

import (
	"encoding/json"
	"image"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVisionRouting(t *testing.T) {
	cfg := Config{URL: openCodeURL, Provider: openCodeGo, Model: "text", VisionModel: "vision", OCRThreshold: 40}
	for _, score := range []int{39, 40, 70} {
		if needsVision(Receipt{Text: "receipt", Score: score}, cfg) != (score < 40) {
			t.Fatal(score)
		}
	}
	s, e := newStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.db.Close()
	if e = s.Configure(cfg, "", false); e != nil {
		t.Fatal(e)
	}
	c := Claim{ID: "sample", Receipts: []Receipt{{State: "ai", Text: "test", Score: 39, File: "a.png", Page: 1}}}
	dir := filepath.Join(s.dir, c.ID)
	if e = os.Mkdir(dir, 0700); e != nil {
		t.Fatal(e)
	}
	f, e := os.Create(filepath.Join(dir, "a.png"))
	if e != nil {
		t.Fatal(e)
	}
	if e = png.Encode(f, image.NewGray(image.Rect(0, 0, 100, 80))); e != nil {
		t.Fatal(e)
	}
	f.Close()
	if e = s.save(c); e != nil {
		t.Fatal(e)
	}
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()
	calls := 0
	http.DefaultTransport = mockTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		b, _ := io.ReadAll(r.Body)
		r.Body.Close()
		if !strings.Contains(string(b), "data:image/jpeg;base64,") || !strings.Contains(string(b), `"model":"vision"`) || r.Header.Get("x-opencode-session") == "" {
			t.Error("missing vision fields")
		}
		body, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": `{"Transactions":[{"Merchant":"KAI","Date":"2026-10-04","Amount":50000},{"Merchant":"QRIS","Date":"2026-10-04","Amount":50000,"Kind":"payment"}]}`}}}})
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(body)))}, nil
	})
	run := func() Analysis {
		if e = s.process(c.ID, 0); e != nil {
			t.Fatal(e)
		}
		a, e := s.Detail(c.ID)
		if e != nil {
			t.Fatal(e)
		}
		return a
	}
	if a := run(); a.Consent != 1 || calls != 0 {
		t.Fatal("premature request")
	}
	if s.AIConsent(c.ID, "https://other", true) == nil {
		t.Fatal("wrong destination")
	}
	if e = s.AIConsent(c.ID, cfg.URL, false); e != nil {
		t.Fatal(e)
	}
	if calls != 0 {
		t.Fatal("denial")
	}
	if e = s.Update(c.ID, 0, "retry", Entry{}); e != nil {
		t.Fatal(e)
	}
	run()
	if e = s.AIConsent(c.ID, cfg.URL, true); e != nil {
		t.Fatal(e)
	}
	a := run()
	if calls != 1 || a.Total != 50000 || a.Missing != 1 || !a.Held[1] || a.Documents != 1 {
		t.Fatal(a)
	}
	if s.Update(c.ID, 0, "review", Entry{}) != nil {
		t.Error("optional review blocked by duplicate finding")
	}
	if e = s.Update(c.ID, 1, "confirm", Entry{}); e != nil {
		t.Fatal(e)
	}
	a, _ = s.Detail(c.ID)
	if a.Total != 100000 || a.Missing != 0 {
		t.Fatal(a)
	}

}

func TestPartialExtraction(t *testing.T) {
	entries, e := parseEntries(`{"Transactions":[{"Merchant":"A","Amount":5000,"Calculated":4000,"Date":"2026-03-04"},{"Merchant":"B"}]}`)
	if e != nil || len(entries) != 2 || reliableAmount(entries[0]) || reliableAmount(entries[1]) {
		t.Fatal(entries, e)
	}
	if rows := transactions(Receipt{}, entries); rows[0].State != "done" || rows[1].Data.Merchant != "B" {
		t.Fatal(rows)
	}
}

func TestTotalsAndLegacy(t *testing.T) {
	ds, e := parseEntries(`{"Transactions":[{"Merchant":"KAI","Amount":55000,"Date":"2026-03-01","LineTotals":[45000,10000],"Tax":5000,"ServiceCharge":1000,"Discount":6000},{"Merchant":"A","Amount":30000,"Date":"2026-03-01","LineTotals":[20000]}]}`)
	if e != nil || len(ds) != 2 || !reliableAmount(ds[0]) || reliableAmount(ds[1]) {
		t.Fatal(ds, e)
	}
	s, e := newStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.db.Close()
	c := Claim{ID: "old", Reviewed: true, Receipts: []Receipt{{File: "old.pdf", State: "edited", Data: ds[0]}}}
	if e = s.save(c); e != nil {
		t.Fatal(e)
	}
	if e = s.Update("old", 0, "rescan", Entry{}); e != nil {
		t.Fatal(e)
	}
	saved, _ := s.Get("old")
	if saved.Reviewed || saved.Receipts[0].State != "ocr" || saved.Previous["old.pdf"].Amount != 55000 {
		t.Fatal(saved)
	}
}

func TestTextFallbackAndUnsupportedVision(t *testing.T) {
	s, e := newStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.db.Close()
	cfg := Config{URL: "http://localhost:1234/v1", Provider: openAICompatible, OCRThreshold: 40, Model: "test"}
	c := Claim{ID: "local", AIEndpoint: cfg.URL}
	r := Receipt{File: "test.png", State: "ai", Score: 70, Text: "OCR"}
	if e = os.Mkdir(filepath.Join(s.dir, c.ID), 0700); e != nil {
		t.Fatal(e)
	}
	file, e := os.Create(filepath.Join(s.dir, c.ID, r.File))
	if e != nil {
		t.Fatal(e)
	}
	if e = png.Encode(file, image.NewGray(image.Rect(0, 0, 80, 60))); e != nil {
		t.Fatal(e)
	}
	file.Close()
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()
	calls := 0
	http.DefaultTransport = mockTransport(func(req *http.Request) (*http.Response, error) {
		calls++
		b, _ := io.ReadAll(req.Body)
		req.Body.Close()
		if req.Header.Get("x-opencode-session") != "" {
			t.Error("OpenCode header leaked")
		}
		if strings.Contains(string(b), "image_url") {
			return &http.Response{StatusCode: 400, Body: http.NoBody}, nil
		}
		body, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": `{"Transactions":[{"Merchant":"Partial","Date":"","Amount":0}]}`}}}})
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(body)))}, nil
	})
	fallback := s.extract(c, r, cfg)[0]
	if fallback.State != "vision" || calls != 1 {
		t.Fatal(fallback)
	}
	result := s.extract(c, fallback, cfg)[0]
	if result.State != "done" || !result.VisionTried || result.Data.Merchant != "Partial" || calls != 2 {
		t.Fatal(result)
	}
}

func TestNotesDoNotBlockAmounts(t *testing.T) {
	trip := Trip{Claim: 42000, Depart: "2026-10-04", Return: "2026-10-06"}
	r := Receipt{State: "manual", Method: "AI Vision", Data: Entry{Amount: 30000, Uncertainty: "Nama parkir buram"}, Problem: "Nama parkir buram"}
	a := analyze(Claim{Trip: trip, Receipts: []Receipt{r}}, 0)
	if a.Total != 30000 || a.Missing != 0 || len(a.Flags) != 2 || strings.Count(a.Flags[0].Reason, "Nama parkir buram") != 1 {
		t.Fatal(a)
	}
	r.Data.AmountUnclear = true
	a = analyze(Claim{Trip: trip, Receipts: []Receipt{r}}, 0)
	if a.Total != 0 || a.Missing != 1 {
		t.Fatal(a)
	}
	r.Drafts = []Entry{{Amount: 20000}}
	rows := transactions(r, []Entry{{Amount: 30000, Date: trip.Depart, Merchant: "Parkir"}})
	a = analyze(Claim{Trip: trip, Receipts: rows}, 0)
	if a.Total != 30000 || !strings.Contains(a.Flags[0].Reason, "Rp20.000") {
		t.Fatal(a)
	}
}

func TestClaimPermission(t *testing.T) {
	dir := t.TempDir()
	s, e := newStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	s.tess = os.Getenv("TESSDATA_PREFIX")
	cfg := Config{URL: "https://example.invalid/v1", Model: "text", VisionModel: "vision", OCRThreshold: 40, Provider: openAICompatible}
	if e = s.Configure(cfg, "", false); e != nil {
		t.Fatal(e)
	}
	trip := Trip{Name: "Test", From: "A", To: "B", Claim: 7000, Depart: "2026-10-04", Return: "2026-10-06"}
	for _, name := range []string{"one", "two"} {
		f, e := os.Create(filepath.Join(dir, name+".png"))
		if e != nil {
			t.Fatal(e)
		}
		if e = png.Encode(f, image.NewGray(image.Rect(0, 0, 160+len(s.picked), 100))); e != nil {
			t.Fatal(e)
		}
		f.Close()
		s.picked[name] = f.Name()
	}
	ids := []string{"one", "two"}
	if _, e = s.Create(trip, ids, true, "https://stale.invalid"); e == nil {
		t.Fatal("accepted stale URL")
	}
	id, e := s.Create(trip, ids, true, cfg.URL)
	if e != nil {
		t.Fatal(e)
	}
	s.db.Close()
	s, e = newStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.db.Close()
	s.tess = os.Getenv("TESSDATA_PREFIX")
	original := http.DefaultTransport
	defer func() { http.DefaultTransport = original }()
	calls := 0
	http.DefaultTransport = mockTransport(func(req *http.Request) (*http.Response, error) {
		calls++
		b, _ := io.ReadAll(req.Body)
		req.Body.Close()
		if !strings.Contains(string(b), "image_url") {
			t.Error("expected vision")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"choices":[{"message":{"content":"{\"Merchant\":\"A\",\"Amount\":7000,\"Uncertainty\":\"buram\"}"}}]}`))}, nil
	})
	for i := range ids {
		for step := 0; step < 3; step++ {
			if e = s.process(id, i); e != nil {
				t.Fatal(e)
			}
		}
	}
	a, e := s.Detail(id)
	if e != nil || a.Active+a.Consent != 0 || calls != 2 || a.Count != 1 {
		t.Fatal(a, e, calls)
	}
	for _, url := range []string{"http://localhost:8000/v1", "https://other.invalid"} {
		cfg.URL = url
		for _, state := range []string{"ai", "vision"} {
			row := s.extract(a.Claim, Receipt{State: state, Score: 90, Text: "private"}, cfg)[0]
			if row.State != "consent" || calls != 2 {
				t.Fatal("unexpected inference")
			}
		}
	}
}
