// Pemindai rahasia tanpa dependency. Jalankan dari root repo:
//   node ops/tools/secret-scan.mjs            berkas ter-track (git ls-files), dipakai check-all
//   node ops/tools/secret-scan.mjs --history  seluruh riwayat git (baris yang pernah ditambahkan di semua ref)
// Hanya pola berkeyakinan tinggi (gagal = exit 1). Nilai yang cocok TIDAK pernah dicetak: keluaran berisi
// lokasi, aturan, panjang, dan 8 hex pertama SHA-256 agar temuan bisa dicocokkan tanpa membocorkannya lagi.
// Baris yang memang contoh fiktif diberi penanda "secret-scan:allow" pada baris yang sama.
import { execFileSync } from "node:child_process";
import { createHash } from "node:crypto";
import { readFileSync } from "node:fs";

const RULES = [
  ["private-key", /-----BEGIN (?:RSA |EC |DSA |OPENSSH |ENCRYPTED |PGP )?PRIVATE KEY(?: BLOCK)?-----/],
  ["aws-access-key", /\b(?:AKIA|ASIA)[0-9A-Z]{16}\b/],
  ["github-token", /\b(?:gh[pousr]_[A-Za-z0-9]{36,}|github_pat_[A-Za-z0-9_]{60,})\b/],
  ["gitlab-token", /\bglpat-[A-Za-z0-9_-]{20,}\b/],
  ["slack-token", /\bxox[abposr]-[A-Za-z0-9-]{10,}\b/],
  ["telegram-bot-token", /\b[0-9]{8,10}:[A-Za-z0-9_-]{35}\b/],
  ["google-api-key", /\bAIza[0-9A-Za-z_-]{35}\b/],
  ["atlassian-token", /\bATATT[A-Za-z0-9_=-]{40,}\b/],
  ["stripe-key", /\b[rs]k_live_[A-Za-z0-9]{20,}\b/],
  ["jwt", /\beyJ[A-Za-z0-9_-]{10,}\.eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}/],
  // Token integrasi ATS (HRIS atsh_, status email atse_): hanya hash yang disimpan, nilai utuh tidak boleh ada di repo.
  ["ats-integration-token", /\bats[he]_[A-Za-z0-9_-]{24,}/],
  // DSN dengan sandi literal. Placeholder (<...>, ***, SANDI, $VAR, ${VAR}, %VAR%) dikecualikan di bawah.
  ["dsn-password", /\b(?:postgres(?:ql)?|redis|rediss|mysql|amqp|smtp):\/\/[^\s:/@"'`]+:([^\s@"'`]+)@([^\s:/"'`]+)(?::\d+)?\/?([A-Za-z0-9_]*)/],
  // Kunci aplikasi berisi nilai (bukan kosong) di berkas konfigurasi.
  ["app-key-assignment", /^\s*(?:export\s+)?(?:SESSION_KEY|NIK_ENC_KEY|NIK_INDEX_KEY|SMTP_PASSWORD|SEED_PASSWORD)\s*=\s*['"]?([A-Za-z0-9+/=_-]{8,})/],
];
const PLACEHOLDER = /^(?:<[^>]*>|\*+|x+|pass|changeme|\$\{?[A-Za-z_][A-Za-z0-9_]*\}?|%[A-Za-z_]+%|\.\.\.|…|[a-z0-9-]*(?:sandi|password|karakter|contoh|example)[a-z0-9-]*)$/i;
// Kredensial ke database lokal sekali pakai (localhost, nama berakhiran _test/_e2e/_load/_dev) = peringatan, bukan gagal:
// rahasia dev yang tidak berlaku di server mana pun. Tetap dicetak agar dapat dibersihkan bertahap.
const LOCAL_DB = (host, db) => /^(?:localhost|127\.0\.0\.1|\[::1\])$/.test(host) && /_(?:test|e2e|load|dev)$/.test(db);
const FORBIDDEN_FILE = /(?:^|\/)(?:\.env(?:\.[^/]*)?|id_(?:rsa|ed25519|ecdsa)|[^/]+\.(?:pem|key|p12|pfx|jks|keystore))$/;
const ALLOWED_FILE = /(?:^|\/)\.env\.example$/;
const SKIP_FILE = /(?:^|\/)(?:package-lock\.json|go\.sum)$|\.(?:png|jpe?g|gif|webp|ico|pdf|woff2?|ttf|otf|zip|gz|exe)$/i;

const tag = (v) => `len=${v.length} sha256=${createHash("sha256").update(v).digest("hex").slice(0, 8)}`;

function scanLine(line) {
  if (line.includes("secret-scan:allow")) return [];
  const out = [];
  for (const [name, re] of RULES) {
    const m = re.exec(line);
    if (!m) continue;
    const value = m[1] ?? m[0];
    if (m[1] !== undefined && PLACEHOLDER.test(value)) continue;
    out.push([name, value, name === "dsn-password" && LOCAL_DB(m[2], m[3])]);
  }
  return out;
}

if (process.argv.includes("--self-test")) {
  // Sampel dirakit saat runtime agar repo tidak memuat literal yang mirip rahasia.
  const r = (n, c = "a") => c.repeat(n);
  const hit = [
    ["private-key", "-----BEGIN " + "OPENSSH PRIVATE KEY-----"],
    ["aws-access-key", "AKIA" + r(16, "Q")],
    ["github-token", "ghp_" + r(36)],
    ["gitlab-token", "glpat-" + r(20)],
    ["slack-token", "xoxb-" + r(12, "1")],
    ["telegram-bot-token", "123456789:" + r(35, "B")],
    ["google-api-key", "AIza" + r(35, "C")],
    ["atlassian-token", "ATATT" + r(40, "D")],
    ["stripe-key", "sk_live_" + r(24)],
    ["jwt", "eyJ" + r(12) + ".eyJ" + r(12) + "." + r(12)],
    ["ats-integration-token", "atsh_" + r(32, "Z")],
    ["dsn-password", "postgres://app:" + r(12, "k") + "@db.internal:5432/ats"],
    ["app-key-assignment", "NIK_ENC_KEY=" + r(44, "Q")],
  ];
  const miss = [
    "postgres://user:pass@host:5432/db",
    "postgres://pos:<sandi>@localhost:5432/ats_test",
    "SMTP_PASSWORD=sandi-aplikasi-16-karakter",
    "SESSION_KEY=",
    "atsh_ + token",
    "ghp_" + r(36) + " secret-scan:allow",
  ];
  let bad = 0;
  for (const [rule, s] of hit) if (!scanLine(s).some(([n]) => n === rule)) (bad++, console.log("TIDAK terdeteksi:", rule));
  for (const s of miss) if (scanLine(s).length) (bad++, console.log("positif palsu pada sampel placeholder no.", miss.indexOf(s) + 1));
  const local = scanLine("postgres://pos:" + r(3, "p") + "@localhost:5432/ats_e2e");
  if (!(local.length === 1 && local[0][2] === true)) (bad++, console.log("DSN lokal sekali pakai seharusnya peringatan"));
  console.log(bad ? `self-test GAGAL (${bad})` : `self-test lulus (${hit.length} aturan terdeteksi, ${miss.length} placeholder diabaikan, DSN lokal = peringatan)`);
  process.exit(bad ? 1 : 0);
}

const findings = [];
const warnings = [];
const report = (where, name, value, warn = false) => (warn ? warnings : findings).push(`${where}  ${name}  ${tag(value)}`);
const git = (args) => execFileSync("git", args, { encoding: "utf8", maxBuffer: 1 << 30 });

if (process.argv.includes("--history")) {
  // -U0: hanya baris yang berubah; yang diperiksa hanya baris tambahan (+).
  let commit = "", file = "";
  for (const line of git(["log", "-p", "--all", "-U0", "--no-color", "--no-ext-diff", "--format=commit %h"]).split("\n")) {
    if (line.startsWith("commit ")) { commit = line.slice(7); continue; }
    if (line.startsWith("+++ ")) {
      file = line.slice(4).replace(/^b\//, "");
      if (FORBIDDEN_FILE.test(file) && !ALLOWED_FILE.test(file)) report(`${commit}:${file}`, "forbidden-file", file);
      continue;
    }
    if (!line.startsWith("+") || SKIP_FILE.test(file)) continue;
    for (const [name, value, warn] of scanLine(line.slice(1))) report(`${commit}:${file}`, name, value, warn);
  }
} else {
  for (const file of git(["ls-files", "-z"]).split("\0").filter(Boolean)) {
    if (FORBIDDEN_FILE.test(file) && !ALLOWED_FILE.test(file)) report(file, "forbidden-file", file);
    if (SKIP_FILE.test(file)) continue;
    let text;
    try { text = readFileSync(file, "utf8"); } catch { continue; }
    text.split("\n").forEach((line, i) => {
      for (const [name, value, warn] of scanLine(line)) report(`${file}:${i + 1}`, name, value, warn);
    });
  }
}

const mode = process.argv.includes("--history") ? "riwayat git" : "berkas ter-track";
if (warnings.length) {
  console.log(`secret-scan (${mode}): ${warnings.length} peringatan (kredensial database lokal sekali pakai)`);
  for (const w of warnings) console.log("  " + w);
}
if (findings.length) {
  console.log(`secret-scan (${mode}): ${findings.length} temuan`);
  for (const f of findings) console.log("  " + f);
  console.log("Cabut/rotasi rahasia yang asli lebih dulu, baru hapus dari repo. Contoh fiktif: tandai baris dengan secret-scan:allow.");
  process.exit(1);
}
console.log(`secret-scan (${mode}): bersih`);
