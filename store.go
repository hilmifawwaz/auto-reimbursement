package main

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/application"
	"image"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type Entry struct {
	AmountUnclear                                      bool
	LineTotals                                         []int64
	Tax, ServiceCharge, Discount                       int64
	Uncertainty, Kind                                  string
	Calculated                                         int64
	Merchant, Date, Category, Location, Items, Concern string
	Amount                                             int64
}
type Receipt struct {
	Page, Area                             int
	Box                                    image.Rectangle
	Method                                 string
	Confirmed                              bool
	Drafts                                 []Entry
	VisionTried                            bool
	File, Name, Hash, State, Text, Problem string
	Score                                  int
	Data                                   Entry
	Excluded                               bool
}
type Trip struct {
	Name, From, To, Depart, Return, Note string
	Claim                                int64
}
type Claim struct {
	AIEndpoint string `json:"VisionURL"` // Preserve previously granted claim-level permissions.
	Previous   map[string]Entry
	ID         string
	Trip       Trip
	Receipts   []Receipt
	Reviewed   bool
}
type Service struct {
	mu        sync.Mutex
	db        *sql.DB
	dir, tess string
	picked    map[string]string
	wake      chan struct{}
}

var dataFolder = "Notadin"

// Keep existing installations on their original database and master key.
func dataDir(root, folder string) (string, error) {
	dir := filepath.Join(root, folder)
	if _, err := os.Lstat(dir); !os.IsNotExist(err) {
		return dir, err
	}
	var legacy string
	switch folder {
	case "Notadin":
		legacy = "Nota Dinas"
	case "NotadinDev":
		legacy = "NotaDinasDev"
	default:
		return dir, nil
	}
	old := filepath.Join(root, legacy)
	if _, err := os.Stat(filepath.Join(old, "data.sqlite")); !os.IsNotExist(err) {
		return old, err
	}
	return dir, nil
}

func start() (*Service, error) {
	home, e := os.UserHomeDir()
	if e != nil {
		return nil, e
	}
	exe, e := os.Executable()
	if e != nil {
		return nil, e
	}
	dir, e := dataDir(filepath.Join(home, "Library", "Application Support"), dataFolder)
	if e != nil {
		return nil, e
	}
	s, e := newStore(dir)
	if e != nil {
		return nil, e
	}
	s.tess = filepath.Join(filepath.Dir(exe), "../Resources/tessdata")
	go s.worker()
	s.signal()
	return s, nil
}
func newStore(dir string) (*Service, error) {
	if e := os.MkdirAll(dir, 0700); e != nil {
		return nil, e
	}
	db, e := sql.Open("sqlite", filepath.Join(dir, "data.sqlite"))
	if e != nil {
		return nil, e
	}
	db.SetMaxOpenConns(1)
	_, e = db.Exec("CREATE TABLE IF NOT EXISTS claims(id TEXT PRIMARY KEY, body TEXT NOT NULL); CREATE TABLE IF NOT EXISTS settings(id INTEGER PRIMARY KEY, body TEXT NOT NULL)")
	if e != nil {
		db.Close()
		return nil, e
	}
	s := &Service{dir: dir, db: db, picked: map[string]string{}, wake: make(chan struct{}, 1)}
	// Do not silently replace a missing key for an existing encrypted database.
	if cfg, err := s.readConfig(); err == nil && len(cfg.EncryptedKey) == 0 {
		if _, err = s.keyCipher(true); err != nil {
			db.Close()
			return nil, err
		}
	}
	return s, nil
}
func token() string { return rand.Text() }
func (s *Service) save(c Claim) error {
	b, e := json.Marshal(c)
	if e != nil {
		return e
	}
	_, e = s.db.Exec("INSERT INTO claims VALUES(?,?) ON CONFLICT(id) DO UPDATE SET body=excluded.body", c.ID, string(b))
	return e
}
func (s *Service) Get(id string) (Claim, error) {
	var c Claim
	var b string
	e := s.db.QueryRow("SELECT body FROM claims WHERE id=?", id).Scan(&b)
	if e == nil {
		e = json.Unmarshal([]byte(b), &c)
	}
	return c, e
}
func (s *Service) List() ([]Claim, error) {
	rows, e := s.db.Query("SELECT body FROM claims ORDER BY rowid DESC")
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	all := []Claim{}
	for rows.Next() {
		var c Claim
		var b string
		if e = rows.Scan(&b); e != nil {
			return nil, e
		}
		if e = json.Unmarshal([]byte(b), &c); e != nil {
			return nil, e
		}
		for i := range c.Receipts {
			c.Receipts[i].Text = ""
		}
		all = append(all, c)
	}
	return all, rows.Err()
}

type Picked struct{ ID, Name string }

func (s *Service) Pick() ([]Picked, error) {
	paths, e := application.Get().Dialog.OpenFile().AddFilter("Nota", "*.jpg;*.jpeg;*.png;*.heic;*.pdf").PromptForMultipleSelection()
	s.mu.Lock()
	defer s.mu.Unlock()
	files := []Picked{}
	for _, p := range paths {
		id := token()
		s.picked[id] = p
		files = append(files, Picked{id, filepath.Base(p)})
	}
	return files, e
}
func validDate(d string) bool { _, e := time.Parse("2006-01-02", d); return e == nil }
func amount(n int64) bool     { return n > 0 && n <= 999999999999 }
func (s *Service) Create(t Trip, ids []string, allowAI bool, endpoint string) (string, error) {
	if strings.TrimSpace(t.Name) == "" || strings.TrimSpace(t.From) == "" || strings.TrimSpace(t.To) == "" || !validDate(t.Depart) || !validDate(t.Return) || t.Return < t.Depart || !amount(t.Claim) || len(ids) == 0 || len(ids) > 100 {
		return "", errors.New("Periksa data perjalanan, nominal, dan jumlah nota (1–100).")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	c := Claim{ID: token(), Trip: t}
	if allowAI {
		if endpoint == "" || endpoint != s.config().URL {
			return "", errors.New("Tujuan AI berubah. Buka kembali formulir untuk memastikan server yang dipilih.")
		}
		c.AIEndpoint = endpoint
	}
	dir := filepath.Join(s.dir, c.ID)
	if e := os.Mkdir(dir, 0700); e != nil {
		return "", e
	}
	ok := false
	defer func() {
		if !ok {
			os.RemoveAll(dir)
		}
	}()
	seen := map[string]bool{}
	for _, id := range ids {
		p := s.picked[id]
		ext := strings.ToLower(filepath.Ext(p))
		switch ext {
		case ".jpg", ".jpeg", ".png", ".heic", ".pdf":
		default:
			return "", errors.New("Pilih ulang file nota yang didukung.")
		}
		info, e := os.Stat(p)
		if e != nil || !info.Mode().IsRegular() || info.Size() > 25<<20 {
			return "", errors.New("File tidak tersedia atau melebihi 25 MB.")
		}
		b, e := os.ReadFile(p)
		if e != nil {
			return "", e
		}
		hash := fmt.Sprintf("%x", sha256.Sum256(b))
		r := Receipt{Name: filepath.Base(p), File: token() + ext, Hash: hash, State: "ocr"}
		if e = os.WriteFile(filepath.Join(dir, r.File), b, 0600); e != nil {
			return "", e
		}
		if seen[hash] {
			r.Excluded = true
			r.State = "duplicate"
		}
		seen[hash] = true
		c.Receipts = append(c.Receipts, r)
	}
	if e := s.save(c); e != nil {
		return "", e
	}
	ok = true
	for _, id := range ids {
		delete(s.picked, id)
	}
	s.signal()
	return c.ID, nil
}
func pending(r Receipt) bool { return r.State == "ocr" || r.State == "ai" || r.State == "vision" }
func (s *Service) Open(id string, i int) error {
	c, e := s.Get(id)
	if e != nil {
		return e
	}
	if i < 0 || i >= len(c.Receipts) {
		return errors.New("Nota tidak ditemukan")
	}
	return exec.Command("/usr/bin/open", "-a", "Preview", filepath.Join(s.dir, c.ID, c.Receipts[i].File)).Start()
}
func (s *Service) Update(id string, i int, action string, d Entry) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, e := s.Get(id)
	if e != nil {
		return e
	}
	if action == "review" {
		for _, r := range c.Receipts {
			if !r.Excluded && (pending(r) || r.State == "consent") {
				return errors.New("Analisis belum selesai.")
			}
		}
		c.Reviewed = true
		return s.save(c)
	}
	if i < 0 || i >= len(c.Receipts) {
		return errors.New("Nota tidak ditemukan")
	}
	r := &c.Receipts[i]
	if pending(*r) {
		return errors.New("Nota masih diproses.")
	}
	switch action {
	case "rescan", "retry":
		if r.Excluded {
			return errors.New("Sertakan bukti terlebih dahulu.")
		}
		for j, other := range c.Receipts {
			if j != i && other.File == r.File && (r.Page == 0 || action == "rescan" || other.Page == r.Page && other.Area == r.Area) {
				return errors.New("Gunakan koreksi per transaksi untuk area yang sudah dipisahkan.")
			}
		}
		if action == "rescan" || r.Page == 0 {
			if r.Data.Merchant != "" || r.Data.Amount != 0 {
				if c.Previous == nil {
					c.Previous = map[string]Entry{}
				}
				if _, exists := c.Previous[r.File]; !exists {
					c.Previous[r.File] = r.Data
				}
			}
			r.State = "ocr"
		} else {
			if s.config().URL == "" {
				return errors.New("Atur model AI terlebih dahulu.")
			}
			r.State = "ai"
		}
		r.Confirmed = false
		r.Problem = ""
		r.VisionTried = false
		r.Drafts = nil
	case "confirm":
		if !analyze(c, 0).Held[i] {
			return errors.New("Lengkapi data dahulu.")
		}
		r.Confirmed = true
	case "edit":
		if !validDate(d.Date) || !amount(d.Amount) || strings.TrimSpace(d.Merchant) == "" {
			return errors.New("Lengkapi merchant, tanggal, dan total yang valid.")
		}
		r.Data = d
		r.Method = "Koreksi HRD"
		r.Drafts = nil
		r.Confirmed = false
		r.State = "edited"
		r.Problem = ""
	case "toggle":
		r.Excluded = !r.Excluded
		if !r.Excluded && r.State == "duplicate" {
			r.State = "ocr"
		}
	default:
		return errors.New("Aksi tidak dikenal")
	}
	c.Reviewed = false
	if e = s.save(c); e == nil {
		s.signal()
	}
	return e
}
func (s *Service) signal() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}
func (s *Service) worker() {
	for range s.wake {
		for {
			// Finish local OCR before waiting on an inference endpoint.
			var id string
			var index int
			s.mu.Lock()
			e := s.db.QueryRow(`SELECT claims.id, j.key FROM claims,json_each(body,'$.Receipts') j WHERE j.value->>'State' IN ('ocr','ai','vision') ORDER BY (j.value->>'State'='ocr') DESC,claims.rowid,j.key LIMIT 1`).Scan(&id, &index)
			s.mu.Unlock()
			if e == sql.ErrNoRows {
				break
			}
			if e != nil {
				time.Sleep(2 * time.Second)
				continue
			}
			if e = s.process(id, index); e != nil {
				time.Sleep(2 * time.Second)
			}
		}
	}
}
