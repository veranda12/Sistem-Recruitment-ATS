package exam

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Kraepelin/Pauli digital (BRD 5.2, UAT-38/39). Satu soal kraepelin dipecah menjadi satu butir per kolom.
// Peserta menjumlahkan dua angka berurutan dari atas ke bawah dan menulis digit terakhirnya.
// Hasilnya metrik kerja untuk ditinjau manusia, bukan lulus/tidak lulus otomatis.

// KraepelinAlgo menandai algoritma pembangkit deret; disimpan di metrik agar penilaian ulang memakai algoritma yang sama.
const KraepelinAlgo = 1

const (
	minKraepelinColumns, maxKraepelinColumns = 5, 60
	minKraepelinRows, maxKraepelinRows       = 10, 60
	minKraepelinSeconds, maxKraepelinSeconds = 10, 60
	// KraepelinPrepSeconds: waktu instruksi dan kolom latihan yang wajib tersedia di luar waktu kolom.
	KraepelinPrepSeconds = 180
	// Batas kecepatan manusia yang masuk akal (jawaban per detik); di atasnya kolom ditandai untuk ditinjau.
	kraepelinMaxPerSecond = 4.0
)

type KraepelinConfig struct {
	Columns          int `json:"columns"`
	Rows             int `json:"rows"`
	SecondsPerColumn int `json:"secondsPerColumn"`
}

func (k KraepelinConfig) Validate() map[string]string {
	f := map[string]string{}
	if k.Columns < minKraepelinColumns || k.Columns > maxKraepelinColumns {
		f["columns"] = fmt.Sprintf("Jumlah kolom %d sampai %d.", minKraepelinColumns, maxKraepelinColumns)
	}
	if k.Rows < minKraepelinRows || k.Rows > maxKraepelinRows {
		f["rows"] = fmt.Sprintf("Jumlah baris %d sampai %d.", minKraepelinRows, maxKraepelinRows)
	}
	if k.SecondsPerColumn < minKraepelinSeconds || k.SecondsPerColumn > maxKraepelinSeconds {
		f["secondsPerColumn"] = fmt.Sprintf("Waktu per kolom %d sampai %d detik.", minKraepelinSeconds, maxKraepelinSeconds)
	}
	return f
}

// MinDurationMinutes: durasi paket minimal agar semua kolom plus instruksi dan latihan muat.
func (k KraepelinConfig) MinDurationMinutes() int32 {
	return int32(math.Ceil(float64(k.Columns*k.SecondsPerColumn+KraepelinPrepSeconds) / 60))
}

func parseKraepelinConfig(raw []byte) (KraepelinConfig, error) {
	var k KraepelinConfig
	if err := json.Unmarshal(raw, &k); err != nil {
		return k, err
	}
	if len(k.Validate()) > 0 {
		return k, fmt.Errorf("konfigurasi kraepelin tidak valid: %s", raw)
	}
	return k, nil
}

// kraepelinDigits membangkitkan rows+1 angka 1 sampai 9 untuk satu kolom secara deterministik dari seed privat attempt.
// Peserta lain (seed lain) mendapat deret berbeda dengan sebaran yang sama, sehingga kesulitannya setara.
func kraepelinDigits(seed []byte, questionVersion uuid.UUID, column, rows int) string {
	var b strings.Builder
	label := fmt.Sprintf("kraepelin:%d:%s:%d", KraepelinAlgo, questionVersion, column)
	var block []byte
	for counter := uint64(0); b.Len() < rows+1; {
		if len(block) == 0 {
			m := hmac.New(sha256.New, seed)
			m.Write([]byte(label))
			var c [8]byte
			binary.BigEndian.PutUint64(c[:], counter)
			m.Write(c[:])
			block = m.Sum(nil)
			counter++
		}
		x := block[0]
		block = block[1:]
		// Rejection sampling: 252 = 28 x 9, sehingga 1 sampai 9 terdistribusi rata.
		if x < 252 {
			b.WriteByte('1' + x%9)
		}
	}
	return b.String()
}

// kraepelinKey: jawaban benar per baris = digit terakhir dari jumlah dua angka berurutan.
func kraepelinKey(digits string) string {
	out := make([]byte, len(digits)-1)
	for i := range out {
		out[i] = '0' + (digits[i]-'0'+digits[i+1]-'0')%10
	}
	return string(out)
}

func validKraepelinAnswer(s string, rows int) bool {
	if len(s) > rows {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// KraepelinColumn: hasil satu kolom. SavedAt = waktu server jawaban kolom terakhir diterima (nil bila kosong).
type KraepelinColumn struct {
	Column   int        `json:"column"`
	Answered int        `json:"answered"`
	Correct  int        `json:"correct"`
	Wrong    int        `json:"wrong"`
	SavedAt  *time.Time `json:"savedAt,omitempty"`
}

type KraepelinFlag struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Columns []int  `json:"columns,omitempty"`
}

// KraepelinMetrics: metrik baku kurva kerja. Kecepatan = rata-rata jawaban per kolom; Ketelitian = jumlah salah dan
// persentase benar; Keajegan = selisih kolom tertinggi dan terendah (makin kecil makin stabil); Ketahanan = kemiringan
// garis tren jawaban per kolom (positif = meningkat). Tidak ada norma: tafsiran diserahkan ke psikolog/HR.
type KraepelinMetrics struct {
	Algo             int               `json:"algo"`
	Columns          int               `json:"columns"`
	Rows             int               `json:"rows"`
	SecondsPerColumn int               `json:"secondsPerColumn"`
	PerColumn        []KraepelinColumn `json:"perColumn"`
	TotalAnswered    int               `json:"totalAnswered"`
	TotalCorrect     int               `json:"totalCorrect"`
	TotalWrong       int               `json:"totalWrong"`
	Accuracy         float64           `json:"accuracy"`
	Speed            float64           `json:"speed"`
	Stability        int               `json:"stability"`
	Endurance        float64           `json:"endurance"`
	TrendIntercept   float64           `json:"trendIntercept"`
	Highest          int               `json:"highest"`
	Lowest           int               `json:"lowest"`
	Flags            []KraepelinFlag   `json:"flags"`
}

func round2(x float64) float64 { return math.Round(x*100) / 100 }

// kraepelinAnswer: jawaban peserta untuk satu kolom.
type kraepelinAnswer struct {
	Digits  string
	SavedAt *time.Time
}

// BuildKraepelin menghitung metrik dari deret kunci per kolom dan jawaban per kolom (indeks 0 = kolom 1).
// Fungsi murni: dipakai finalisasi dan test, sehingga penilaian dapat diulang dari snapshot.
func BuildKraepelin(cfg KraepelinConfig, keys []string, answers []kraepelinAnswer) KraepelinMetrics {
	m := KraepelinMetrics{Algo: KraepelinAlgo, Columns: cfg.Columns, Rows: cfg.Rows, SecondsPerColumn: cfg.SecondsPerColumn,
		PerColumn: make([]KraepelinColumn, cfg.Columns), Flags: []KraepelinFlag{}}
	for c := 0; c < cfg.Columns; c++ {
		col := KraepelinColumn{Column: c + 1}
		if c < len(answers) {
			a := answers[c]
			col.Answered = len(a.Digits)
			for i := 0; i < len(a.Digits) && i < len(keys[c]); i++ {
				if a.Digits[i] == keys[c][i] {
					col.Correct++
				}
			}
			col.Wrong = col.Answered - col.Correct
			if col.Answered > 0 {
				col.SavedAt = a.SavedAt
			}
		}
		m.PerColumn[c] = col
		m.TotalAnswered += col.Answered
		m.TotalCorrect += col.Correct
		m.TotalWrong += col.Wrong
	}
	if m.TotalAnswered > 0 {
		m.Accuracy = round2(float64(m.TotalCorrect) / float64(m.TotalAnswered) * 100)
	}
	n := float64(cfg.Columns)
	m.Speed = round2(float64(m.TotalAnswered) / n)
	m.Highest, m.Lowest = m.PerColumn[0].Answered, m.PerColumn[0].Answered
	var sx, sy, sxy, sxx float64
	for _, col := range m.PerColumn {
		m.Highest = max(m.Highest, col.Answered)
		m.Lowest = min(m.Lowest, col.Answered)
		x, y := float64(col.Column), float64(col.Answered)
		sx, sy, sxy, sxx = sx+x, sy+y, sxy+x*y, sxx+x*x
	}
	m.Stability = m.Highest - m.Lowest
	// Regresi linear kuadrat terkecil: jawaban = intercept + slope x kolom.
	if d := n*sxx - sx*sx; d != 0 {
		slope := (n*sxy - sx*sy) / d
		m.Endurance = round2(slope)
		m.TrendIntercept = round2((sy - slope*sx) / n)
	}
	m.Flags = kraepelinFlags(cfg, m.PerColumn)
	return m
}

// kraepelinFlags: tanda untuk ditinjau manusia, bukan vonis. Timer kolom berjalan di perangkat agar ujian tahan putus
// koneksi; server memeriksa jejak waktu simpan (waktu server) untuk pola yang tidak mungkin terjadi pada pengerjaan wajar.
func kraepelinFlags(cfg KraepelinConfig, cols []KraepelinColumn) []KraepelinFlag {
	flags := []KraepelinFlag{}
	var fast []int
	limit := int(math.Ceil(float64(cfg.SecondsPerColumn) * kraepelinMaxPerSecond))
	for _, c := range cols {
		if c.Answered > limit {
			fast = append(fast, c.Column)
		}
	}
	if len(fast) > 0 {
		flags = append(flags, KraepelinFlag{Code: "speed_implausible", Columns: fast,
			Message: fmt.Sprintf("Jumlah jawaban melebihi %d per kolom (lebih dari %.0f per detik).", limit, kraepelinMaxPerSecond)})
	}
	// Antrean autosave mengirim kolom berurutan; kolom yang tersimpan jauh setelah kolom sesudahnya berarti dikerjakan ulang.
	var back []int
	var first, last *KraepelinColumn
	for i := range cols {
		c := &cols[i]
		if c.SavedAt == nil {
			continue
		}
		if first == nil {
			first = c
		}
		for j := i + 1; j < len(cols); j++ {
			if cols[j].SavedAt != nil {
				if c.SavedAt.Sub(*cols[j].SavedAt) > 5*time.Second {
					back = append(back, c.Column)
				}
				break
			}
		}
		last = c
	}
	if len(back) > 0 {
		flags = append(flags, KraepelinFlag{Code: "column_revisited", Columns: back,
			Message: "Jawaban kolom ini diterima server setelah kolom berikutnya: kolom kemungkinan dikerjakan ulang."})
	}
	// Rentang waktu simpan kolom pertama dan terakhir yang terisi tidak boleh jauh melebihi waktu kolom di antaranya.
	if first != nil && last != nil && last.Column > first.Column {
		expected := time.Duration(last.Column-first.Column) * time.Duration(cfg.SecondsPerColumn) * time.Second
		grace := time.Duration(cfg.SecondsPerColumn)*time.Second + 15*time.Second
		if span := last.SavedAt.Sub(*first.SavedAt); span > expected+grace {
			flags = append(flags, KraepelinFlag{Code: "duration_exceeded",
				Message: fmt.Sprintf("Jawaban kolom %d sampai %d diterima server dalam rentang %s, lebih lama dari waktu kolom %s: koneksi sempat terputus, timer dijeda, atau kolom diulang. Periksa catatan perilaku.",
					first.Column, last.Column, span.Round(time.Second), expected)})
		}
	}
	return flags
}
