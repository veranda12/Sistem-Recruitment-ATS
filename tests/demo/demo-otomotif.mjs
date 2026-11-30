// Lapisan demo manufaktur otomotif di atas data demo standar (opsional, hanya untuk database demo).
// Mengganti identitas organisasi, menambah lokasi Pabrik Subang, dan membuat tiga lowongan per track lewat alur
// PTK -> persetujuan -> lowongan -> terbit, lalu beberapa kandidat demo melamar. Seed dan demo-data.mjs tidak diubah.
// Jalankan lewat ops\windows\demo-otomotif.ps1 setelah `demo.ps1 start -Reset`. Semua nama dan data fiktif.
import { execFileSync } from "node:child_process";

const API = process.env.API || "http://127.0.0.1:8100/api/v1";
const ORIGIN = process.env.ORIGIN || "http://localhost:4173";
const PW = process.env.SEED_PASSWORD;
const ORG_SLUG = process.env.ORG_SLUG || "arunika";
const ORG_NAME = process.env.DEMO_ORG_NAME || "PT Cakrawala Otomotif Indonesia";
const BRAND = process.env.DEMO_BRAND || "Cakrawala Karier";
const COLOR = process.env.DEMO_COLOR || "#B3261E";
if (!PW) throw new Error("SEED_PASSWORD wajib diisi");

const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

class Client {
  constructor() {
    this.cookie = "";
    this.csrf = "";
  }
  async call(method, path, body, headers = {}) {
    const h = { Origin: ORIGIN, ...headers };
    if (this.cookie) h.Cookie = this.cookie;
    if (this.csrf && method !== "GET") h["X-CSRF-Token"] = this.csrf;
    if (body !== undefined) h["Content-Type"] = "application/json";
    const r = await fetch(API + path, { method, headers: h, body: body === undefined ? undefined : JSON.stringify(body) });
    for (const c of r.headers.getSetCookie?.() || []) if (c.startsWith("ats_session=")) this.cookie = c.split(";")[0];
    const text = await r.text();
    let json = null;
    try {
      json = text ? JSON.parse(text) : null;
    } catch {}
    if (!r.ok && !headers["x-allow-error"]) throw new Error(`${method} ${path} -> ${r.status} ${text.slice(0, 300)}`);
    return { status: r.status, body: json };
  }
  // Batas laju login tanpa Redis rendah; demo-data.mjs baru saja login berkali-kali, jadi 429 ditunggu lalu diulang.
  async login(email) {
    for (let i = 0; i < 8; i++) {
      const r = await this.call("POST", "/auth/login", { email, password: PW }, { "x-allow-error": "1" });
      if (r.status === 200) {
        this.csrf = r.body.csrfToken;
        return this;
      }
      if (r.status !== 429) throw new Error(`login ${email} -> ${r.status}`);
      console.log(`  batas laju login, menunggu 15 detik (${email})`);
      await sleep(15000);
    }
    throw new Error(`login ${email} gagal setelah beberapa kali`);
  }
}
const staff = async (email) => new Client().login(email);

// Tidak ada API pembuatan lokasi (master data diisi saat implementasi), jadi khusus demo ditambahkan lewat psql.
function sql(statement) {
  return execFileSync("psql", ["-h", process.env.PGHOST || "localhost", "-p", process.env.PGPORT || "5432", "-U", process.env.PGUSER, "-d", process.env.PGDATABASE,
    "-v", "ON_ERROR_STOP=1", "-tAc", statement], { encoding: "utf8", env: process.env }).trim();
}

const closes = new Date(Date.now() + 30 * 86400000).toISOString();
const jobs = [
  {
    slug: "operator-produksi-perakitan-subang", title: "Operator Produksi Perakitan", track: "OPERATOR", workflowKey: "track-operator",
    headcount: 40, employmentType: "contract", reasonCategory: "penambahan", line: "Lini Perakitan 2",
    justification: "Penambahan shift ketiga lini perakitan untuk model baru tahun 2027.",
    description: "Merakit komponen kendaraan di lini produksi sesuai standar kerja, memeriksa hasil rakitan, dan menerapkan 5S serta K3.",
    requirements: "Minimal SMA/SMK sederajat, diutamakan jurusan Teknik Mesin, Otomotif, atau Elektro. Bersedia bekerja shift. Usia maksimal 25 tahun.",
  },
  {
    slug: "staff-quality-control-subang", title: "Staff Quality Control", track: "STAFF", workflowKey: "track-staff",
    headcount: 3, employmentType: "full_time", reasonCategory: "penggantian", line: "Quality Assurance",
    justification: "Pengganti dua staf QC yang mutasi dan penguatan inspeksi pemasok.",
    description: "Melakukan inspeksi incoming dan in-process, menyusun laporan ketidaksesuaian, dan mengikuti analisis akar masalah bersama produksi.",
    requirements: "Minimal D3 Teknik Mesin atau Teknik Industri. Memahami alat ukur dan dasar IATF 16949 menjadi nilai tambah.",
    minEducation: "D3",
  },
  {
    slug: "management-trainee-manufaktur", title: "Management Trainee Manufaktur", track: "MT_S1_D4", workflowKey: "track-mt-s1-d4",
    headcount: 5, employmentType: "full_time", reasonCategory: "proyek_baru", line: "Program MT 2027",
    justification: "Program kaderisasi calon supervisor produksi, mutu, dan PPIC angkatan 2027.",
    description: "Program pengembangan 12 bulan dengan rotasi di produksi, quality, PPIC, dan engineering, lalu penempatan sesuai hasil evaluasi.",
    requirements: "Lulusan S1/D4 Teknik atau bidang terkait, IPK minimal 3,00. Tes daring wajib memakai laptop atau PC.",
    minEducation: "S1_D4", minGpa: 3.0,
  },
];
// Kandidat dari demo-data.mjs yang tidak dipakai di tabel peragaan docs/DEMO.md, agar alur peragaan lama tetap utuh.
const applicants = [
  ["dimas.saputra@contoh.test", "operator-produksi-perakitan-subang"],
  ["hendra.wijaya@contoh.test", "operator-produksi-perakitan-subang"],
  ["siti.nurhaliza@contoh.test", "staff-quality-control-subang"],
  ["dewi.kartika@contoh.test", "management-trainee-manufaktur"],
  ["intan.permatasari@contoh.test", "management-trainee-manufaktur"],
];

async function main() {
  const pub = new Client();
  if ((await pub.call("GET", `/jobs/${jobs[0].slug}`, undefined, { "x-allow-error": "1" })).status === 200) {
    console.log("Lapisan otomotif sudah diterapkan sebelumnya; tidak ada yang diubah. Jalankan demo.ps1 start -Reset untuk mengulang.");
    return;
  }

  console.log("Identitas organisasi...");
  const admin = await staff("admin@arunika.example");
  const org = (await admin.call("GET", "/admin/organization")).body.organization;
  await admin.call("PUT", "/admin/organization", {
    name: ORG_NAME, version: org.version,
    profile: {
      tagline: "Produsen kendaraan dan komponen otomotif dengan pabrik perakitan di Subang, Jawa Barat.",
      about: `${ORG_NAME} (organisasi fiktif untuk demonstrasi) membuka kesempatan berkarier sebagai operator produksi, staf, dan management trainee di pabrik Subang.`,
    },
    brand: { displayName: BRAND, primaryColor: COLOR },
  });

  console.log("Lokasi Pabrik Subang...");
  const slug = ORG_SLUG.replace(/'/g, "''");
  sql(`INSERT INTO locations (org_id, code, name, city) SELECT id, 'SBG', 'Pabrik Subang', 'Subang' FROM organizations WHERE slug = '${slug}' ON CONFLICT (org_id, code) DO NOTHING`);

  console.log("PTK, persetujuan, dan lowongan per track...");
  const hm = await staff("hm.ops@arunika.example");
  const hr = await staff("hr.ops@arunika.example");
  for (const j of jobs) {
    const r = (await hm.call("POST", "/requisitions", { unitCode: "OPS", locationCode: "SBG", title: j.title, headcount: j.headcount, employmentType: j.employmentType,
      justification: j.justification, track: j.track, line: j.line, reasonCategory: j.reasonCategory })).body;
    await hm.call("POST", `/requisitions/${r.id}/submit`, { version: r.version });
    await hr.call("POST", `/requisitions/${r.id}/approve`, { version: r.version + 1, note: "Sesuai rencana tenaga kerja 2027" });
    const job = (await hr.call("POST", "/staff/jobs", { unitCode: "OPS", locationCode: "SBG", workflowKey: j.workflowKey, title: j.title, slug: j.slug,
      employmentType: j.employmentType, description: j.description, requirements: j.requirements, closesAt: closes, requisitionId: r.id,
      quota: j.headcount, minEducation: j.minEducation ?? null, minGpa: j.minGpa ?? null })).body;
    await hr.call("POST", `/staff/jobs/${job.id}/publish`, { version: job.version });
    console.log(`  ${j.title}: PTK ${j.headcount} orang, track ${j.track}, terbit`);
  }

  console.log("Lamaran kandidat demo...");
  for (const [email, jobSlug] of applicants) {
    const c = await new Client().login(email);
    await c.call("POST", `/jobs/${jobSlug}/apply`, {});
    console.log(`  ${email} -> ${jobSlug}`);
  }
  console.log(`Selesai. Portal karier kini tampil sebagai ${ORG_NAME} dengan lowongan Pabrik Subang.`);
}

main().catch((e) => {
  console.error(e);
  process.exit(1);
});
