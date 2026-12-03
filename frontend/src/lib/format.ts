// Tanggal ditampilkan menurut zona organisasi (default Asia/Jakarta); server mengirim waktu absolut.
let orgTimeZone = "Asia/Jakarta";
export function setOrgTimeZone(tz: string) {
  orgTimeZone = tz;
}
export function getOrgTimeZone() {
  return orgTimeZone;
}

const zoneLabel: Record<string, string> = { "Asia/Jakarta": "WIB", "Asia/Makassar": "WITA", "Asia/Jayapura": "WIT" };

export function fmtDate(iso: string | null | undefined): string {
  if (!iso) return "-";
  return new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "long", year: "numeric", timeZone: orgTimeZone }).format(new Date(iso));
}

export function fmtDateTime(iso: string | null | undefined): string {
  if (!iso) return "-";
  const s = new Intl.DateTimeFormat("id-ID", {
    day: "numeric",
    month: "short",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
    timeZone: orgTimeZone,
  }).format(new Date(iso));
  return `${s} ${zoneLabel[orgTimeZone] ?? orgTimeZone}`;
}

export function fmtTime(d: Date): string {
  return new Intl.DateTimeFormat("id-ID", { hour: "2-digit", minute: "2-digit", second: "2-digit", timeZone: orgTimeZone }).format(d);
}

export const employmentLabel: Record<string, string> = {
  full_time: "Karyawan tetap",
  contract: "Kontrak",
  internship: "Magang",
  part_time: "Paruh waktu",
};

/** Label track bawaan. Track adalah master data (GET /tracks, 2-9): halaman memakai useTracks() dari lib/tracks;
 * peta ini hanya cadangan sebelum daftar termuat dan untuk halaman modul ujian (laporan hasil tes). */
export const trackLabel: Record<string, string> = {
  OPERATOR: "Operator",
  STAFF: "Staff",
  MT_S1_D4: "Management Trainee S1/D4",
};

/** Jenjang pendidikan minimum lowongan (Paket 2). D4 setara S1. */
export const minEducationLabel: Record<string, string> = {
  SMA_SMK: "SMA/SMK",
  D3: "D3",
  S1_D4: "S1/D4",
  S2: "S2",
};

/** Syarat pendidikan dalam kalimat pendek, mis. "Minimal S1/D4, IPK 3,00". Kosong bila tanpa syarat. */
export function educationRequirement(minEducation?: string | null, minGpa?: number | null): string {
  if (!minEducation) return "";
  const ipk = minGpa != null ? `, IPK ${minGpa.toFixed(2).replace(".", ",")}` : "";
  return `Minimal ${minEducationLabel[minEducation] ?? minEducation}${ipk}`;
}

export const reasonLabel: Record<string, string> = {
  penambahan: "Penambahan",
  penggantian: "Penggantian",
  proyek_baru: "Proyek baru",
};

export const statusLabel: Record<string, string> = {
  active: "Aktif",
  withdrawn: "Ditarik",
  rejected: "Tidak lolos",
  hired: "Diterima",
  draft: "Draft",
  published: "Terbit",
  closed: "Ditutup",
};
