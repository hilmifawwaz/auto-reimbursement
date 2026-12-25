package main

import (
	"errors"
	"fmt"
	"path/filepath"
)

func (s *Service) AIConsent(id, endpoint string, allow bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cfg := s.config()
	if allow && (endpoint == "" || endpoint != cfg.URL) {
		return errors.New("Server berubah. Buka ulang pengajuan.")
	}
	c, e := s.Get(id)
	if e != nil {
		return e
	}
	for _, r := range c.Receipts {
		if pending(r) {
			return errors.New("Tunggu pembacaan seluruh bukti selesai.")
		}
	}
	waiting := false
	for _, r := range c.Receipts {
		if !r.Excluded && r.State == "consent" {
			waiting = true
		}
	}
	if !waiting {
		return errors.New("Tidak ada permintaan izin yang tertunda.")
	}
	if allow {
		c.AIEndpoint = endpoint
	} else {
		c.AIEndpoint = ""
	}
	for i := range c.Receipts {
		r := &c.Receipts[i]
		if r.State != "consent" || r.Excluded {
			continue
		}
		if allow {
			r.State = "ai"
			if len(r.Drafts) > 0 || needsVision(*r, cfg) {
				r.State = "vision"
			}
			r.VisionTried = false
			r.Problem = ""
		} else {
			r.State = "done"
			r.Problem = "Analisis AI dilewati atas pilihan HRD. Hasil OCR tersedia secara lokal."
		}
	}
	c.Reviewed = false
	if e = s.save(c); e == nil {
		s.signal()
	}
	return e
}

func requestVision(r Receipt) Receipt {
	r.State = "vision"
	r.VisionTried = false
	return r
}
func needsVision(r Receipt, cfg Config) bool {
	return r.Score < cfg.OCRThreshold || r.Text == "" || len(r.Text) > 40000
}

// Flatten multiple transactions while retaining their document, page and crop coordinates.
// Existing indices remain stable when a worker adds evidence to a claim.
func transactions(r Receipt, entries []Entry) []Receipt {
	var result []Receipt
	for _, d := range entries {
		x := r
		x.Data = d
		x.Drafts = nil
		x.State = "done"
		x.Problem = ""
		if r.Method == "AI Vision" && len(r.Drafts) == 1 && len(entries) == 1 {
			old := r.Drafts[0].Amount
			if amount(old) && amount(d.Amount) && old != d.Amount {
				x.Problem = fmt.Sprintf("Hasil teks %s berbeda dengan pembacaan gambar %s.", rupiah(old), rupiah(d.Amount))
			}
		}
		result = append(result, x)
	}
	return result
}
func (s *Service) extract(c Claim, r Receipt, cfg Config) []Receipt {
	fail := func(msg string) []Receipt { r.State = "done"; r.Problem = msg; return []Receipt{r} }
	if cfg.URL == "" {
		return fail("AI belum aktif. Hasil OCR tersedia secara lokal.")
	}
	// Gate both text and images, including loopback, retries and resumed work.
	if cfg.URL != c.AIEndpoint {
		r.State = "consent"
		r.VisionTried = false
		r.Problem = ""
		return []Receipt{r}
	}
	vision := r.State == "vision"
	if !vision && needsVision(r, cfg) {
		return []Receipt{requestVision(r)}
	}
	picture := ""
	if vision {
		var err error
		picture, err = s.preview(c.ID, r)
		if err != nil {
			return fail(err.Error())
		}
		r.VisionTried = true
	}
	entries, e := s.infer(cfg, "", c.Trip, r.Text, false, picture)
	if vision {
		if e != nil {
			if len(r.Drafts) > 1 {
				rows := transactions(r, r.Drafts)
				for i := range rows {
					rows[i].State = "done"
					rows[i].Problem = "Vision gagal. Periksa hasil teks sementara."
				}
				return rows
			}
			return fail("Vision gagal. Pastikan model mendukung gambar. " + e.Error())
		}
		if len(entries) < len(r.Drafts) {
			return fail("Jumlah transaksi dari gambar berbeda dengan hasil teks. Periksa semua bukti.")
		}
		r.Method = "AI Vision"
	} else {
		if e != nil && e != invalidAI {
			return fail(e.Error())
		}
		r.Method = "OCR + AI"
		if len(entries) > 0 {
			r.Data = entries[0]
			r.Drafts = entries
		}
		if e != nil || len(entries) != 1 || needsImageCheck(entries[0]) {
			return []Receipt{requestVision(r)}
		}
	}
	return transactions(r, entries)
}

func (s *Service) process(id string, i int) error {
	c, e := s.Get(id)
	if e != nil {
		return e
	}
	r := c.Receipts[i]
	cfg := s.config()
	var rows []Receipt
	if r.State == "ocr" {
		rows = scan(s.tess, filepath.Join(s.dir, id, r.File), r)

	} else {
		// Persist the attempt before sending an image so a restart cannot resend it automatically.
		if r.State == "vision" && r.VisionTried {
			r.State = "done"
			r.Problem = "Analisis gambar terputus. Jalankan ulang secara manual."
			rows = []Receipt{r}
		} else {
			if r.State == "vision" && cfg.URL != "" && cfg.URL == c.AIEndpoint {
				s.mu.Lock()
				c, e = s.Get(id)
				if e == nil {
					c.Receipts[i].VisionTried = true
					e = s.save(c)
				}
				s.mu.Unlock()
				if e != nil {
					return e
				}
			}
			rows = s.extract(c, r, cfg)
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	c, e = s.Get(id)
	if e != nil {
		return e
	}
	c.Receipts[i] = rows[0]
	c.Receipts = append(c.Receipts, rows[1:]...)
	return s.save(c)
}
