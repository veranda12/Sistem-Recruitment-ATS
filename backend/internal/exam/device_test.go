package exam

import "testing"

const (
	uaWindows = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0 Safari/537.36"
	uaAndroid = "Mozilla/5.0 (Linux; Android 14; Pixel 8) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0 Mobile Safari/537.36"
	uaIPad    = "Mozilla/5.0 (iPad; CPU OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Mobile/15E148 Safari/604.1"
	// iPadOS 13+ Safari melapor sebagai Mac desktop; hanya maxTouchPoints yang membedakannya.
	uaMac = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Safari/605.1.15"
)

func TestDeviceDecision(t *testing.T) {
	cases := []struct {
		name   string
		policy string
		header string
		ua     string
		ok     bool
		reason string
	}{
		{"laptop 1440 fine Windows", DevicePolicyDesktopOnly, "screen=1440;pointer=fine;touch=0", uaWindows, true, ""},
		{"ponsel 390 coarse Android", DevicePolicyDesktopOnly, "screen=390;pointer=coarse;touch=5", uaAndroid, false, "device_mobile"},
		{"iPad UA lebar 1024", DevicePolicyDesktopOnly, "screen=1024;pointer=coarse;touch=5", uaIPad, false, "device_tablet"},
		{"iPadOS menyamar Mac", DevicePolicyDesktopOnly, "screen=1366;pointer=fine;touch=5", uaMac, false, "device_tablet"},
		{"Mac sungguhan tanpa layar sentuh", DevicePolicyDesktopOnly, "screen=1512;pointer=fine;touch=0", uaMac, true, ""},
		{"lebar 1023 fine", DevicePolicyDesktopOnly, "screen=1023;pointer=fine;touch=0", uaWindows, false, "screen_too_small"},
		{"lebar 1024 fine tepat batas", DevicePolicyDesktopOnly, "screen=1024;pointer=fine;touch=0", uaWindows, true, ""},
		{"UA desktop pointer coarse", DevicePolicyDesktopOnly, "screen=1920;pointer=coarse;touch=10", uaWindows, false, "device_touch"},
		{"laptop layar sentuh pointer utama fine", DevicePolicyDesktopOnly, "screen=1920;pointer=fine;touch=10", uaWindows, true, ""},
		{"header kosong desktop_only", DevicePolicyDesktopOnly, "", uaWindows, false, "device_unknown"},
		{"header rusak desktop_only", DevicePolicyDesktopOnly, "screen=abc;pointer=fine", uaWindows, false, "device_unknown"},
		{"pointer tak dikenal", DevicePolicyDesktopOnly, "screen=1440;pointer=pen", uaWindows, false, "device_unknown"},
		{"header tanpa pointer", DevicePolicyDesktopOnly, "screen=1440", uaWindows, false, "device_unknown"},
		{"header kosong any", DevicePolicyAny, "", "", true, ""},
		{"ponsel any", DevicePolicyAny, "screen=390;pointer=coarse;touch=5", uaAndroid, true, ""},
		{"header rusak any", DevicePolicyAny, "screen=-1;pointer=x", uaAndroid, true, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ok, reason := DeviceDecision(tc.policy, ParseDeviceHeader(tc.header), tc.ua)
			if ok != tc.ok || reason != tc.reason {
				t.Fatalf("DeviceDecision = (%v, %q), ingin (%v, %q)", ok, reason, tc.ok, tc.reason)
			}
		})
	}
}

func TestParseDeviceHeader(t *testing.T) {
	d := ParseDeviceHeader(" screen=1366 ; pointer=fine ; touch=0 ; extra=1")
	if !d.Valid || d.ScreenWidth != 1366 || d.Pointer != "fine" || d.MaxTouchPoints != 0 {
		t.Fatalf("hasil parse salah: %+v", d)
	}
	if ParseDeviceHeader("screen=99999;pointer=fine").Valid {
		t.Fatal("lebar di luar batas harus tidak valid")
	}
}

func TestNewPIN(t *testing.T) {
	seen := map[string]bool{}
	for range 200 {
		p, err := newPIN()
		if err != nil {
			t.Fatal(err)
		}
		if len(p) != 6 {
			t.Fatalf("PIN %q bukan 6 digit", p)
		}
		for _, r := range p {
			if r < '0' || r > '9' {
				t.Fatalf("PIN %q berisi non-digit", p)
			}
		}
		seen[p] = true
	}
	if len(seen) < 190 {
		t.Fatalf("PIN terlalu sering berulang: %d unik dari 200", len(seen))
	}
}
