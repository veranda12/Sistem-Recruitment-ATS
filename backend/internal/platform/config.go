package platform

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config adalah konfigurasi proses yang divalidasi saat start. Nilai rahasia tidak pernah dicetak.
type Config struct {
	Env            string // development | test | staging | production
	HTTPAddr       string
	PublicOrigin   string
	DatabaseURL    string
	DBMaxConns     int32
	RedisURL       string
	OrgSlug        string
	LogLevel       string
	TrustedProxies []string

	SessionKey     []byte // HMAC untuk token CSRF
	NIKEncKey      []byte // AES-256-GCM
	NIKEncKeyVer   int
	NIKIndexKey    []byte // HMAC-SHA256 blind index
	NIKIndexKeyVer int

	StaffIdleTimeout     time.Duration
	CandidateIdleTimeout time.Duration
	SessionAbsolute      time.Duration

	MailDir               string // sink email dev (file .eml)
	SMTPAddr              string
	SMTPUsername          string // kosong = relay tanpa login
	SMTPPassword          string
	SMTPImplicitTLS       bool // SMTP_TLS=implicit (port 465); default STARTTLS bila server mendukung
	MailFrom              string
	WhatsAppMode          string // off | file (dev). Penyedia produksi belum disambungkan.
	WhatsAppDir           string
	ObjectDir             string
	StrictSensitiveLimits bool

	WorkerPollInterval time.Duration
	WorkerConcurrency  int

	// RateLimitScale mengalikan semua kuota rate limit. Hanya untuk uji otomatis dari satu IP; wajib 1 di produksi.
	RateLimitScale int

	MetricsAddr string // /metrics internal; kosong = nonaktif

	// ScanCommand: pemindai malware eksternal (mis. "clamdscan --no-summary"). Kosong = dokumen tetap pending.
	ScanCommand string

	// MFARequiredRoles: peran staf yang wajib MFA. Default produksi: super_admin,hr_admin.
	MFARequiredRoles []string

	// Interpretasi AI (pekerjaan 1-5): LLM lokal lewat API Ollama. Kosong = fitur AI tidak tersedia (proses inti tetap
	// berjalan). Alamat wajib lokal/jaringan privat agar data tidak dikirim ke model publik (BRD K-16).
	AIOllamaURL   string
	AIOllamaModel string
	AITimeout     time.Duration
}

// LocalAIHost: host loopback, IP privat, nama tanpa titik, atau domain lokal (.local/.lan/.internal/.home.arpa).
// Nama domain lain ditolak walau mungkin mengarah ke jaringan internal, agar konfigurasi publik tidak lolos tanpa sengaja.
func LocalAIHost(host string) bool {
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	host = strings.Trim(strings.ToLower(host), "[]")
	if host == "" {
		return false
	}
	if ip := net.ParseIP(host); ip != nil {
		return ip.IsLoopback() || ip.IsPrivate()
	}
	if host == "localhost" || !strings.Contains(host, ".") {
		return true
	}
	for _, s := range []string{".localhost", ".local", ".lan", ".internal", ".home.arpa"} {
		if strings.HasSuffix(host, s) {
			return true
		}
	}
	return false
}

func (c Config) IsProduction() bool { return c.Env == "production" }

// LoadConfig membaca environment dan mengembalikan semua kesalahan sekaligus agar operator bisa memperbaiki sekali jalan.
func LoadConfig() (Config, error) {
	var errs []string
	get := func(k, def string) string {
		if v, ok := os.LookupEnv(k); ok && v != "" {
			return v
		}
		return def
	}
	key := func(k string, required bool) []byte {
		v := os.Getenv(k)
		if v == "" {
			if required {
				errs = append(errs, k+" wajib diisi (32 byte base64)")
			}
			return nil
		}
		b, err := base64.StdEncoding.DecodeString(v)
		if err != nil || len(b) != 32 {
			errs = append(errs, k+" harus 32 byte dalam base64")
			return nil
		}
		return b
	}
	atoi := func(k string, def int) int {
		v := get(k, strconv.Itoa(def))
		n, err := strconv.Atoi(v)
		if err != nil {
			errs = append(errs, k+" harus bilangan bulat")
			return def
		}
		return n
	}
	dur := func(k string, def time.Duration) time.Duration {
		v := get(k, def.String())
		d, err := time.ParseDuration(v)
		if err != nil || d <= 0 {
			errs = append(errs, k+" harus durasi Go, contoh 30m")
			return def
		}
		return d
	}

	c := Config{
		Env:          get("APP_ENV", "development"),
		HTTPAddr:     get("HTTP_ADDR", "127.0.0.1:8080"),
		PublicOrigin: strings.TrimRight(get("PUBLIC_ORIGIN", "http://localhost:5173"), "/"),
		DatabaseURL:  os.Getenv("DATABASE_URL"),
		DBMaxConns:   int32(atoi("DB_MAX_CONNS", 20)),
		RedisURL:     os.Getenv("REDIS_URL"),
		OrgSlug:      get("ORG_SLUG", "arunika"),
		LogLevel:     get("LOG_LEVEL", "info"),

		SessionKey:     key("SESSION_KEY", true),
		NIKEncKey:      key("NIK_ENC_KEY", true),
		NIKEncKeyVer:   atoi("NIK_ENC_KEY_VERSION", 1),
		NIKIndexKey:    key("NIK_INDEX_KEY", true),
		NIKIndexKeyVer: atoi("NIK_INDEX_KEY_VERSION", 1),

		StaffIdleTimeout:     dur("SESSION_IDLE_STAFF", 30*time.Minute),
		CandidateIdleTimeout: dur("SESSION_IDLE_CANDIDATE", 2*time.Hour),
		SessionAbsolute:      dur("SESSION_ABSOLUTE", 12*time.Hour),

		MailDir:               get("MAIL_DIR", ".data/mail"),
		SMTPAddr:              os.Getenv("SMTP_ADDR"),
		SMTPUsername:          os.Getenv("SMTP_USERNAME"),
		SMTPPassword:          os.Getenv("SMTP_PASSWORD"),
		SMTPImplicitTLS:       get("SMTP_TLS", "starttls") == "implicit",
		WhatsAppMode:          get("WHATSAPP_MODE", "off"),
		WhatsAppDir:           get("WHATSAPP_DIR", ".data/whatsapp"),
		MailFrom:              get("MAIL_FROM", "Rekrutmen <no-reply@arunika.example>"),
		ObjectDir:             get("OBJECT_DIR", ".data/objects"),
		StrictSensitiveLimits: get("STRICT_SENSITIVE_LIMITS", "true") == "true",

		WorkerPollInterval: dur("WORKER_POLL_INTERVAL", time.Second),
		WorkerConcurrency:  atoi("WORKER_CONCURRENCY", 4),
		RateLimitScale:     atoi("RATE_LIMIT_SCALE", 1),
		MetricsAddr:        os.Getenv("METRICS_ADDR"),
		ScanCommand:        os.Getenv("SCAN_COMMAND"),

		AIOllamaURL:   strings.TrimRight(os.Getenv("AI_OLLAMA_URL"), "/"),
		AIOllamaModel: os.Getenv("AI_OLLAMA_MODEL"),
		AITimeout:     dur("AI_TIMEOUT", 3*time.Minute),
	}
	if c.AIOllamaURL != "" {
		if u, err := url.Parse(c.AIOllamaURL); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			errs = append(errs, "AI_OLLAMA_URL harus URL http(s), contoh http://127.0.0.1:11434")
		} else if !LocalAIHost(u.Host) {
			errs = append(errs, "AI_OLLAMA_URL wajib server lokal/jaringan privat (data tidak boleh dikirim ke model publik)")
		}
		if c.AIOllamaModel == "" {
			errs = append(errs, "AI_OLLAMA_MODEL wajib diisi bila AI_OLLAMA_URL diisi, contoh qwen2.5:7b")
		}
	}
	mfaRoles := os.Getenv("MFA_REQUIRED_ROLES")
	if mfaRoles == "" && c.IsProduction() {
		mfaRoles = "super_admin,hr_admin"
	}
	for _, r := range strings.Split(mfaRoles, ",") {
		if r = strings.TrimSpace(r); r != "" && r != "none" {
			c.MFARequiredRoles = append(c.MFARequiredRoles, r)
		}
	}
	if tp := os.Getenv("TRUSTED_PROXIES"); tp != "" {
		for _, p := range strings.Split(tp, ",") {
			c.TrustedProxies = append(c.TrustedProxies, strings.TrimSpace(p))
		}
	}

	switch c.Env {
	case "development", "test", "staging", "production":
	default:
		errs = append(errs, "APP_ENV harus development|test|staging|production")
	}
	if t := get("SMTP_TLS", "starttls"); t != "starttls" && t != "implicit" {
		errs = append(errs, "SMTP_TLS harus starttls atau implicit")
	}
	switch c.WhatsAppMode {
	case "off", "file":
	case "meta":
		errs = append(errs, "WHATSAPP_MODE=meta belum tersedia: adaptor WhatsApp Business Platform belum disambungkan (gunakan off atau file)")
	default:
		errs = append(errs, "WHATSAPP_MODE harus off atau file")
	}
	if c.WhatsAppMode == "file" && c.IsProduction() {
		errs = append(errs, "WHATSAPP_MODE=file hanya untuk pengembangan")
	}
	if (c.SMTPUsername == "") != (c.SMTPPassword == "") {
		errs = append(errs, "SMTP_USERNAME dan SMTP_PASSWORD harus diisi berpasangan")
	}
	if c.DatabaseURL == "" {
		errs = append(errs, "DATABASE_URL wajib diisi")
	}
	if u, err := url.Parse(c.PublicOrigin); err != nil || u.Scheme == "" || u.Host == "" {
		errs = append(errs, "PUBLIC_ORIGIN harus URL absolut, contoh https://karier.contoh.id")
	} else if c.IsProduction() && u.Scheme != "https" {
		errs = append(errs, "PUBLIC_ORIGIN wajib https di produksi")
	}
	if c.RateLimitScale < 1 || c.RateLimitScale > 100 || (c.IsProduction() && c.RateLimitScale != 1) {
		errs = append(errs, "RATE_LIMIT_SCALE harus 1..100 dan tepat 1 di produksi")
	}
	if c.DBMaxConns < 2 || c.DBMaxConns > 200 {
		errs = append(errs, "DB_MAX_CONNS di luar rentang 2..200")
	}
	if c.SessionKey != nil && c.NIKIndexKey != nil && string(c.SessionKey) == string(c.NIKIndexKey) {
		errs = append(errs, "SESSION_KEY dan NIK_INDEX_KEY tidak boleh sama")
	}
	if c.NIKEncKey != nil && c.NIKIndexKey != nil && string(c.NIKEncKey) == string(c.NIKIndexKey) {
		errs = append(errs, "NIK_ENC_KEY dan NIK_INDEX_KEY harus kunci terpisah")
	}
	if len(errs) > 0 {
		return c, errors.New("konfigurasi tidak valid:\n  - " + strings.Join(errs, "\n  - "))
	}
	return c, nil
}

// Redacted mengembalikan ringkasan konfigurasi aman untuk log startup.
func (c Config) Redacted() map[string]any {
	db := "set"
	if u, err := url.Parse(c.DatabaseURL); err == nil {
		db = fmt.Sprintf("%s/%s", u.Host, strings.TrimPrefix(u.Path, "/"))
	}
	return map[string]any{
		"env": c.Env, "http_addr": c.HTTPAddr, "public_origin": c.PublicOrigin, "db": db,
		"db_max_conns": c.DBMaxConns, "redis": c.RedisURL != "", "org": c.OrgSlug,
	}
}
