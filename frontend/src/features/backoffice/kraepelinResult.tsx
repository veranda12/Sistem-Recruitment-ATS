import { Link, useParams } from "react-router";
import type { Schemas } from "../../lib/api";
import { fmtDateTime } from "../../lib/format";
import { useQuery } from "../../lib/useQuery";
import { Alert, PageHeader, PageState } from "../../ui";
import { curveGeometry, type ChartBox } from "./kraepelinChart";

type Result = Schemas["KraepelinResult"];
type Metrics = Schemas["KraepelinMetrics"];

const box: ChartBox = { width: 640, height: 260, pad: { left: 40, right: 12, top: 12, bottom: 30 } };
const num = (v: number) => v.toLocaleString("id-ID", { maximumFractionDigits: 2 });

/** Hasil Kraepelin tanpa identitas peserta: kurva kerja, empat metrik, tabel per kolom, dan tanda untuk ditinjau. */
export function KraepelinResultPage() {
  const { id = "" } = useParams();
  const q = useQuery<Result>(`/exam-attempts/${id}/kraepelin`);
  return (
    <PageState loading={q.loading} error={q.error} onRetry={q.reload}>
      {q.data ? <ResultView r={q.data} /> : null}
    </PageState>
  );
}

function ResultView({ r }: { r: Result }) {
  const m = r.metrics;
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
      {m.flags.length ? (
        <div className="mb-4">
          <Alert tone="warning" title="Perlu ditinjau">
            <ul className="list-disc pl-5">
              {m.flags.map((f) => (
                <li key={f.code}>
                  {f.message}
                  {f.columns?.length ? ` Kolom: ${f.columns.join(", ")}.` : ""}
                </li>
              ))}
            </ul>
            <p className="mt-1 text-sm">Tanda ini bukan vonis kecurangan.</p>
          </Alert>
        </div>
      ) : null}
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
