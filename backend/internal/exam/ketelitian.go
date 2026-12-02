package exam

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
)

// Ketelitian & Kecepatan (BRD 5.2, UAT-38). Peserta menandai setiap pasangan teks SAMA (S) atau BEDA (B).
// Pasangan dibangkitkan deterministik dari seed attempt; satu butir attempt = satu halaman berisi KetelitianPerPage pasangan.
// Skor objektif dengan koreksi tebakan: maks(benar - salah, 0) / jumlah pasangan x 100.

const (
	KetelitianAlgo    = 1
	KetelitianPerPage = 10

	minKetelitianPairs, maxKetelitianPairs     = 20, 200
	minKetelitianSeconds, maxKetelitianSeconds = 60, 1800
	// Batas kecepatan manusia yang masuk akal (pasangan per detik); di atasnya hasil ditandai untuk ditinjau.
	ketelitianMaxPerSecond = 1.5
)

type KetelitianConfig struct {
	Pairs   int `json:"pairs"`
	Seconds int `json:"seconds"`
}

func (k KetelitianConfig) Validate() map[string]string {
	f := map[string]string{}
	if k.Pairs < minKetelitianPairs || k.Pairs > maxKetelitianPairs {
		f["pairs"] = fmt.Sprintf("Jumlah pasangan %d sampai %d.", minKetelitianPairs, maxKetelitianPairs)
	}
	if k.Seconds < minKetelitianSeconds || k.Seconds > maxKetelitianSeconds {
		f["seconds"] = fmt.Sprintf("Waktu tes %d sampai %d detik.", minKetelitianSeconds, maxKetelitianSeconds)
	}
	return f
}

func (k KetelitianConfig) Pages() int { return (k.Pairs + KetelitianPerPage - 1) / KetelitianPerPage }

// MinDurationMinutes: durasi paket minimal = waktu tes + instruksi dan latihan.
func (k KetelitianConfig) MinDurationMinutes() int32 {
	return int32(math.Ceil(float64(k.Seconds+KraepelinPrepSeconds) / 60))
}

// pageSize: jumlah pasangan pada halaman (indeks 1); halaman terakhir bisa lebih sedikit.
func (k KetelitianConfig) pageSize(page int) int {
	return min(KetelitianPerPage, k.Pairs-(page-1)*KetelitianPerPage)
}

func parseKetelitianConfig(raw []byte) (KetelitianConfig, error) {
	var k KetelitianConfig
	if err := json.Unmarshal(raw, &k); err != nil {
		return k, err
	}
	if len(k.Validate()) > 0 {
		return k, fmt.Errorf("konfigurasi ketelitian tidak valid: %s", raw)
	}
	return k, nil
}

// KetelitianPair: satu pasangan untuk peserta. Same tidak dikirim ke peserta (lihat KetelitianPairDTO).
type KetelitianPair struct {
	Left, Right string
	Same        bool
}

type KetelitianPairDTO struct {
	Left  string `json:"left"`
	Right string `json:"right"`
}

// byteStream: deret byte HMAC-SHA256(seed, label || counter) untuk pembangkitan deterministik.
type byteStream struct {
	seed    []byte
	label   string
	counter uint64
	block   []byte
}

func (s *byteStream) next() byte {
	if len(s.block) == 0 {
		m := hmac.New(sha256.New, s.seed)
		m.Write([]byte(s.label))
		var c [8]byte
		binary.BigEndian.PutUint64(c[:], s.counter)
		m.Write(c[:])
		s.block = m.Sum(nil)
		s.counter++
	}
	b := s.block[0]
	s.block = s.block[1:]
	return b
}

// intn: bilangan 0..n-1 tanpa bias (rejection sampling), n <= 256.
func (s *byteStream) intn(n int) int {
	limit := 256 - 256%n
	for {
		if x := int(s.next()); x < limit {
			return x % n
		}
	}
}

const (
	ketelitianDigits = "0123456789"
	// Tanpa I, O, Q agar tidak tertukar dengan 1 dan 0 secara tidak adil.
	ketelitianCode = "ABCDEFGHJKLMNPRSTUVWXYZ0123456789"
)

// Pengganti yang mirip bentuknya: perbedaan halus seperti pada tes ketelitian kertas.
var ketelitianLookAlike = map[byte]string{
	'0': "896", '1': "74", '2': "57", '3': "85", '4': "19", '5': "632", '6': "805", '7': "12", '8': "306", '9': "804",
	'B': "8RP", 'C': "GE", 'D': "B0P", 'E': "FC", 'F': "EP", 'G': "C6", 'H': "NM", 'K': "XR", 'M': "NW", 'N': "MH",
	'P': "RF", 'R': "PB", 'S': "58", 'U': "VW", 'V': "UY", 'W': "MV", 'X': "KY", 'Y': "VX", 'Z': "27",
}

// ketelitianPairs membangkitkan pasangan satu halaman. Sekitar separuh pasangan berbeda tepat satu karakter.
func ketelitianPairs(seed []byte, questionVersion uuid.UUID, page, count int) []KetelitianPair {
	out := make([]KetelitianPair, count)
	for i := range out {
		s := &byteStream{seed: seed, label: fmt.Sprintf("ketelitian:%d:%s:%d:%d", KetelitianAlgo, questionVersion, page, i)}
		var left string
		switch s.intn(3) {
		case 0: // nomor panjang, mis. nomor induk atau rekening
			left = randomFrom(s, ketelitianDigits, 7+s.intn(4))
		case 1: // kode barang/part
			left = randomFrom(s, ketelitianCode, 6+s.intn(3))
		default: // nomor telepon berformat
			left = "08" + randomFrom(s, ketelitianDigits, 2) + "-" + randomFrom(s, ketelitianDigits, 4) + "-" + randomFrom(s, ketelitianDigits, 4)
		}
		p := KetelitianPair{Left: left, Right: left, Same: s.intn(2) == 0}
		if !p.Same {
			p.Right = alterOne(s, left)
		}
		out[i] = p
	}
	return out
}

func randomFrom(s *byteStream, alphabet string, n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = alphabet[s.intn(len(alphabet))]
	}
	return string(b)
}

// alterOne mengganti tepat satu karakter (bukan tanda hubung) dengan karakter yang mirip bentuknya.
func alterOne(s *byteStream, v string) string {
	var pos []int
	for i := 0; i < len(v); i++ {
		if _, ok := ketelitianLookAlike[v[i]]; ok {
			pos = append(pos, i)
		}
	}
	b := []byte(v)
	i := pos[s.intn(len(pos))]
	alts := ketelitianLookAlike[b[i]]
	b[i] = alts[s.intn(len(alts))]
	return string(b)
}

func validKetelitianMarks(m string, size int) bool {
	if len(m) > size {
		return false
	}
	for i := 0; i < len(m); i++ {
		if m[i] != 'S' && m[i] != 'B' && m[i] != '-' {
			return false
		}
	}
	return true
}

type KetelitianPage struct {
	Page     int        `json:"page"`
	Pairs    int        `json:"pairs"`
	Answered int        `json:"answered"`
	Correct  int        `json:"correct"`
	Wrong    int        `json:"wrong"`
	SavedAt  *time.Time `json:"savedAt,omitempty"`
}

// KetelitianMetrics: Kecepatan = pasangan dijawab per menit; Ketelitian = persen benar dari yang dijawab;
// skor = maks(benar - salah, 0) / jumlah pasangan x 100 (koreksi tebakan).
type KetelitianMetrics struct {
	Algo          int              `json:"algo"`
	Pairs         int              `json:"pairs"`
	Seconds       int              `json:"seconds"`
	PerPage       []KetelitianPage `json:"perPage"`
	TotalAnswered int              `json:"totalAnswered"`
	TotalCorrect  int              `json:"totalCorrect"`
	TotalWrong    int              `json:"totalWrong"`
	Accuracy      float64          `json:"accuracy"`
	PerMinute     float64          `json:"perMinute"`
	Score         float64          `json:"score"`
	Flags         []KraepelinFlag  `json:"flags"`
}

type ketelitianAnswer struct {
	Marks   string
	SavedAt *time.Time
}

// BuildKetelitian menilai jawaban per halaman terhadap kunci (true = SAMA). Fungsi murni.
func BuildKetelitian(cfg KetelitianConfig, keys [][]bool, answers []ketelitianAnswer) KetelitianMetrics {
	m := KetelitianMetrics{Algo: KetelitianAlgo, Pairs: cfg.Pairs, Seconds: cfg.Seconds, PerPage: make([]KetelitianPage, cfg.Pages()), Flags: []KraepelinFlag{}}
	var first, last *time.Time
	for p := range m.PerPage {
		pg := KetelitianPage{Page: p + 1, Pairs: len(keys[p])}
		if p < len(answers) {
			a := answers[p]
			for i := 0; i < len(a.Marks) && i < len(keys[p]); i++ {
				if a.Marks[i] == '-' {
					continue
				}
				pg.Answered++
				if (a.Marks[i] == 'S') == keys[p][i] {
					pg.Correct++
				}
			}
			pg.Wrong = pg.Answered - pg.Correct
			if pg.Answered > 0 && a.SavedAt != nil {
				pg.SavedAt = a.SavedAt
				if first == nil || a.SavedAt.Before(*first) {
					first = a.SavedAt
				}
				if last == nil || a.SavedAt.After(*last) {
					last = a.SavedAt
				}
			}
		}
		m.PerPage[p] = pg
		m.TotalAnswered += pg.Answered
		m.TotalCorrect += pg.Correct
		m.TotalWrong += pg.Wrong
	}
	if m.TotalAnswered > 0 {
		m.Accuracy = round2(float64(m.TotalCorrect) / float64(m.TotalAnswered) * 100)
	}
	m.PerMinute = round2(float64(m.TotalAnswered) / (float64(cfg.Seconds) / 60))
	m.Score = round2(float64(max(m.TotalCorrect-m.TotalWrong, 0)) / float64(cfg.Pairs) * 100)
	if limit := int(math.Ceil(float64(cfg.Seconds) * ketelitianMaxPerSecond)); m.TotalAnswered > limit {
		m.Flags = append(m.Flags, KraepelinFlag{Code: "speed_implausible",
			Message: fmt.Sprintf("%d pasangan dijawab dalam %d detik, melebihi %.1f pasangan per detik.", m.TotalAnswered, cfg.Seconds, ketelitianMaxPerSecond)})
	}
	if first != nil && last != nil {
		limit := time.Duration(cfg.Seconds)*time.Second + 30*time.Second
		if span := last.Sub(*first); span > limit {
			m.Flags = append(m.Flags, KraepelinFlag{Code: "duration_exceeded",
				Message: fmt.Sprintf("Jawaban diterima server dalam rentang %s, lebih lama dari waktu tes %ds: koneksi sempat terputus, timer dijeda, atau halaman diulang. Periksa catatan perilaku.", span.Round(time.Second), cfg.Seconds)})
		}
	}
	return m
}

// ketelitianKeys: kunci SAMA/BEDA semua halaman, dibangkitkan ulang dari seed.
func ketelitianKeys(seed []byte, qv uuid.UUID, cfg KetelitianConfig) [][]bool {
	keys := make([][]bool, cfg.Pages())
	for p := range keys {
		for _, pr := range ketelitianPairs(seed, qv, p+1, cfg.pageSize(p+1)) {
			keys[p] = append(keys[p], pr.Same)
		}
	}
	return keys
}
