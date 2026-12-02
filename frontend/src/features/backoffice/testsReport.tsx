import { type Schemas } from "../../lib/api";
import { trackLabel } from "../../lib/format";
import { useQuery } from "../../lib/useQuery";
import { Button, PageState } from "../../ui";

type TestReport = Schemas["TestReport"];
type Pareto = Schemas["ParetoItem"];

const num = (n: number | null) => (n === null ? "-" : n.toLocaleString("id-ID", { maximumFractionDigits: 2 }));
const pct = (n: number | null) => (n === null ? "-" : `${n.toLocaleString("id-ID", { minimumFractionDigits: 2, maximumFractionDigits: 2 })}%`);

/** Laporan hasil tes (BRD Bab 6, 1-7): rekap per jadwal dan track, pareto alasan gagal, serta ekspor rekap dan metrik psikotes. */
export function TestsSection({ from, to, track, onExport }: { from: string; to: string; track: string; onExport?: (kind: "tests" | "psikotes") => void }) {
  const qs = new URLSearchParams({ from, to, ...(track ? { track } : {}) }).toString();
  const q = useQuery<TestReport>(`/reports/tests?${qs}`);
  return (
    <section aria-labelledby="hasil-tes" className="mt-10">
      <h2 id="hasil-tes" className="mb-1 text-[20px]">
        Hasil tes
      </h2>
      <p className="mb-3 text-sm text-ink-2">Hasil ujian yang selesai pada rentang tanggal di atas, per jadwal dan track. Hanya unit dan lowongan dalam akses Anda. Filter track ikut bagian MPP.</p>
      {onExport ? (
        <div className="mb-4 flex flex-wrap gap-2">
          <Button onClick={() => onExport("tests")}>Ekspor rekap hasil tes (CSV)</Button>
          <Button onClick={() => onExport("psikotes")}>Ekspor metrik psikotes (CSV)</Button>
        </div>
      ) : null}
      <PageState loading={q.loading} error={q.error} onRetry={q.reload} empty={q.data?.rows.length === 0} emptyText="Tidak ada hasil tes pada rentang dan filter ini.">
        {q.data ? (
          <>
            <div className="overflow-x-auto">
              <table className="w-full border-collapse text-left text-[15px]">
                <caption className="mb-2 text-left text-sm text-ink-2">
                  Selesai {q.data.range.from} sampai {q.data.range.to} ({q.data.range.timezone}).
                </caption>
                <thead>
                  <tr className="border-b border-line text-sm text-ink-2">
                    {["Jadwal", "Track", "Peserta", "Lulus", "Tidak lulus", "Tanpa keputusan", "% lulus", "Rata-rata skor", "Wajib ditinjau", "Belum ditinjau", "Kurang", "Cukup", "Baik", "Baik sekali"].map((h) => (
                      <th key={h} scope="col" className="py-2 pr-4 font-semibold">
                        {h}
                      </th>
                    ))}
                  </tr>
                </thead>
                <tbody>
                  {[...q.data.rows, q.data.totals].map((r, i, all) => (
                    <tr key={r.scheduleId ? `${r.scheduleId}-${r.track}` : "total"} className={i === all.length - 1 ? "border-t-2 border-line font-semibold" : "border-b border-line"}>
                      <th scope="row" className="py-2 pr-4 font-semibold">
                        {r.scheduleName}
                      </th>
                      <td className="py-2 pr-4">{r.track ? (trackLabel[r.track] ?? r.track) : "-"}</td>
                      <td className="py-2 pr-4 tabular-nums">{r.participants}</td>
                      <td className="py-2 pr-4 tabular-nums">{r.passed}</td>
                      <td className="py-2 pr-4 tabular-nums">{r.failed}</td>
                      <td className="py-2 pr-4 tabular-nums">{r.noVerdict}</td>
                      <td className="py-2 pr-4 tabular-nums">{pct(r.passPercent)}</td>
                      <td className="py-2 pr-4 tabular-nums">{num(r.averageScore)}</td>
                      <td className="py-2 pr-4 tabular-nums">{r.reviewRequired}</td>
                      <td className="py-2 pr-4 tabular-nums">{r.reviewPending}</td>
                      <td className="py-2 pr-4 tabular-nums">{r.ratings.kurang}</td>
                      <td className="py-2 pr-4 tabular-nums">{r.ratings.cukup}</td>
                      <td className="py-2 pr-4 tabular-nums">{r.ratings.baik}</td>
                      <td className="py-2 pr-4 tabular-nums">{r.ratings.baik_sekali}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
            <div className="mt-6 grid gap-6 lg:grid-cols-2">
              <ParetoTable title="Paket tidak lulus (di bawah ambang paket)" items={q.data.failedPackages} empty="Tidak ada hasil tidak lulus." />
              <ParetoTable title="Alasan battery tidak lulus" items={q.data.failedBattery} empty="Tidak ada battery tidak lulus." />
            </div>
            <details className="mt-4 text-sm text-ink-2">
              <summary className="cursor-pointer font-semibold text-ink">Cara menghitung hasil tes</summary>
              <ul className="mt-2 list-disc pl-5">
                {Object.entries(q.data.definitions).map(([k, v]) => (
                  <li key={k}>{v}</li>
                ))}
              </ul>
            </details>
          </>
        ) : null}
      </PageState>
    </section>
  );
}

function ParetoTable({ title, items, empty }: { title: string; items: Pareto[]; empty: string }) {
  return (
    <div>
      <h3 className="mb-2 text-[16px] font-semibold">{title}</h3>
      {items.length === 0 ? (
        <p className="text-sm text-ink-2">{empty}</p>
      ) : (
        <table className="w-full border-collapse text-left text-[15px]">
          <caption className="sr-only">{title}</caption>
          <thead>
            <tr className="border-b border-line text-sm text-ink-2">
              <th scope="col" className="py-2 pr-4 font-semibold">Alasan</th>
              <th scope="col" className="py-2 pr-4 font-semibold">Jumlah</th>
              <th scope="col" className="py-2 pr-4 font-semibold">Porsi</th>
              <th scope="col" className="py-2 font-semibold">Kumulatif</th>
            </tr>
          </thead>
          <tbody>
            {items.map((x) => (
              <tr key={x.key} className="border-b border-line">
                <th scope="row" className="py-2 pr-4 font-semibold">
                  {x.label}
                </th>
                <td className="py-2 pr-4 tabular-nums">{x.count}</td>
                <td className="py-2 pr-4 tabular-nums">{pct(x.percent)}</td>
                <td className="py-2 tabular-nums">{pct(x.cumulative)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </div>
  );
}
