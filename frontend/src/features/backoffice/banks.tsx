import { useState } from "react";
import { ApiError, apiForm, post } from "../../lib/api";
import { RichText } from "../exam/RichText";
import { imageUrl } from "../exam/imageTokens";
import { fmtDateTime } from "../../lib/format";
import { useQuery } from "../../lib/useQuery";
import { Alert, Button, Field, Input, PageHeader, PageState, Select, Textarea, useToast } from "../../ui";

type Bank = { id: string; name: string; category: string; questionCount: number };
type Pkg = { id: string; key: string; name: string; latestVersionNo: number | null; durationMinutes: number | null; passScore: number | null; itemCount: number | null; publishedAt: string | null };
type KConfig = { columns: number; rows: number; secondsPerColumn: number; pairs: number; seconds: number; points: number[]; dimension: string; pair: string; group: string };
type Question = {
  questionId: string;
  versionId: string;
  versionNo: number;
  kind: string;
  stem: string;
  options: { id: string; text: string }[];
  answerKey: string[];
  weight: number;
  config: Partial<KConfig>;
};
type Row = { line: number; kind: string; stem: string; options: string[] | null; key: string[] | null; weight: number; errors: string[] };

/** Kunci pilihan sebagai huruf + teks opsi. Huruf mengikuti urutan opsi di bank; peserta melihat opsi diacak, jadi teks yang menjadi patokan. */
function kunciPilihan(q: Question): { letter: string; text: string }[] {
  return q.answerKey.map((k) => {
    const o = q.options.find((x) => x.id === k);
    return { letter: k.toUpperCase(), text: (o?.text ?? "").replace(/\[gambar:[^\]]*\]/g, "[gambar]") };
  });
}

const kindLabel: Record<string, string> = { single: "Pilihan tunggal", multiple: "Pilihan jamak", essay: "Esai", kraepelin: "Kraepelin", ketelitian: "Ketelitian", sikap: "Sikap" };
const NEW_PACKAGE = "__baru__";

/** Durasi paket minimal: semua kolom ditambah 3 menit instruksi dan latihan (sama dengan aturan server). */
function minMinutes(kind: string, c: Partial<KConfig>): number {
  const test = kind === "kraepelin" ? (c.columns ?? 0) * (c.secondsPerColumn ?? 0) : (c.seconds ?? 0);
  return Math.ceil((test + 180) / 60);
}
const template = [
  "jenis;pertanyaan;opsi;kunci;bobot;rubrik;dimensi;pasangan;kelompok",
  "tunggal;Contoh pertanyaan?;Pilihan A|Pilihan B|Pilihan C;B;1;;;;Logika-mudah",
  "esai;Contoh esai;;;2;Rubrik penilaian",
  "sikap;Saya datang tepat waktu;STS|TS|N|S|SS;1|2|3|4|5;1;;Disiplin;D1",
  "sikap;Saya sering terlambat;STS|TS|N|S|SS;5|4|3|2|1;1;;Disiplin;D1",
].join("\n");

export function BanksPage() {
  const q = useQuery<{ banks: Bank[]; packages: Pkg[] }>("/exam-banks");
  const [bankId, setBankId] = useState<string | null>(null);
  const toast = useToast();
  const [newBank, setNewBank] = useState({ name: "", category: "" });
  const [err, setErr] = useState<ApiError | null>(null);

  return (
    <div className="max-w-6xl">
      <PageHeader title="Bank soal dan paket ujian" subtitle="Perubahan soal selalu membuat versi baru. Ujian yang sedang berjalan tidak terpengaruh." />
      {err ? (
        <div className="mb-4">
          <Alert tone="danger">{Object.values(err.fieldErrors)[0] ?? err.message}</Alert>
        </div>
      ) : null}
      <PageState loading={q.loading} error={q.error} onRetry={q.reload}>
        <div className="grid gap-8 lg:grid-cols-2">
          <section>
            <h2 className="mb-2 text-[20px]">Bank soal</h2>
            <ul className="divide-y divide-line border-y border-line">
              {q.data?.banks.map((b) => (
                <li key={b.id} className="flex items-center justify-between gap-2 py-3">
                  <span>
                    {b.name} <span className="text-sm text-ink-2">· {b.category || "Tanpa kategori"} · {b.questionCount} soal</span>
                  </span>
                  <Button size="sm" variant={bankId === b.id ? "primary" : "secondary"} onClick={() => setBankId(b.id)}>
                    Buka
                  </Button>
                </li>
              ))}
            </ul>
            <form
              className="mt-3 flex flex-wrap items-end gap-2"
              onSubmit={async (e) => {
                e.preventDefault();
                setErr(null);
                try {
                  await post("/exam-banks", newBank);
                  toast("success", "Bank soal dibuat.");
                  setNewBank({ name: "", category: "" });
                  q.reload();
                } catch (x) {
                  setErr(x as ApiError);
                }
              }}
            >
              <Field label="Nama bank baru" required>{({ id }) => <Input id={id} value={newBank.name} onChange={(e) => setNewBank({ ...newBank, name: e.target.value })} />}</Field>
              <Field label="Kategori">{({ id }) => <Input id={id} value={newBank.category} onChange={(e) => setNewBank({ ...newBank, category: e.target.value })} />}</Field>
              <Button type="submit">Buat bank</Button>
            </form>
          </section>
          <section>
            <h2 className="mb-2 text-[20px]">Paket ujian</h2>
            <ul className="divide-y divide-line border-y border-line">
              {q.data?.packages.map((p) => (
                <li key={p.id} className="py-3">
                  {p.name} <span className="text-sm text-ink-2">({p.key})</span>
                  <span className="block text-sm text-ink-2">
                    {p.latestVersionNo ? `Versi ${p.latestVersionNo} · ${p.itemCount} soal · ${p.durationMinutes} menit · ambang ${p.passScore} · terbit ${fmtDateTime(p.publishedAt)}` : "Belum ada versi"}
                  </span>
                </li>
              ))}
            </ul>
          </section>
        </div>
      </PageState>
      {bankId ? <BankDetail key={bankId} bankId={bankId} packages={q.data?.packages ?? []} onChange={q.reload} /> : null}
    </div>
  );
}

function BankDetail({ bankId, packages, onChange }: { bankId: string; packages: Pkg[]; onChange: () => void }) {
  const q = useQuery<{ bank: Bank; questions: Question[] }>(`/exam-banks/${bankId}/questions`);
  const toast = useToast();
  const [content, setContent] = useState("");
  const [preview, setPreview] = useState<{ rows: Row[]; digest: string; valid: boolean; invalidCount: number } | null>(null);
  const [err, setErr] = useState<ApiError | null>(null);
  const [sel, setSel] = useState<Set<string>>(new Set());
  const [pkg, setPkg] = useState({ key: packages[0]?.key ?? NEW_PACKAGE, newKey: "", name: "", duration: "30", pass: "75" });
  const [draw, setDraw] = useState(false);
  const [drawCounts, setDrawCounts] = useState<Record<string, string>>({});
  const groups = [...new Set((q.data?.questions ?? []).filter((x) => sel.has(x.versionId) && x.config.group).map((x) => x.config.group!))].sort();
  const groupSize = (g: string) => (q.data?.questions ?? []).filter((x) => sel.has(x.versionId) && x.config.group === g).length;
  const [kr, setKr] = useState({ stem: "Jumlahkan setiap dua angka yang berdekatan dari atas ke bawah, lalu tulis angka terakhir hasilnya.", columns: "40", rows: "30", seconds: "15" });
  const selectedGenerated = q.data?.questions.find((x) => sel.has(x.versionId) && (x.kind === "kraepelin" || x.kind === "ketelitian"));
  const [kt, setKt] = useState({ stem: "Bandingkan teks kiri dan kanan. Tandai SAMA bila persis sama, BEDA bila ada yang berbeda.", pairs: "100", seconds: "300" });
  const addKetelitian = async () => {
    setErr(null);
    try {
      await post(`/exam-banks/${bankId}/ketelitian`, { stem: kt.stem, pairs: Number(kt.pairs), seconds: Number(kt.seconds) });
      toast("success", "Soal Ketelitian ditambahkan. Terbitkan sebagai paket tersendiri.");
      q.reload();
      onChange();
    } catch (e) {
      setErr(e as ApiError);
    }
  };

  const addKraepelin = async () => {
    setErr(null);
    try {
      await post(`/exam-banks/${bankId}/kraepelin`, { stem: kr.stem, columns: Number(kr.columns), rows: Number(kr.rows), secondsPerColumn: Number(kr.seconds) });
      toast("success", "Soal Kraepelin ditambahkan. Terbitkan sebagai paket tersendiri.");
      q.reload();
      onChange();
    } catch (e) {
      setErr(e as ApiError);
    }
  };

  const doPreview = async () => {
    setErr(null);
    try {
      setPreview(await post(`/exam-banks/${bankId}/import/preview`, { content }));
    } catch (e) {
      setErr(e as ApiError);
      setPreview(null);
    }
  };
  const doImport = async () => {
    if (!preview) return;
    setErr(null);
    try {
      const r = await post<{ imported: number }>(`/exam-banks/${bankId}/import`, { content, digest: preview.digest });
      toast("success", `${r.imported} soal diimpor.`);
      setContent("");
      setPreview(null);
      q.reload();
      onChange();
    } catch (e) {
      setErr(e as ApiError);
    }
  };
  const publish = async () => {
    setErr(null);
    try {
      const key = pkg.key === NEW_PACKAGE ? pkg.newKey.trim() : pkg.key;
      const r = await post<{ versionNo: number }>(`/exam-packages/${encodeURIComponent(key)}/versions`, {
        name: pkg.name, questionVersionIds: [...sel], durationMinutes: Number(pkg.duration), passScore: Number(pkg.pass), shuffleItems: true, shuffleOptions: true,
        drawRules: draw ? Object.entries(drawCounts).filter(([g, n]) => groups.includes(g) && Number(n) > 0).map(([group, n]) => ({ group, count: Number(n) })) : undefined,
      });
      toast("success", `Paket ${key} versi ${r.versionNo} diterbitkan. Jadwal baru memakai versi ini.`);
      setSel(new Set());
      onChange();
    } catch (e) {
      setErr(e as ApiError);
    }
  };

  return (
    <section className="mt-10 border-t border-line pt-6">
      <PageState loading={q.loading} error={q.error} onRetry={q.reload}>
        {q.data ? (
          <>
            <h2 className="text-[22px]">{q.data.bank.name}</h2>
            {err ? (
              <div className="my-3">
                <Alert tone="danger">{Object.values(err.fieldErrors)[0] ?? err.message}</Alert>
              </div>
            ) : null}
            <p className="mt-4 text-[13px] text-ink-2">
              Huruf kunci mengikuti urutan opsi di bank soal. Paket yang diterbitkan mengacak urutan opsi per peserta, sehingga huruf di layar peserta bisa berbeda: cocokkan dengan teks opsinya.
            </p>
            <div className="mt-2 overflow-x-auto">
              <table className="w-full border-collapse text-left text-sm">
                <caption className="sr-only">Soal dalam bank</caption>
                <thead>
                  <tr className="border-b border-line text-ink-2">
                    <th scope="col" className="py-2 pr-3">Pilih</th>
                    <th scope="col" className="py-2 pr-3">Soal</th>
                    <th scope="col" className="py-2 pr-3">Jenis</th>
                    <th scope="col" className="py-2 pr-3">Kunci</th>
                    <th scope="col" className="py-2">Versi</th>
                  </tr>
                </thead>
                <tbody>
                  {q.data.questions.map((x) => (
                    <tr key={x.versionId} className="border-b border-line align-top">
                      <td className="py-2 pr-3">
                        <input
                          type="checkbox"
                          className="h-5 w-5"
                          aria-label={`Pilih soal ${x.stem.slice(0, 40)}`}
                          checked={sel.has(x.versionId)}
                          onChange={(e) => {
                            const n = new Set(sel);
                            if (e.target.checked) n.add(x.versionId);
                            else n.delete(x.versionId);
                            setSel(n);
                          }}
                        />
                      </td>
                      <td className="py-2 pr-3">
                        <RichText text={x.stem} label={`Soal ${x.stem.slice(0, 30)}`} />
                      </td>
                      <td className="py-2 pr-3">{kindLabel[x.kind]}</td>
                      <td className="py-2 pr-3">
                        {x.kind === "kraepelin"
                          ? `${x.config.columns} kolom x ${x.config.rows} baris, ${x.config.secondsPerColumn} detik/kolom`
                          : x.kind === "ketelitian"
                            ? `${x.config.pairs} pasangan, ${x.config.seconds} detik`
                            : x.kind === "sikap"
                              ? `Poin ${(x.config.points ?? []).join("/")} · ${x.config.dimension}${x.config.pair ? ` · pasangan ${x.config.pair}` : ""}`
                            : kunciPilihan(x).length
                              ? kunciPilihan(x).map((k) => (
                                  <span key={k.letter} className="block">
                                    <span className="font-semibold">{k.letter}.</span> {k.text}
                                  </span>
                                ))
                              : "-"}
                        {x.config.group ? <span className="block text-[13px] text-ink-2">Kelompok {x.config.group}</span> : null}
                      </td>
                      <td className="py-2">{x.versionNo}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>

            <div className="mt-6 grid gap-8 lg:grid-cols-2">
              <div>
                <BankImages bankId={bankId} />
                <h3 className="mb-2 mt-8 text-[18px]">Impor soal (CSV, pemisah titik koma)</h3>
                <p className="mb-2 text-sm text-ink-2">Kolom: jenis (tunggal/jamak/esai/sikap); pertanyaan; opsi dipisah |; kunci huruf dipisah koma; bobot; rubrik. Untuk sikap (Likert/SJT): kolom kunci berisi poin per opsi dipisah | (butir terbalik tulis poinnya terbalik), lalu dimensi (wajib) dan kode pasangan (opsional, untuk indeks konsistensi). Urutan opsi sikap tidak diacak. Kolom ke-9 (opsional) = kelompok soal untuk ambil acak per peserta, mis. Logika-mudah.</p>
                <Field label="Isi CSV" required>{({ id }) => <Textarea id={id} className="min-h-40" value={content} placeholder={template} onChange={(e) => { setContent(e.target.value); setPreview(null); }} />}</Field>
                <div className="mt-2 flex gap-2">
                  <Button onClick={doPreview} disabled={!content.trim()}>
                    Pratinjau
                  </Button>
                  {preview?.valid ? (
                    <Button variant="primary" onClick={doImport}>
                      Impor {preview.rows.length} soal
                    </Button>
                  ) : null}
                </div>
                <h3 className="mb-2 mt-8 text-[18px]">Tambah soal Kraepelin</h3>
                <p className="mb-2 text-sm text-ink-2">
                  Deret angka dibangkitkan berbeda untuk tiap peserta. Hasilnya metrik kurva kerja untuk ditinjau, tanpa lulus otomatis. Terbitkan sebagai paket tersendiri.
                </p>
                <div className="flex flex-col gap-3">
                  <Field label="Instruksi untuk peserta" required>{({ id }) => <Textarea id={id} className="min-h-20" value={kr.stem} onChange={(e) => setKr({ ...kr, stem: e.target.value })} />}</Field>
                  <div className="grid grid-cols-3 gap-3">
                    <Field label="Kolom" hint="5-60">{({ id, describedBy }) => <Input id={id} aria-describedby={describedBy} inputMode="numeric" value={kr.columns} onChange={(e) => setKr({ ...kr, columns: e.target.value })} />}</Field>
                    <Field label="Baris" hint="10-60">{({ id, describedBy }) => <Input id={id} aria-describedby={describedBy} inputMode="numeric" value={kr.rows} onChange={(e) => setKr({ ...kr, rows: e.target.value })} />}</Field>
                    <Field label="Detik/kolom" hint="10-60">{({ id, describedBy }) => <Input id={id} aria-describedby={describedBy} inputMode="numeric" value={kr.seconds} onChange={(e) => setKr({ ...kr, seconds: e.target.value })} />}</Field>
                  </div>
                  <Button onClick={addKraepelin}>Tambah soal Kraepelin</Button>
                </div>
                <h3 className="mb-2 mt-8 text-[18px]">Tambah soal Ketelitian</h3>
                <p className="mb-2 text-sm text-ink-2">
                  Pasangan teks (angka, kode, nomor telepon) dibangkitkan berbeda untuk tiap peserta; sekitar separuh berbeda satu karakter. Skor = (benar - salah) / pasangan x 100, dibandingkan ambang paket.
                </p>
                <div className="flex flex-col gap-3">
                  <Field label="Instruksi Ketelitian" required>{({ id }) => <Textarea id={id} className="min-h-20" value={kt.stem} onChange={(e) => setKt({ ...kt, stem: e.target.value })} />}</Field>
                  <div className="grid grid-cols-2 gap-3">
                    <Field label="Jumlah pasangan" hint="20-200">{({ id, describedBy }) => <Input id={id} aria-describedby={describedBy} inputMode="numeric" value={kt.pairs} onChange={(e) => setKt({ ...kt, pairs: e.target.value })} />}</Field>
                    <Field label="Waktu tes (detik)" hint="60-1800">{({ id, describedBy }) => <Input id={id} aria-describedby={describedBy} inputMode="numeric" value={kt.seconds} onChange={(e) => setKt({ ...kt, seconds: e.target.value })} />}</Field>
                  </div>
                  <Button onClick={addKetelitian}>Tambah soal Ketelitian</Button>
                </div>
                {preview ? (
                  <div className="mt-3">
                    <Alert tone={preview.valid ? "success" : "warning"} title={preview.valid ? `${preview.rows.length} baris valid` : `${preview.invalidCount} baris perlu diperbaiki`}>
                      <ul className="mt-1">
                        {preview.rows.map((r) => (
                          <li key={r.line}>
                            Baris {r.line}: {kindLabel[r.kind] ?? "?"} · {r.stem.slice(0, 60) || "(kosong)"}
                            {r.errors.length ? <span className="block text-danger">{r.errors.join(" ")}</span> : null}
                          </li>
                        ))}
                      </ul>
                    </Alert>
                  </div>
                ) : null}
              </div>
              <div>
                <h3 className="mb-2 text-[18px]">Terbitkan versi paket</h3>
                <p className="mb-2 text-sm text-ink-2">{sel.size} soal dipilih. Versi paket tidak dapat diubah setelah terbit.</p>
                <div className="flex flex-col gap-3">
                  <Field label="Kunci paket" required hint="Paket baru dibuat bila kunci belum ada.">
                    {({ id, describedBy }) => (
                      <Select id={id} aria-describedby={describedBy} value={pkg.key} onChange={(e) => setPkg({ ...pkg, key: e.target.value })}>
                        {packages.map((p) => (
                          <option key={p.key} value={p.key}>
                            {p.key}
                          </option>
                        ))}
                        <option value={NEW_PACKAGE}>Paket baru...</option>
                      </Select>
                    )}
                  </Field>
                  {pkg.key === NEW_PACKAGE ? (
                    <div className="grid grid-cols-2 gap-3">
                      <Field label="Kunci paket baru" required hint="Huruf kecil, angka, tanda hubung.">
                        {({ id, describedBy }) => <Input id={id} aria-describedby={describedBy} value={pkg.newKey} onChange={(e) => setPkg({ ...pkg, newKey: e.target.value })} />}
                      </Field>
                      <Field label="Nama paket" required>{({ id }) => <Input id={id} value={pkg.name} onChange={(e) => setPkg({ ...pkg, name: e.target.value })} />}</Field>
                    </div>
                  ) : null}
                  {selectedGenerated ? (
                    <p className="text-sm text-ink-2">
                      Paket {kindLabel[selectedGenerated.kind]}: hanya soal ini yang boleh dipilih. Durasi minimal {minMinutes(selectedGenerated.kind, selectedGenerated.config)} menit.
                      {selectedGenerated.kind === "kraepelin" ? " Ambang lulus tidak dipakai." : " Ambang lulus dibandingkan dengan skor (benar - salah) / pasangan x 100."}
                    </p>
                  ) : null}
                  <div className="grid grid-cols-2 gap-3">
                    <Field label="Durasi (menit)" required>{({ id }) => <Input id={id} inputMode="numeric" value={pkg.duration} onChange={(e) => setPkg({ ...pkg, duration: e.target.value })} />}</Field>
                    <Field label="Ambang lulus" required>{({ id }) => <Input id={id} inputMode="decimal" value={pkg.pass} onChange={(e) => setPkg({ ...pkg, pass: e.target.value })} />}</Field>
                  </div>
                  {groups.length ? (
                    <fieldset className="rounded-md border border-line p-3">
                      <legend className="px-1 text-sm font-semibold">Generator soal</legend>
                      <label className="flex min-h-11 items-center gap-3">
                        <input type="checkbox" className="h-5 w-5" checked={draw} onChange={(e) => setDraw(e.target.checked)} />
                        Ambil acak per peserta dari setiap kelompok
                      </label>
                      {draw ? (
                        <div className="mt-2 grid grid-cols-2 gap-3">
                          {groups.map((g) => (
                            <Field key={g} label={`Ambil dari ${g}`} hint={`${groupSize(g)} soal tersedia`}>
                              {({ id, describedBy }) => (
                                <Input id={id} aria-describedby={describedBy} inputMode="numeric" value={drawCounts[g] ?? ""} onChange={(e) => setDrawCounts({ ...drawCounts, [g]: e.target.value })} />
                              )}
                            </Field>
                          ))}
                          <p className="col-span-2 text-[13px] text-ink-2">Tiap peserta mendapat sampel berbeda dengan jumlah per kelompok yang sama (kesulitan setara). Soal tanpa kelompok tidak diambil.</p>
                        </div>
                      ) : null}
                    </fieldset>
                  ) : null}
                  <Button variant="primary" disabled={sel.size === 0} onClick={publish}>
                    Terbitkan versi baru
                  </Button>
                </div>
              </div>
            </div>
          </>
        ) : null}
      </PageState>
    </section>
  );
}

type BankImage = { id: string; fileName: string; width: number; height: number; sizeBytes: number; token: string; createdAt: string };

/** Gambar soal (CFIT/figural): unggah PNG/JPEG/WebP (maks 2 MB, sisi maks 2000 px), salin token ke teks soal atau opsi CSV. */
function BankImages({ bankId }: { bankId: string }) {
  const q = useQuery<{ items: BankImage[] }>(`/exam-banks/${bankId}/images`);
  const toast = useToast();
  const [err, setErr] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  const upload = async (file: File | undefined) => {
    if (!file) return;
    setErr(null);
    setBusy(true);
    try {
      const fd = new FormData();
      fd.append("file", file);
      const r = await apiForm<BankImage>(`/exam-banks/${bankId}/images`, fd);
      toast("success", `Gambar diunggah. Token: ${r.token}`);
      q.reload();
    } catch (e) {
      setErr(e as ApiError);
    } finally {
      setBusy(false);
    }
  };
  return (
    <div>
      <h3 className="mb-2 text-[18px]">Gambar soal</h3>
      <p className="mb-2 text-sm text-ink-2">
        Untuk soal bergambar (CFIT/figural). Tulis token gambar di kolom pertanyaan atau opsi CSV, mis. <code>[gambar:...]</code>. Gambar disimpan ulang sebagai PNG dan hanya dapat dibuka peserta yang soalnya memuat gambar itu. Gunakan soal orisinal atau berlisensi.
      </p>
      {err ? (
        <div className="mb-2">
          <Alert tone="danger">{err.fieldErrors.file ?? err.message}</Alert>
        </div>
      ) : null}
      <label className="inline-flex min-h-11 cursor-pointer items-center rounded-md border border-line-strong px-4 font-semibold">
        {busy ? "Mengunggah..." : "Unggah gambar"}
        <input type="file" accept="image/png,image/jpeg,image/webp" className="sr-only" disabled={busy} onChange={(e) => { void upload(e.target.files?.[0]); e.target.value = ""; }} />
      </label>
      <PageState loading={q.loading} error={q.error} onRetry={q.reload} empty={q.data?.items.length === 0} emptyText="Belum ada gambar di bank ini.">
        <ul className="mt-3 grid grid-cols-2 gap-3" aria-label="Gambar bank soal">
          {q.data?.items.map((g) => (
            <li key={g.id} className="rounded-md border border-line p-2">
              <img src={imageUrl(g.id)} alt={g.fileName} className="h-24 w-full rounded bg-white object-contain" />
              <p className="mt-1 truncate text-[13px]">{g.fileName} · {g.width}x{g.height}</p>
              <div className="mt-1 flex items-center gap-1">
                <code className="min-w-0 flex-1 truncate text-[12px]">{g.token}</code>
                <Button size="sm" variant="ghost" aria-label={`Salin token ${g.fileName}`} onClick={() => { void navigator.clipboard?.writeText(g.token); toast("success", "Token disalin."); }}>
                  Salin
                </Button>
              </div>
            </li>
          ))}
        </ul>
      </PageState>
    </div>
  );
}
