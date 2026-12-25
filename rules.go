package main

import "fmt"

type Analysis struct {
	Claim           Claim
	Total, Delta    int64
	Active, Missing int
	Flags, Checks   []string
}

func analyze(c Claim, limit int64) Analysis {
	a := Analysis{Claim: c, Flags: []string{}, Checks: []string{}}
	hashes := map[string]int{}
	for i, r := range c.Receipts {
		prefix := fmt.Sprintf("Nota %d · ", i+1)
		if n := hashes[r.Hash]; n != 0 {
			msg := fmt.Sprintf("File identik dengan nota %d", n)
			if r.Excluded {
				msg += " (dikecualikan)"
			}
			a.Flags = append(a.Flags, prefix+msg)
		} else {
			hashes[r.Hash] = i + 1
		}
		if r.Excluded {
			continue
		}
		if pending(r) {
			a.Active++
			continue
		}
		if r.State == "manual" {
			a.Missing++
			a.Checks = append(a.Checks, prefix+r.Problem)
			continue
		}
		d := r.Data
		a.Total += d.Amount
		if r.Score < 70 && r.State != "edited" {
			a.Checks = append(a.Checks, prefix+"Keyakinan OCR rendah. Cocokkan dengan dokumen asli.")
		}
		if d.Date < c.Trip.Depart || d.Date > c.Trip.Return {
			a.Flags = append(a.Flags, prefix+"Tanggal di luar periode perjalanan.")
		}
		if d.Category == "Konsumsi" && limit > 0 && d.Amount > limit {
			a.Flags = append(a.Flags, prefix+"Melebihi batas konsumsi per nota.")
		}
		if d.Concern != "" {
			a.Flags = append(a.Flags, prefix+d.Concern)
		}
	}
	a.Delta = c.Trip.Claim - a.Total
	if a.Active+a.Missing == 0 && a.Delta != 0 {
		a.Flags = append(a.Flags, "Jumlah pengajuan berbeda dari total nota yang dihitung.")
	}
	return a
}
func (s *Service) Detail(id string) (Analysis, error) {
	c, e := s.Get(id)
	return analyze(c, s.Settings().Meal), e
}
