package exam

import (
	"strconv"
	"strings"
)

// Kebijakan perangkat per jadwal (BRD 5.1, 5.6). Semua masukan berasal dari browser dan dapat dipalsukan:
// keputusan ini menyaring perangkat yang jujur dan memberi instruksi jelas, bukan jaminan anti-curang.
const (
	DevicePolicyAny         = "any"
	DevicePolicyDesktopOnly = "desktop_only"

	// MinDesktopWidth dibandingkan dengan screen.width (piksel CSS layar), bukan lebar jendela, agar laptop dengan
	// jendela setengah layar tidak ditolak di tengah ujian.
	MinDesktopWidth = 1024

	// DeviceHeader dikirim klien saat start dan saat membuka percobaan: "screen=1440;pointer=fine;touch=0".
	DeviceHeader = "X-Exam-Device"
)

var devicePolicies = []string{DevicePolicyAny, DevicePolicyDesktopOnly}

// DeviceInfo adalah laporan perangkat dari browser. Valid=false bila header kosong atau rusak.
type DeviceInfo struct {
	ScreenWidth    int
	Pointer        string // fine | coarse
	MaxTouchPoints int
	Valid          bool
}

// ParseDeviceHeader membaca header X-Exam-Device. Kunci yang tidak dikenal diabaikan; nilai rusak = tidak valid.
func ParseDeviceHeader(h string) DeviceInfo {
	d := DeviceInfo{}
	seen := 0
	for part := range strings.SplitSeq(h, ";") {
		k, v, ok := strings.Cut(strings.TrimSpace(part), "=")
		if !ok {
			continue
		}
		switch k {
		case "screen":
			n, err := strconv.Atoi(v)
			if err != nil || n <= 0 || n > 20000 {
				return DeviceInfo{}
			}
			d.ScreenWidth = n
			seen++
		case "pointer":
			if v != "fine" && v != "coarse" {
				return DeviceInfo{}
			}
			d.Pointer = v
			seen++
		case "touch":
			n, err := strconv.Atoi(v)
			if err != nil || n < 0 || n > 64 {
				return DeviceInfo{}
			}
			d.MaxTouchPoints = n
		}
	}
	d.Valid = seen == 2
	return d
}

// deviceClass menggolongkan perangkat untuk audit tanpa menyimpan user-agent mentah.
func deviceClass(d DeviceInfo, ua string) string {
	u := strings.ToLower(ua)
	switch {
	case strings.Contains(u, "ipad"), strings.Contains(u, "macintosh") && d.MaxTouchPoints > 1:
		return "tablet"
	case strings.Contains(u, "tablet"):
		return "tablet"
	case strings.Contains(u, "iphone"), strings.Contains(u, "android"), strings.Contains(u, "mobile"):
		return "mobile"
	case !d.Valid:
		return "unknown"
	case d.Pointer == "coarse":
		return "touch"
	}
	return "desktop"
}

// DeviceDecision memutuskan apakah perangkat boleh memulai atau membuka ujian. reason kosong bila boleh.
// desktop_only menolak bila data perangkat tidak ada, layar < 1024 px, pointer utama coarse, atau UA ponsel/tablet
// (termasuk iPadOS yang melapor sebagai Macintosh tetapi punya layar sentuh).
func DeviceDecision(policy string, d DeviceInfo, ua string) (ok bool, reason string) {
	if policy != DevicePolicyDesktopOnly {
		return true, ""
	}
	switch class := deviceClass(d, ua); {
	case !d.Valid:
		return false, "device_unknown"
	case class == "mobile" || class == "tablet":
		return false, "device_" + class
	case d.Pointer == "coarse":
		return false, "device_touch"
	case d.ScreenWidth < MinDesktopWidth:
		return false, "screen_too_small"
	}
	return true, ""
}

const deviceNotAllowedMsg = "Ujian ini wajib dikerjakan di Laptop/PC dengan layar minimal 1024 px. Buka kembali dari Laptop/PC; jawaban yang sudah tersimpan tidak hilang."
