import type { Schemas } from "./api";

type Kind = Schemas["DataSubjectRequest"]["kind"];

/** Label permintaan hak subjek data dan consent log (BRD 7.5), dipakai portal kandidat dan back office. */
export const requestKindLabel: Record<Kind, string> = {
  access: "Akses dan salinan data",
  correction: "Koreksi atau pembaruan data",
  erasure: "Penghapusan data",
  restriction: "Penghentian atau pembatasan pemrosesan",
};

export const requestKindHint: Record<Kind, string> = {
  access: "Salinan seluruh data Anda di portal ini (berkas JSON) dapat diunduh di halaman ini setelah permintaan dipenuhi, selama 7 hari.",
  correction:
    "Sebutkan data yang salah dan data yang benar. Sebagian besar data profil dapat Anda ubah sendiri di halaman Profil; koreksi NIK diproses petugas dengan pemeriksaan dokumen.",
  erasure:
    "Data pribadi Anda dianonimkan permanen. Permintaan ditolak bila Anda masih memiliki lamaran aktif atau data Anda wajib disimpan karena alasan hukum (legal hold). Riwayat proses seleksi tetap ada tanpa identitas.",
  restriction: "Sebutkan pemrosesan yang ingin dihentikan atau dibatasi beserta alasannya.",
};

export const requestStatusLabel: Record<Schemas["DataSubjectRequest"]["status"], string> = {
  submitted: "Diterima, menunggu diproses",
  in_progress: "Sedang diproses",
  completed: "Selesai",
  rejected: "Ditolak",
  cancelled: "Dibatalkan",
};

export const requestOutcomeLabel: Record<string, string> = {
  fulfilled: "Dipenuhi",
  partially_fulfilled: "Dipenuhi sebagian",
  refused: "Tidak dapat dipenuhi",
};

/** Status untuk komponen Badge (warna), selalu disertai teks. */
export const requestBadge: Record<Schemas["DataSubjectRequest"]["status"], string> = {
  submitted: "draft",
  in_progress: "active",
  completed: "published",
  rejected: "rejected",
  cancelled: "withdrawn",
};

export const consentPurposeLabel: Record<Schemas["ConsentRecord"]["purpose"], string> = {
  privacy_notice: "Pemberitahuan privasi",
  whatsapp: "Pemberitahuan WhatsApp",
  talent_pool: "Talent pool",
};

export const consentSourceLabel: Record<Schemas["ConsentRecord"]["source"], string> = {
  candidate: "oleh kandidat",
  erasure: "otomatis saat data dianonimkan",
  backfill: "tercatat dari data sebelumnya",
};

/** Status terkini per tujuan = entri terbaru (log diurutkan terbaru dulu). */
export function latestConsents(log: Schemas["ConsentRecord"][]) {
  const out = new Map<Schemas["ConsentRecord"]["purpose"], Schemas["ConsentRecord"]>();
  for (const c of log) if (!out.has(c.purpose)) out.set(c.purpose, c);
  return out;
}
