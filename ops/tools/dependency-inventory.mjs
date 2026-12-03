// Inventaris dependency + lisensi + SBOM CycloneDX 1.5 untuk serah terima buyout (BRD K-29, K-31). Dari root repo:
//   node ops/tools/dependency-inventory.mjs                       -> docs/handover/dependencies.md + docs/handover/sbom.cdx.json
//   node ops/tools/dependency-inventory.mjs --sbom <berkas> [--version <v>]   -> hanya SBOM (dipakai build-release.sh)
// Satu daftar komponen untuk kedua keluaran, jadi Markdown dan SBOM tidak bisa berbeda. Hanya yang ikut ke artefak
// produksi: Go = paket yang terhubung ke binary target linux/amd64 (go list -deps), npm = dependency produksi frontend.
// Lisensi Go dideteksi dari berkas LICENSE di module cache (heuristik kata kunci); lisensi npm dari package-lock.json.
// Hasil "PERIKSA MANUAL" wajib ditinjau. Tanpa dependency tambahan; butuh go, npm, dan node_modules terpasang.
import { execFileSync, execSync } from "node:child_process";
import { randomUUID } from "node:crypto";
import { existsSync, readdirSync, readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";

const root = process.cwd();
const arg = (name) => {
  const i = process.argv.indexOf(name);
  return i > 0 ? process.argv[i + 1] : undefined;
};
const sbomOnly = arg("--sbom");
// go dan git dijalankan tanpa shell agar argumen template tidak ditafsirkan.
const sh = (cmd, args, cwd, opts = {}) =>
  execFileSync(cmd, args, { cwd, encoding: "utf8", maxBuffer: 64 << 20, ...opts }).trim();
const version = arg("--version") || sh("git", ["describe", "--tags", "--always"], root);

const SPDX = new Set(["MIT", "Apache-2.0", "BSD-2-Clause", "BSD-3-Clause", "MPL-2.0", "ISC", "0BSD", "OFL-1.1"]);
function classify(text) {
  const t = text.replace(/\s+/g, " ");
  if (/Apache License,? Version 2\.0/i.test(t)) return "Apache-2.0";
  if (/Mozilla Public License,? v(ersion)? ?2\.0/i.test(t)) return "MPL-2.0";
  if (/GNU (Lesser|Library) General Public License/i.test(t)) return "LGPL (PERIKSA MANUAL)";
  if (/GNU General Public License/i.test(t)) return "GPL (PERIKSA MANUAL)";
  if (/Permission is hereby granted, free of charge/i.test(t)) return "MIT";
  if (/Redistribution and use in source and binary forms/i.test(t)) {
    if (/Neither the name/i.test(t)) return "BSD-3-Clause";
    return "BSD-2-Clause";
  }
  if (/ISC License|Permission to use, copy, modify, and\/or distribute/i.test(t)) return "ISC";
  return "PERIKSA MANUAL";
}

// ---- Go: modul yang terhubung ke binary produksi (linux/amd64, CGO mati seperti build-release.sh).
const backend = join(root, "backend");
const goEnv = { ...process.env, GOOS: "linux", GOARCH: "amd64", CGO_ENABLED: "0" };
const goVersion = sh("go", ["env", "GOVERSION"], backend, { env: goEnv });
// go.sum: hash h1 = SHA-256 isi modul (dirhash), base64. Dipakai sebagai hash komponen, seperti cyclonedx-gomod.
const h1 = new Map();
for (const line of readFileSync(join(backend, "go.sum"), "utf8").split("\n")) {
  const [mod, ver, hash] = line.trim().split(/\s+/);
  if (hash?.startsWith("h1:") && !ver.endsWith("/go.mod")) h1.set(`${mod}@${ver}`, Buffer.from(hash.slice(3), "base64").toString("hex"));
}
const components = [];
components.push({
  eco: "go", name: "std", version: goVersion, license: "BSD-3-Clause",
  purl: `pkg:golang/std@${goVersion}`, note: "Pustaka standar Go yang ikut terhubung ke binary",
});
const seen = new Set();
const deps = sh("go", ["list", "-deps", "-f", "{{if .Module}}{{.Module.Path}}|{{.Module.Version}}|{{.Module.Dir}}{{end}}", "./..."], backend, { env: goEnv })
  .split("\n").map((l) => l.trim()).filter(Boolean);
for (const line of deps) {
  const [path, ver, dir] = line.split("|");
  if (!ver || path === "ats" || seen.has(path)) continue;
  seen.add(path);
  let license = "PERIKSA MANUAL";
  if (dir && existsSync(dir)) {
    const f = readdirSync(dir).find((n) => /^(LICEN[CS]E|COPYING)/i.test(n));
    if (f) license = classify(readFileSync(join(dir, f), "utf8"));
  }
  components.push({ eco: "go", name: path, version: ver, license, purl: `pkg:golang/${path}@${ver}`, sha256: h1.get(`${path}@${ver}`) });
}

// ---- npm: dependency produksi (bundel frontend), termasuk transitif. Lisensi + integrity dari package-lock.json.
const frontend = join(root, "frontend");
const lock = JSON.parse(readFileSync(join(frontend, "package-lock.json"), "utf8")).packages;
const lockEntry = (name, ver) => {
  for (const [k, v] of Object.entries(lock)) if (k.endsWith(`node_modules/${name}`) && v.version === ver) return v;
  return {};
};
// npm di Windows = npm.cmd: dijalankan lewat shell sebagai satu string tetap (tanpa argumen dari luar).
const tree = JSON.parse(execSync("npm ls --omit=dev --all --json", { cwd: frontend, encoding: "utf8", maxBuffer: 64 << 20 }));
const npmSeen = new Set();
(function walk(node) {
  for (const [name, d] of Object.entries(node.dependencies || {})) {
    const key = `${name}@${d.version}`;
    if (npmSeen.has(key)) continue;
    npmSeen.add(key);
    const e = lockEntry(name, d.version);
    const license = typeof e.license === "string" ? e.license : e.license?.type || "PERIKSA MANUAL";
    const sha512 = e.integrity?.startsWith("sha512-") ? Buffer.from(e.integrity.slice(7), "base64").toString("hex") : undefined;
    const purlName = name.startsWith("@") ? `%40${name.slice(1)}` : name;
    components.push({ eco: "npm", name, version: d.version, license, purl: `pkg:npm/${purlName}@${d.version}`, sha512 });
    walk(d);
  }
})(tree);

// ---- Komponen yang dipasang terpisah oleh pelanggan (tidak dibundel, tidak masuk SBOM). Diperiksa saat pemasangan.
const external = [
  ["PostgreSQL 17", "Wajib, basis data", "PostgreSQL License (permisif)", "-"],
  ["Nginx", "Wajib di Linux, reverse proxy TLS", "BSD-2-Clause", "-"],
  ["Valkey 8 (disarankan) atau Redis", "Opsional, cache/limiter/antrean CV", "Valkey: BSD-3-Clause. Redis <= 7.2: BSD-3-Clause; Redis 7.4: RSALv2/SSPLv1; Redis 8.x: RSALv2/SSPLv1/AGPLv3", "PERIKSA MANUAL: skrip dev Windows memakai Redis 8.10.3; untuk produksi pakai Valkey agar tetap permisif"],
  ["ClamAV (clamd)", "Disarankan, pemindai malware unggahan", "GPL-2.0", "Dipanggil sebagai proses terpisah (SCAN_COMMAND), tidak di-link"],
  ["Poppler (pdftotext, pdfinfo, pdftoppm)", "Opsional, pembaca CV", "GPL-2.0 atau GPL-3.0", "Dipanggil sebagai proses terpisah, tidak di-link"],
  ["Tesseract OCR 5", "Opsional, OCR CV hasil pindai", "Apache-2.0", "-"],
  ["LibreOffice (soffice)", "Opsional, konversi CV DOC/DOCX", "MPL-2.0", "Dipanggil sebagai proses terpisah"],
  ["Ollama + model", "Opsional (bawaan mati), interpretasi AI lokal", "Ollama: MIT. Model: lisensi per model", "PERIKSA MANUAL: lisensi model yang dipasang (AI_OLLAMA_MODEL)"],
  ["Server SMTP", "Wajib untuk email", "Layanan milik pelanggan", "Biaya mengikuti penyedia pelanggan"],
  ["WhatsApp Business Platform", "Belum tersambung", "Layanan Meta/BSP", "Berbayar per percakapan bila diaktifkan"],
];

// ---- SBOM CycloneDX 1.5 (JSON).
const licenseOf = (l) =>
  SPDX.has(l) ? [{ license: { id: l } }] : /\s(OR|AND)\s/.test(l) ? [{ expression: l.replace(/^\(|\)$/g, "") }] : l.includes("PERIKSA") ? undefined : [{ license: { name: l } }];
const bom = {
  bomFormat: "CycloneDX",
  specVersion: "1.5",
  serialNumber: `urn:uuid:${randomUUID()}`,
  version: 1,
  metadata: {
    timestamp: new Date().toISOString().replace(/\.\d{3}Z$/, "Z"),
    tools: { components: [{ type: "application", name: "ops/tools/dependency-inventory.mjs" }] },
    component: {
      type: "application", "bom-ref": "ats", name: "ats", version,
      description: "Sistem Rekrutmen Terintegrasi: binary Go linux/amd64 + aset frontend",
    },
    properties: [{ name: "ats:go-target", value: "linux/amd64, CGO_ENABLED=0" }],
  },
  components: components.map((c) => {
    const [group, name] = c.eco === "npm" && c.name.startsWith("@") ? c.name.split("/") : [undefined, c.name];
    const hashes = c.sha512 ? [{ alg: "SHA-512", content: c.sha512 }] : c.sha256 ? [{ alg: "SHA-256", content: c.sha256 }] : undefined;
    const props = [{ name: "ats:ecosystem", value: c.eco }];
    if (c.license.includes("PERIKSA")) props.push({ name: "ats:license-review", value: "manual" });
    if (c.sha256) props.push({ name: "ats:hash-source", value: "go.sum h1 (dirhash)" });
    return {
      type: "library", "bom-ref": c.purl, ...(group ? { group } : {}), name, version: c.version,
      ...(c.note ? { description: c.note } : {}), purl: c.purl,
      ...(licenseOf(c.license) ? { licenses: licenseOf(c.license) } : {}), ...(hashes ? { hashes } : {}), properties: props,
    };
  }),
};
// Gerbang struktur minimal (bukan validator skema resmi): purl unik dan berformat, versi terisi.
const refs = new Set();
for (const c of bom.components) {
  if (!/^pkg:(golang|npm)\/.+@.+$/.test(c.purl) || !c.version || refs.has(c["bom-ref"])) throw new Error(`komponen tidak sah: ${c.purl}`);
  refs.add(c["bom-ref"]);
}
const sbomPath = sbomOnly || join(root, "docs", "handover", "sbom.cdx.json");
writeFileSync(sbomPath, JSON.stringify(bom, null, 2) + "\n");

const goC = components.filter((c) => c.eco === "go");
const npmC = components.filter((c) => c.eco === "npm");
const count = (list) => Object.entries(list.reduce((a, c) => ((a[c.license] = (a[c.license] || 0) + 1), a), {})).map(([k, v]) => `${k}: ${v}`).join(", ");
console.log(`SBOM ${bom.components.length} komponen (Go ${goC.length} termasuk std ${goVersion}, npm ${npmC.length}) -> ${sbomPath}`);
if (sbomOnly) process.exit(0);

const table = (list) => ["| Paket | Versi | Lisensi |", "|---|---|---|", ...[...list].sort((a, b) => a.name.localeCompare(b.name)).map((c) => `| ${c.name} | ${c.version} | ${c.license} |`)].join("\n");
const out = `# Inventaris Dependency dan Lisensi

Dihasilkan oleh \`node ops/tools/dependency-inventory.mjs\` pada ${new Date().toISOString().slice(0, 10)} di atas commit \`${version}\`. Berkas ini dan SBOM \`docs/handover/sbom.cdx.json\` (CycloneDX 1.5) dibangun dari daftar komponen yang sama. Hanya dependency yang ikut ke artefak produksi: Go = paket yang terhubung ke binary target linux/amd64 (termasuk pustaka standar ${goVersion}), npm = dependency produksi frontend. Tool pengembangan (Vite, TypeScript, Playwright, ESLint, Vitest, sqlc, k6) tidak ikut terdistribusi. Setiap artefak rilis (\`ops/linux/build-release.sh\`) memuat SBOM-nya sendiri, \`sbom.cdx.json\`.

Font: Plus Jakarta Sans (paket \`@fontsource/plus-jakarta-sans\`), lisensi SIL Open Font License 1.1, di-self-host. Tidak ada library komersial, SDK berbayar, license server, atau telemetri eksternal di dalam artefak.

## Ringkasan

| Ekosistem | Jumlah | Lisensi |
|---|---|---|
| Go | ${goC.length} | ${count(goC)} |
| npm (produksi) | ${npmC.length} | ${count(npmC)} |

Butir "PERIKSA MANUAL" wajib ditinjau sebelum serah terima. Tidak ada klaim kelayakan hukum; tinjauan akhir oleh Legal pelanggan. Hasil pindai kerentanan dan triasenya ada di \`docs/handover/vapt-readiness.md\`.

## Komponen yang dipasang terpisah (tidak dibundel)

| Komponen | Peran | Lisensi | Catatan |
|---|---|---|---|
${external.map((r) => `| ${r.join(" | ")} |`).join("\n")}

## Go

${table(goC)}

## npm (produksi)

${table(npmC)}
`;
writeFileSync(join(root, "docs", "handover", "dependencies.md"), out);
console.log("Go:", count(goC), "| npm:", count(npmC), "-> docs/handover/dependencies.md");
