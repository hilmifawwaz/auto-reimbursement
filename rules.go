package main

import (
	"fmt"
	"strings"
)

type Finding struct {
	Index         int
	Title, Reason string
	Amount        int64
}
type Analysis struct {
	Claim                                      Claim
	Total, Delta                               int64
	Active, Missing, Documents, Count, Consent int
	Endpoint                                   string
	Flags                                      []Finding
	Counted, Held                              []bool
}

func related(a, b Receipt) bool {
	x, y := a.Data, b.Data
	if x.Amount != y.Amount || x.Date != y.Date {
		return false
	}
	payment := func(d Entry) bool {
		return d.Kind == "payment" || strings.Contains(strings.ToLower(d.Merchant+" "+d.Items), "qris")
	}
	return payment(x) || payment(y) || strings.TrimSpace(x.Merchant) != "" && strings.EqualFold(strings.TrimSpace(x.Merchant), strings.TrimSpace(y.Merchant)) ||
		a.Hash != "" && a.Hash == b.Hash && a.File != b.File
}

func rupiah(n int64) string {
	digits := fmt.Sprint(n)
	for i := len(digits) - 3; i > 0; i -= 3 {
		digits = digits[:i] + "." + digits[i:]
	}
	return "Rp" + digits
}

func analyze(c Claim, limit int64) Analysis {
	a := Analysis{Claim: c, Flags: []Finding{}, Counted: make([]bool, len(c.Receipts)), Held: make([]bool, len(c.Receipts))}
	hashes := map[string]int{}
	files := map[string]bool{}
	for i, r := range c.Receipts {
		d := r.Data
		title := ""
		var notes []string
		add := func(heading, msg string) {
			msg = strings.TrimSpace(msg)
			if msg == "" {
				return
			}
			for _, n := range notes {
				if n == msg {
					return
				}
			}
			if title == "" {
				title = heading
			}
			notes = append(notes, msg)
		}
		if !files[r.File] {
			files[r.File] = true
			a.Documents++
			if n := hashes[r.Hash]; n != 0 && r.Hash != "" {
				add("Duplikat dokumen", fmt.Sprintf("File identik dengan bukti %d.", n))
			} else {
				hashes[r.Hash] = i + 1
			}
		}
		switch {
		case r.Excluded:
			if title != "" {
				add(title, "Tidak dihitung.")
			}
		case pending(r):
			a.Active++
		case r.State == "consent":
			a.Consent++
		default:
			// Legacy manual rows are evaluated locally using the same amount rules.
			valid := reliableAmount(d)
			if !valid {
				if d.Calculated != 0 && d.Calculated != d.Amount {
					add("Total rincian berbeda", fmt.Sprintf("Jumlah rincian %s berbeda dari total %s.", rupiah(d.Calculated), rupiah(d.Amount)))
				} else {
					add("Nominal belum pasti", "Nominal akhir tidak dapat ditentukan.")
				}
			} else if !r.Confirmed {
				for j, prev := range c.Receipts[:i] {
					if a.Counted[j] && related(r, prev) {
						add("Kemungkinan pembayaran ganda", fmt.Sprintf("Nominal dan informasi transaksi cocok dengan bukti %d.", j+1))
						a.Held[i] = true
						break
					}
				}
			}
			if validDate(d.Date) {
				if d.Date < c.Trip.Depart || d.Date > c.Trip.Return {
					add("Di luar periode dinas", "Tanggal transaksi berada di luar tanggal berangkat dan pulang.")
				}
			} else if valid {
				add("Tanggal belum terbaca", "Tanggal transaksi belum dapat dicocokkan dengan periode dinas.")
			}
			if d.Category == "Konsumsi" && limit > 0 && d.Amount > limit {
				add("Batas konsumsi terlampaui", "Batas per nota "+rupiah(limit)+".")
			}
			add("Temuan kontekstual", d.Concern)
			if valid && strings.TrimSpace(d.Merchant) == "" {
				add("Merchant belum terbaca", "Nama merchant belum dapat dipastikan.")
			}
			if r.Problem != "" && r.Problem != "Merchant, tanggal, atau nominal belum pasti." {
				heading := "Catatan analisis"
				if strings.HasPrefix(r.Problem, "Hasil teks ") {
					heading = "Perbedaan pembacaan nominal"
				}
				add(heading, r.Problem)
			}
			add("Informasi bukti kurang jelas", d.Uncertainty)
			if r.Score < 70 && r.State != "edited" && r.Method != "AI Vision" && r.Text != "" {
				add("Skor OCR rendah", fmt.Sprintf("Skor OCR %d/100.", r.Score))
			}
			if valid && !a.Held[i] {
				a.Counted[i] = true
				a.Total += d.Amount
				a.Count++
				if title != "" {
					add(title, rupiah(d.Amount)+" masuk dalam total.")
				}
			} else {
				a.Missing++
				add(title, "Tidak dihitung dalam total.")
			}
		}
		if title != "" {
			a.Flags = append(a.Flags, Finding{i, title, strings.Join(notes, " "), d.Amount})
		}
	}
	a.Delta = c.Trip.Claim - a.Total
	if a.Active+a.Consent == 0 && a.Delta != 0 {
		a.Flags = append(a.Flags, Finding{-1, "Selisih pengajuan", "Selisih dihitung dari nominal pengajuan dan transaksi yang masuk dalam total.", a.Delta})
	}
	return a
}
func (s *Service) Detail(id string) (Analysis, error) {
	c, e := s.Get(id)
	cfg := s.config()
	a := analyze(c, cfg.Meal)
	a.Endpoint = cfg.URL
	return a, e
}
