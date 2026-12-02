import { useEffect, useState } from "react";
import { Link, useParams } from "react-router";
import { ApiError, post, type Schemas } from "../../lib/api";
import { fmtDateTime } from "../../lib/format";
import { useSession } from "../../lib/session";
import { useQuery } from "../../lib/useQuery";
import { Alert, Button, PageHeader, PageState, cx, useToast } from "../../ui";
import { curveGeometry, type ChartBox } from "./kraepelinChart";

type Result = Schemas["PsikotesResult"];
type Metrics = Schemas["KraepelinMetrics"];
type KetelitianMetrics = Schemas["KetelitianMetrics"];
type SikapMetrics = Schemas["SikapMetrics"];

const box: ChartBox = { width: 640, height: 260, pad: { left: 40, right: 12, top: 12, bottom: 30 } };
const num = (v: number) => v.toLocaleString("id-ID", { maximumFractionDigits: 2 });

/** Hasil tes terbangkit tanpa identitas peserta; tampilan mengikuti jenis tes (Kraepelin, Ketelitian). */
export function PsikotesResultPage() {
  const { id = "" } = useParams();
  const q = useQuery<Result>(`/exam-attempts/${id}/psikotes`);
  return (
    <PageState loading={q.loading} error={q.error} onRetry={q.reload}>
      {q.data?.reviewRequired ? <ReviewScore r={q.data} onSaved={q.reload} /> : null}
      {q.data ? (
        q.data.kind === "kraepelin" ? (
          <ResultView r={q.data} m={q.data.metrics as Metrics} />
        ) : q.data.kind === "ketelitian" ? (
          <KetelitianView r={q.data} m={q.data.metrics as KetelitianMetrics} />
        ) : (
          <SikapView r={q.data} m={q.data.metrics as SikapMetrics} />
        )
      ) : null}
      {q.data ? <AISection attemptId={q.data.attemptId} /> : null}
    </PageState>
  );
}

const categories = [
  { key: "kurang", label: "Kurang", score: 40 },
  { key: "cukup", label: "Cukup", score: 60 },
  { key: "baik", label: "Baik", score: 80 },
  { key: "baik_sekali", label: "Baik Sekali", score: 100 },
] as const;

/** Nilai tinjauan (1-4): dipakai battery sebagai nilai subtes untuk hasil yang wajib ditinjau. Perubahan tercatat di audit. */
function ReviewScore({ r, onSaved }: { r: Result; onSaved: () => void }) {
  const toast = useToast();
  const [cat, setCat] = useState<string>(r.manualCategory ?? "");
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState<ApiError | null>(null);
  const current = categories.find((c) => c.key === r.manualCategory);
  const save = async () => {
    setBusy(true);
    setErr(null);
    try {
      await post(`/exam-attempts/${r.attemptId}/review-score`, { category: cat });
      toast("success", "Nilai tinjauan tersimpan.");
      onSaved();
    } catch (e) {
      setErr(e as ApiError);
    } finally {
      setBusy(false);
    }
  };
  return (
    <section className="mb-6 max-w-4xl rounded-md border border-line p-4" aria-labelledby="judul-tinjauan">
      <h2 id="judul-tinjauan" className="text-[18px]">
        Nilai tinjauan
      </h2>
      <p className="mt-1 text-sm text-ink-2">
        Hasil ini wajib ditinjau manusia. Kategori yang dipilih menjadi nilai subtes dalam battery; setiap perubahan tercatat di audit.
        {current ? ` Saat ini: ${current.label} (${current.score}).` : " Belum dinilai."}
      </p>
      {err ? (
        <div className="mt-2">
          <Alert tone="danger">{err.fieldErrors.category ?? err.message}</Alert>
        </div>
      ) : null}
      <fieldset className="mt-3 flex flex-wrap gap-2">
        <legend className="sr-only">Kategori nilai tinjauan</legend>
        {categories.map((c) => (
          <label key={c.key} className={cx("flex min-h-11 cursor-pointer items-center gap-2 rounded-md border px-3", cat === c.key ? "border-primary bg-primary-soft" : "border-line-strong")}>
            <input type="radio" name="kategori-tinjauan" className="h-5 w-5" checked={cat === c.key} onChange={() => setCat(c.key)} />
            {c.label} ({c.score})
          </label>
        ))}
      </fieldset>
      <Button variant="primary" className="mt-3" busy={busy} disabled={!cat || cat === r.manualCategory} onClick={save}>
        Simpan nilai tinjauan
      </Button>
    </section>
  );
}

function Flags({ flags }:{ flags: { code: string; message: string; columns?: number[] }[] }) {
  if (!flags.length) return null;
  return (
    <div className="mb-4">
      <Alert tone="warning" title="Perlu ditinjau">
        <ul className="list-disc pl-5">
          {flags.map((f) => (
            <li key={f.code}>
              {f.message}
              {f.columns?.length ? ` Kolom: ${f.columns.join(", ")}.` : ""}
            </li>
          ))}
        </ul>
        <p className="mt-1 text-sm">Tanda ini bukan vonis kecurangan. Rilis nilai tidak memindahkan tahap lamaran selama hasil perlu ditinjau.</p>
      </Alert>
    </div>
  );
}

/** Sikap Kerja/SJT: skor paket, profil per dimensi (batang), indeks konsistensi, dan tanda pola jawaban. */
function SikapView({ r, m }: { r: Result; m: SikapMetrics }) {
  return (
    <div className="max-w-4xl">
      <Link to="/staf/ujian" className="text-sm text-primary hover:underline">
        Kembali ke jadwal ujian
      </Link>
      <PageHeader
        title={`Hasil Sikap Kerja ${r.participantCode}`}
        subtitle={`${r.packageName} · ${m.answered} dari ${m.items} pernyataan dijawab · selesai ${r.finalizedAt ? fmtDateTime(r.finalizedAt) : "-"}`}
      />
      <p className="mb-4 text-sm text-ink-2">
        Identitas peserta disembunyikan. Skor dimensi = rata-rata persen poin pernyataan dalam dimensi itu. Tanpa norma: tafsiran profil dilakukan psikolog atau HR.
      </p>
      <Flags flags={m.flags} />
      <dl className="grid grid-cols-2 gap-3 sm:grid-cols-3">
        <Stat label="Skor paket" value={r.score === null ? "-" : num(r.score)} hint={r.passed === null ? "-" : r.passed ? `memenuhi ambang ${num(r.passScore)}` : `di bawah ambang ${num(r.passScore)}`} />
        <Stat label="Konsistensi" value={m.consistency === null ? "-" : num(m.consistency)} hint={m.pairs ? `dari ${m.pairs} pasangan pernyataan` : "tidak ada pasangan pernyataan"} />
        <Stat label="Dimensi" value={String(m.dimensions.length)} hint="lihat profil di bawah" />
      </dl>
      <h2 className="mt-8 text-[20px]">Profil per dimensi</h2>
      <ul className="mt-3 flex flex-col gap-3" aria-label="Skor per dimensi">
        {m.dimensions.map((d) => (
          <li key={d.name}>
            <div className="flex justify-between text-sm">
              <span className="font-semibold">{d.name}</span>
              <span className="tabular-nums">
                {num(d.score)} <span className="text-ink-2">({d.answered}/{d.items} dijawab)</span>
              </span>
            </div>
            <div className="mt-1 h-3 w-full overflow-hidden rounded-full bg-surface" aria-hidden>
              <div className="h-full bg-primary" style={{ width: `${Math.min(100, d.score)}%` }} />
            </div>
          </li>
        ))}
      </ul>
    </div>
  );
}

/** Ketelitian: skor objektif (dibandingkan ambang paket), ketelitian, kecepatan, dan tabel per halaman. */
function KetelitianView({ r, m }: { r: Result; m: KetelitianMetrics }) {
  return (
    <div className="max-w-4xl">
      <Link to="/staf/ujian" className="text-sm text-primary hover:underline">
        Kembali ke jadwal ujian
      </Link>
      <PageHeader
        title={`Hasil Ketelitian ${r.participantCode}`}
        subtitle={`${r.packageName} · ${m.pairs} pasangan, ${m.seconds} detik · selesai ${r.finalizedAt ? fmtDateTime(r.finalizedAt) : "-"}`}
      />
      <p className="mb-4 text-sm text-ink-2">
        Identitas peserta disembunyikan. Skor = (benar - salah) / jumlah pasangan x 100, dibandingkan ambang lulus paket {num(r.passScore)}.
      </p>
      <Flags flags={m.flags} />
      <dl className="grid grid-cols-2 gap-3 sm:grid-cols-4">
        <Stat label="Skor" value={num(m.score)} hint={r.passed === null ? "-" : r.passed ? "memenuhi ambang" : "di bawah ambang"} />
        <Stat label="Ketelitian" value={`${num(m.accuracy)}%`} hint={`${m.totalWrong} salah dari ${m.totalAnswered} jawaban`} />
        <Stat label="Kecepatan" value={num(m.perMinute)} hint="pasangan per menit" />
        <Stat label="Dikerjakan" value={`${m.totalAnswered}/${m.pairs}`} hint={`${m.totalCorrect} benar`} />
      </dl>
      <h2 className="mt-8 text-[20px]">Per halaman</h2>
      <div className="mt-2 overflow-x-auto">
        <table className="w-full border-collapse text-left text-sm">
          <caption className="sr-only">Jawaban per halaman</caption>
          <thead>
            <tr className="border-b border-line text-ink-2">
              <th scope="col" className="py-2 pr-3">Halaman</th>
              <th scope="col" className="py-2 pr-3">Dijawab</th>
              <th scope="col" className="py-2 pr-3">Benar</th>
              <th scope="col" className="py-2 pr-3">Salah</th>
              <th scope="col" className="py-2">Diterima server</th>
            </tr>
          </thead>
          <tbody>
            {m.perPage.map((p) => (
              <tr key={p.page} className="border-b border-line">
                <td className="py-1.5 pr-3">{p.page}</td>
                <td className="py-1.5 pr-3">
                  {p.answered}/{p.pairs}
                </td>
                <td className="py-1.5 pr-3">{p.correct}</td>
                <td className="py-1.5 pr-3">{p.wrong}</td>
                <td className="py-1.5">{p.savedAt ? fmtDateTime(p.savedAt) : "-"}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}

function ResultView({ r, m }: { r: Result; m: Metrics }) {
  return (
    <div className="max-w-4xl">
      <Link to="/staf/ujian" className="text-sm text-primary hover:underline">
        Kembali ke jadwal ujian
      </Link>
      <PageHeader
        title={`Hasil Kraepelin ${r.participantCode}`}
        subtitle={`${r.packageName} · ${m.columns} kolom x ${m.rows} baris, ${m.secondsPerColumn} detik per kolom · selesai ${r.finalizedAt ? fmtDateTime(r.finalizedAt) : "-"}`}
      />
      <p className="mb-4 text-sm text-ink-2">
        Identitas peserta disembunyikan. Angka di bawah adalah ukuran mentah tanpa norma; tafsiran dan keputusan tahap lamaran dilakukan psikolog atau HR. Rilis nilai tidak memindahkan tahap lamaran secara otomatis.
      </p>
      <Flags flags={m.flags} />
      <dl className="grid grid-cols-2 gap-3 sm:grid-cols-4">
        <Stat label="Kecepatan" value={num(m.speed)} hint="rata-rata jawaban per kolom" />
        <Stat label="Ketelitian" value={`${num(m.accuracy)}%`} hint={`${m.totalWrong} salah dari ${m.totalAnswered} jawaban`} />
        <Stat label="Keajegan" value={String(m.stability)} hint={`selisih kolom tertinggi ${m.highest} dan terendah ${m.lowest}`} />
        <Stat label="Ketahanan" value={`${m.endurance > 0 ? "+" : ""}${num(m.endurance)}`} hint="kemiringan garis tren per kolom" />
      </dl>
      <h2 className="mt-8 text-[20px]">Kurva kerja</h2>
      <Curve m={m} />
      <h2 className="mt-8 text-[20px]">Per kolom</h2>
      <div className="mt-2 overflow-x-auto">
        <table className="w-full border-collapse text-left text-sm">
          <caption className="sr-only">Jawaban per kolom</caption>
          <thead>
            <tr className="border-b border-line text-ink-2">
              <th scope="col" className="py-2 pr-3">Kolom</th>
              <th scope="col" className="py-2 pr-3">Dijawab</th>
              <th scope="col" className="py-2 pr-3">Benar</th>
              <th scope="col" className="py-2 pr-3">Salah</th>
              <th scope="col" className="py-2">Diterima server</th>
            </tr>
          </thead>
          <tbody>
            {m.perColumn.map((c) => (
              <tr key={c.column} className="border-b border-line">
                <td className="py-1.5 pr-3">{c.column}</td>
                <td className="py-1.5 pr-3">{c.answered}</td>
                <td className="py-1.5 pr-3">{c.correct}</td>
                <td className="py-1.5 pr-3">{c.wrong}</td>
                <td className="py-1.5">{c.savedAt ? fmtDateTime(c.savedAt) : "-"}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}

function Stat({ label, value, hint }: { label: string; value: string; hint: string }) {
  return (
    <div className="rounded-md border border-line p-3">
      <dt className="text-sm text-ink-2">{label}</dt>
      <dd className="text-[24px] font-semibold tabular-nums">{value}</dd>
      <dd className="text-[13px] text-ink-2">{hint}</dd>
    </div>
  );
}

function Curve({ m }: { m: Metrics }) {
  const g = curveGeometry(
    m.perColumn.map((c) => c.answered),
    m.rows,
    m.trendIntercept,
    m.endurance,
    box,
  );
  const step = Math.max(1, Math.ceil(m.columns / 10));
  return (
    <figure className="mt-2">
      <svg viewBox={`0 0 ${box.width} ${box.height}`} className="h-auto w-full" role="img" aria-labelledby="kurva-judul kurva-ket">
        <title id="kurva-judul">Kurva kerja: jumlah jawaban per kolom</title>
        <desc id="kurva-ket">
          {`Tertinggi ${m.highest}, terendah ${m.lowest}, garis tren ${m.endurance >= 0 ? "naik" : "turun"} ${Math.abs(m.endurance)} per kolom.`}
        </desc>
        {g.yTicks.map((t) => {
          const y = box.pad.top + (box.height - box.pad.top - box.pad.bottom) * (1 - t / g.yMax);
          return (
            <g key={t}>
              <line x1={box.pad.left} x2={box.width - box.pad.right} y1={y} y2={y} stroke="currentColor" className="text-line" />
              <text x={box.pad.left - 6} y={y + 4} textAnchor="end" fontSize="11" fill="currentColor" className="text-ink-2">
                {t}
              </text>
            </g>
          );
        })}
        <line x1={g.trend.x1} y1={g.trend.y1} x2={g.trend.x2} y2={g.trend.y2} stroke="currentColor" strokeDasharray="5 4" className="text-ink-2" />
        <path d={g.path} fill="none" stroke="currentColor" strokeWidth="2" className="text-primary" />
        {g.points.map((p) => (
          <g key={p.column}>
            <circle cx={p.x} cy={p.y} r="3" fill="currentColor" className="text-primary" />
            {(p.column - 1) % step === 0 || p.column === m.columns ? (
              <text x={p.x} y={box.height - 10} textAnchor="middle" fontSize="11" fill="currentColor" className="text-ink-2">
                {p.column}
              </text>
            ) : null}
          </g>
        ))}
      </svg>
      <figcaption className="mt-1 text-[13px] text-ink-2">Garis biru: jawaban per kolom. Garis putus-putus: tren (ketahanan). Sumbu bawah: nomor kolom.</figcaption>
    </figure>
  );
}

type AIList = Schemas["AIInterpretationList"];
type AIItem = Schemas["AIInterpretation"];

/** Interpretasi AI (1-5): narasi model lokal sebagai bahan peninjau. Tampil hanya bagi pemegang izin dan bila fitur dinyalakan. */
function AISection({ attemptId }: { attemptId: string }) {
  const { can } = useSession();
  const allowed = can("ai.interpretation");
  const q = useQuery<AIList>(allowed ? `/exam-attempts/${attemptId}/interpretation` : null);
  const toast = useToast();
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState<ApiError | null>(null);
  const pending = q.data?.items.some((i) => i.status === "pending") ?? false;
  const reload = q.reload;
  useEffect(() => {
    if (!pending) return;
    const t = window.setInterval(reload, 4000);
    return () => window.clearInterval(t);
  }, [pending, reload]);
  if (!allowed || !q.data || !q.data.enabled) return null;
  const request = async () => {
    setBusy(true);
    setErr(null);
    try {
      await post(`/exam-attempts/${attemptId}/interpretation`, {});
      toast("success", "Permintaan diterima. Narasi diproses model lokal.");
      reload();
    } catch (e) {
      setErr(e as ApiError);
    } finally {
      setBusy(false);
    }
  };
  return (
    <section className="mt-10 max-w-4xl rounded-md border border-line p-4" aria-labelledby="judul-ai">
      <h2 id="judul-ai" className="text-[20px]">
        Interpretasi AI
      </h2>
      <p className="mt-1 text-sm text-ink-2">
        Dibuat model lokal ({q.data.model}) dari skor dan metrik di atas tanpa identitas peserta. Ini bahan peninjau, bukan keputusan: tidak mengubah skor, status lulus, atau tahap lamaran.
      </p>
      {err ? (
        <div className="mt-2">
          <Alert tone="danger">{err.message}</Alert>
        </div>
      ) : null}
      <Button variant="primary" className="mt-3" busy={busy} disabled={pending} onClick={request}>
        {q.data.items.length ? "Buat interpretasi baru" : "Buat interpretasi"}
      </Button>
      {pending ? <p className="mt-2 text-sm text-ink-2">Sedang diproses, halaman memperbarui sendiri.</p> : null}
      <ul className="mt-4 flex flex-col gap-4">
        {q.data.items.map((i) => (
          <AIEntry key={i.id} item={i} onSaved={reload} />
        ))}
      </ul>
    </section>
  );
}

function AIEntry({ item, onSaved }: { item: AIItem; onSaved: () => void }) {
  const toast = useToast();
  const [verdict, setVerdict] = useState<"setuju" | "tidak_setuju" | "">("");
  const [note, setNote] = useState("");
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState<ApiError | null>(null);
  const save = async () => {
    setBusy(true);
    setErr(null);
    try {
      await post(`/ai-interpretations/${item.id}/review`, { verdict, note });
      toast("success", "Catatan peninjau tersimpan.");
      setVerdict("");
      setNote("");
      onSaved();
    } catch (e) {
      setErr(e as ApiError);
    } finally {
      setBusy(false);
    }
  };
  return (
    <li className="rounded-md border border-line p-3">
      <p className="text-[13px] text-ink-2">
        {fmtDateTime(item.createdAt)}
        {item.createdByName ? ` · diminta ${item.createdByName}` : ""}
        {item.model ? ` · ${item.model}` : ""}
      </p>
      {item.status === "pending" ? <p className="mt-2 text-sm">Menunggu model lokal.</p> : null}
      {item.status === "failed" ? <Alert tone="warning">Model tidak menghasilkan narasi ({item.error ?? "galat tidak diketahui"}). Coba minta ulang.</Alert> : null}
      {item.narrative ? <p className="mt-2 whitespace-pre-wrap text-[15px]">{item.narrative}</p> : null}
      {item.reviews.length ? (
        <ul className="mt-3 border-t border-line pt-2 text-sm" aria-label="Catatan peninjau">
          {item.reviews.map((r) => (
            <li key={r.id}>
              <strong>{r.verdict === "setuju" ? "Setuju" : "Tidak setuju"}</strong> · {r.reviewerName} · {fmtDateTime(r.createdAt)}
              {r.note ? `: ${r.note}` : ""}
            </li>
          ))}
        </ul>
      ) : null}
      {item.status === "done" ? (
        <div className="mt-3 border-t border-line pt-3">
          {err ? <Alert tone="danger">{err.fieldErrors.verdict ?? err.fieldErrors.note ?? err.message}</Alert> : null}
          <fieldset className="flex flex-wrap gap-2">
            <legend className="sr-only">Penilaian peninjau</legend>
            {(["setuju", "tidak_setuju"] as const).map((v) => (
              <label key={v} className={cx("flex min-h-11 cursor-pointer items-center gap-2 rounded-md border px-3", verdict === v ? "border-primary bg-primary-soft" : "border-line-strong")}>
                <input type="radio" name={`tinjau-${item.id}`} className="h-5 w-5" checked={verdict === v} onChange={() => setVerdict(v)} />
                {v === "setuju" ? "Setuju" : "Tidak setuju"}
              </label>
            ))}
          </fieldset>
          <label className="mt-2 block text-sm">
            Catatan peninjau (opsional)
            <textarea className="mt-1 block w-full rounded-md border border-line-strong p-2" rows={2} maxLength={2000} value={note} onChange={(e) => setNote(e.target.value)} />
          </label>
          <Button className="mt-2" busy={busy} disabled={!verdict} onClick={save}>
            Simpan catatan
          </Button>
        </div>
      ) : null}
    </li>
  );
}
