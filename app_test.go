package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRules(t *testing.T) {
	trip := Trip{Depart: "2026-03-01", Return: "2026-03-03", Claim: 55000}
	r := Receipt{State: "done", Score: 88, Data: Entry{Date: trip.Depart, Merchant: "KAI Services", Category: "Konsumsi", Amount: 55000}}
	c := Claim{Trip: trip, Receipts: []Receipt{r}}
	if a := analyze(c, 60000); len(a.Flags) != 0 || a.Delta != 0 {
		t.Fatal(a)
	}
	c.Receipts[0].Data.Date = "2026-03-04"
	if a := analyze(c, 50000); len(a.Flags) != 1 || !strings.Contains(a.Flags[0].Reason, "Batas per nota") || !strings.Contains(a.Flags[0].Title, "periode dinas") {
		t.Fatal(a)
	}
	c.Receipts[0].State = "manual"
	c.Receipts[0].Data.Amount = 0
	if a := analyze(c, 0); a.Total != 0 || len(a.Flags) != 2 || a.Missing != 1 {
		t.Fatal(a)
	}
}
func TestProcessing(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "nota.txt")
	if e := os.WriteFile(src, []byte("KAI SERVICES\nNASI GORENG\nTOTAL 55000\n"), 0600); e != nil {
		t.Fatal(e)
	}
	b, e := exec.Command("/usr/sbin/cupsfilter", "-m", "application/pdf", src).Output()
	if e != nil {
		t.Fatal(e)
	}
	p := filepath.Join(dir, "nota.pdf")
	if e = os.WriteFile(p, b, 0600); e != nil {
		t.Fatal(e)
	}
	s, e := newStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	s.picked["receipt"] = p
	id, e := s.Create(Trip{Name: "TESTPRIVATE", From: "Yogyakarta", To: "Surabaya", Depart: "2026-03-01", Return: "2026-03-02", Claim: 55000}, []string{"receipt", "receipt"}, false, "")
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
	go s.worker()
	defer close(s.wake)
	s.signal()
	wait := func() Analysis {
		for i := 0; i < 200; i++ {
			a, e := s.Detail(id)
			if e != nil {
				t.Fatal(e)
			}
			if a.Active == 0 {
				return a
			}
			time.Sleep(50 * time.Millisecond)
		}
		t.Fatal("worker timeout")
		return Analysis{}
	}
	a := wait()
	if !strings.Contains(a.Claim.Receipts[0].Text, "55000") || a.Missing != 1 || len(a.Flags) != 3 {
		t.Fatal(a)
	}
	if s.Update(id, 0, "review", Entry{}) != nil {
		t.Fatal("findings should not block review")
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		if strings.Contains(string(raw), "TESTPRIVATE") || r.URL.Path != "/v1/chat/completions" {
			t.Error("unexpected inference input")
		}
		io.WriteString(w, `{"choices":[{"message":{"content":"{\"Merchant\":\"KAI\",\"Date\":\"2026-03-01\",\"Amount\":55000,\"Category\":\"Konsumsi\"}"}}]}`)
	}))
	defer server.Close()
	if e = s.Configure(Config{URL: server.URL + "/v1", Model: "test"}, "", false); e != nil {
		t.Fatal(e)
	}
	if e = s.Update(id, 0, "retry", Entry{}); e != nil {
		t.Fatal(e)
	}
	a = wait()
	if a.Consent != 1 {
		t.Fatal("expected permission request before local inference")
	}
	if e = s.AIConsent(id, server.URL+"/v1", true); e != nil {
		t.Fatal(e)
	}
	a = wait()
	if a.Delta != 0 || a.Total != 55000 || len(a.Flags) != 1 {
		t.Fatal(a)
	}
	server.Close()
	if e = s.Update(id, 0, "retry", Entry{}); e != nil {
		t.Fatal(e)
	}
	a = wait()
	if a.Total != 55000 || a.Claim.Receipts[0].Problem == "" || a.Claim.Receipts[0].Text == "" {
		t.Fatal(a)
	}
	if e = s.Update(id, 0, "edit", Entry{Amount: 50000, Merchant: "KAI", Date: "2026-03-01"}); e != nil {
		t.Fatal(e)
	}
	if e = s.Update(id, 0, "review", Entry{}); e != nil {
		t.Fatal(e)
	}
	a = wait()
	if !a.Claim.Reviewed || a.Delta != 5000 {
		t.Fatal(a)
	}
}

func TestDataDir(t *testing.T) {
	for folder, legacy := range map[string]string{"Notadin": "Nota Dinas", "NotadinDev": "NotaDinasDev"} {
		root := t.TempDir()
		check := func(want string) {
			t.Helper()
			if got, err := dataDir(root, folder); err != nil || got != filepath.Join(root, want) {
				t.Fatalf("dataDir(%q) = %q, %v, want %q", folder, got, err, want)
			}
		}
		check(folder)
		if err := os.Mkdir(filepath.Join(root, legacy), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, legacy, "data.sqlite"), nil, 0600); err != nil {
			t.Fatal(err)
		}
		check(legacy)
		if err := os.Mkdir(filepath.Join(root, folder), 0700); err != nil {
			t.Fatal(err)
		}
		check(folder)
	}
}
