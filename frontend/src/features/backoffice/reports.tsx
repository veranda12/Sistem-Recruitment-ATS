import { useState } from "react";
import { useSearchParams } from "react-router";
import { ApiError, post, type Schemas } from "../../lib/api";
import { fmtDateTime, getOrgTimeZone } from "../../lib/format";
import { useTracks } from "../../lib/tracks";
import { useSession } from "../../lib/session";
import { useQuery } from "../../lib/useQuery";
import { Alert, Button, Field, Input, PageHeader, PageState, Select, useToast } from "../../ui";
import { TestsSection } from "./testsReport";

type JobRow = { jobId: string; jobTitle: string; applications: number; candidates: number; active: number; withdrawn: number; rejected: number; hired: number; reached: Record<string, number> };
type Report = {
  range: { from: string; to: string; timezone: string };
  definitions: Record<string, string>;
  totals: JobRow;
  jobs: JobRow[];
  durations: { stageKey: string; samples: number; avgHours: number; medianHours: number }[];
};
type Export = { id: string; kind: string; status: string; rowCount: number | null; error: string | null; createdAt: string; expiresAt: string | null };

const stageOrder = ["screening", "ujian", "review", "interview", "persetujuan", "diterima", "ditolak"];
const stageName: Record<string, string> = { screening: "Screening", ujian: "Ujian", review: "Review", interview: "Interview", persetujuan: "Persetujuan", diterima: "Diterima", ditolak: "Ditolak" };
const exportKindLabel: Record<string, string> = { funnel: "Funnel", mpp: "MPP per PTK", tests: "Rekap hasil tes", psikotes: "Metrik psikotes" };
const exportStatus: Record<string, string> = { queued: "Dalam antrean", running: "Diproses", ready: "Siap diunduh", failed: "Gagal", expired: "Kedaluwarsa" };

function today(offsetDays = 0) {
  const d = new Date(Date.now() + offsetDays * 86_400_000);
  return new Intl.DateTimeFormat("en-CA", { timeZone: getOrgTimeZone() }).format(d);
}

export function ReportsPage() {
  const [params, setParams] = useSearchParams();
  const from = params.get("from") ?? today(-89);
  const to = params.get("to") ?? today();
  const q = useQuery<Report>(`/reports/recruitment?from=${from}&to=${to}`);
  const exports = useQuery<{ items: Export[] }>("/reports/exports");
  const { can } = useSession();
  const toast = useToast();
  const [f, setF] = useState({ from, to });
  const [err, setErr] = useState<ApiError | null>(null);

  const track = params.get("track") ?? "";
  const unit = params.get("unit") ?? "";
  const requestExport = async (kind: "funnel" | "applications" | "mpp" | "tests" | "psikotes") => {
    setErr(null);
    try {
      await post("/reports/exports", kind === "mpp" ? { kind, from, to, track: track || undefined, unit: unit || undefined } : kind === "tests" || kind === "psikotes" ? { kind, from, to, track: track || undefined } : { kind, from, to });
      toast("success", "Ekspor masuk antrean. Muat ulang daftar ekspor beberapa saat lagi.");
      exports.reload();
    } catch (e) {
      setErr(e as ApiError);
    }
  };
  const download = async (id: string) => {
    try {
      const r = await post<{ url: string }>(`/reports/exports/${id}/link`);
      window.location.assign(r.url);
    } catch (e) {
      setErr(e as ApiError);
    }
  };

  const stages = q.data ? stageOrder.filter((s) => q.data!.jobs.some((j) => j.reached[s])) : [];

  return (
    <div className="max-w-6xl">
      <PageHeader title="Laporan rekrutmen" subtitle="Hanya lowongan dan unit dalam akses Anda." />
      <form
        className="mb-6 flex flex-wrap items-end gap-3 rounded-md border border-line bg-surface p-3"
        onSubmit={(e) => {
          e.preventDefault();
          setParams({ from: f.from, to: f.to, ...(track ? { track } : {}), ...(unit ? { unit } : {}) });
        }}
      >
        <Field label="Dari tanggal" required>
          {({ id }) => <Input id={id} type="date" value={f.from} onChange={(e) => setF({ ...f, from: e.target.value })} />}
        </Field>
        <Field label="Sampai tanggal" required>
          {({ id }) => <Input id={id} type="date" value={f.to} onChange={(e) => setF({ ...f, to: e.target.value })} />}
        </Field>
        <Button type="submit" variant="primary">
          Terapkan
        </Button>
      </form>
      {err ? (
        <div className="mb-4">
          <Alert tone={err.status === 503 ? "warning" : "danger"}>{err.message}</Alert>
        </div>
      ) : null}
      <PageState loading={q.loading} error={q.error} onRetry={q.reload} empty={q.data?.jobs.length === 0} emptyText="Tidak ada lamaran pada rentang ini.">
        {q.data ? (
          <>
            <dl className="mb-6 grid grid-cols-2 gap-4 sm:grid-cols-5">
              {(
                [
                  ["Lamaran", q.data.totals.applications],
                  ["Kandidat unik", q.data.totals.candidates],
                  ["Aktif", q.data.totals.active],
                  ["Ditarik", q.data.totals.withdrawn],
                  ["Diterima", q.data.totals.hired],
                ] as [string, number][]
              ).map(([k, v]) => (
                <div key={k} className="border-l-4 border-primary bg-surface px-3 py-2">
                  <dt className="text-sm text-ink-2">{k}</dt>
                  <dd className="text-[22px] font-bold">{v}</dd>
                </div>
              ))}
            </dl>
            <div className="overflow-x-auto">
              <table className="w-full border-collapse text-left text-[15px]">
                <caption className="mb-2 text-left text-sm text-ink-2">
                  Funnel per lowongan: jumlah lamaran yang pernah mencapai tiap tahap. Kohort {q.data.range.from} sampai {q.data.range.to} ({q.data.range.timezone}).
                </caption>
                <thead>
                  <tr className="border-b border-line text-sm text-ink-2">
                    <th scope="col" className="py-2 pr-4 font-semibold">Lowongan</th>
                    <th scope="col" className="py-2 pr-4 font-semibold">Lamaran</th>
                    {stages.map((s) => (
                      <th key={s} scope="col" className="py-2 pr-4 font-semibold">
                        {stageName[s] ?? s}
                      </th>
                    ))}
                    <th scope="col" className="py-2 pr-4 font-semibold">Ditarik</th>
                  </tr>
                </thead>
                <tbody>
                  {q.data.jobs.map((j) => (
                    <tr key={j.jobId} className="border-b border-line">
                      <th scope="row" className="py-2 pr-4 font-semibold">
                        {j.jobTitle}
                      </th>
                      <td className="py-2 pr-4">{j.applications}</td>
                      {stages.map((s) => (
                        <td key={s} className="py-2 pr-4">
                          {j.reached[s] ?? 0}
                          {j.applications ? <span className="text-[13px] text-ink-2"> ({Math.round(((j.reached[s] ?? 0) / j.applications) * 100)}%)</span> : null}
                        </td>
                      ))}
                      <td className="py-2 pr-4">{j.withdrawn}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
            {q.data.durations.length ? (
              <section className="mt-6">
                <h2 className="mb-2 text-[18px]">Waktu per tahap (perpindahan yang sudah selesai)</h2>
                <ul className="text-[15px]">
                  {q.data.durations.map((d) => (
                    <li key={d.stageKey}>
                      {stageName[d.stageKey] ?? d.stageKey}: median {d.medianHours.toFixed(1)} jam, rata-rata {d.avgHours.toFixed(1)} jam ({d.samples} lamaran)
                    </li>
                  ))}
                </ul>
              </section>
            ) : null}
            <details className="mt-6 text-sm text-ink-2">
              <summary className="cursor-pointer font-semibold text-ink">Cara menghitung</summary>
              <ul className="mt-2 list-disc pl-5">
                {Object.entries(q.data.definitions).map(([k, v]) => (
                  <li key={k}>{v}</li>
                ))}
              </ul>
            </details>
          </>
        ) : null}
      </PageState>

      <MPPSection
        from={from}
        to={to}
        track={track}
        unit={unit}
        onFilter={(k, v) => {
          const next = new URLSearchParams(params);
          if (v) next.set(k, v);
          else next.delete(k);
          setParams(next);
        }}
        onExport={can("reports.export") ? () => requestExport("mpp") : undefined}
      />

      <TestsSection from={from} to={to} track={track} onExport={can("reports.export") ? (kind) => requestExport(kind) : undefined} />

      {can("reports.export") || can("pii.export") ? (
        <section className="mt-10">
          <h2 className="mb-3 text-[20px]">Ekspor</h2>
          <div className="mb-4 flex flex-wrap gap-2">
            {can("reports.export") ? <Button onClick={() => requestExport("funnel")}>Ekspor funnel (CSV)</Button> : null}
            {can("pii.export") ? <Button onClick={() => requestExport("applications")}>Ekspor data pelamar (CSV)</Button> : null}
            <Button variant="ghost" onClick={exports.reload}>
              Muat ulang daftar
            </Button>
          </div>
          <PageState loading={exports.loading} error={exports.error} empty={exports.data?.items.length === 0} emptyText="Belum ada ekspor.">
            <ul className="divide-y divide-line border-y border-line">
              {exports.data?.items.map((x) => (
                <li key={x.id} className="flex flex-wrap items-center justify-between gap-2 py-3">
                  <span>
                    {exportKindLabel[x.kind] ?? "Data pelamar"} · {fmtDateTime(x.createdAt)} · {exportStatus[x.status] ?? x.status}
                    {x.rowCount !== null ? ` · ${x.rowCount} baris` : ""}
                    {x.error ? ` · ${x.error}` : ""}
                  </span>
                  {x.status === "ready" ? (
                    <Button size="sm" onClick={() => download(x.id)}>
                      Unduh
                    </Button>
                  ) : null}
                </li>
              ))}
            </ul>
          </PageState>
          <p className="mt-2 text-[13px] text-ink-2">Tautan unduh berlaku 60 detik. Berkas ekspor dihapus otomatis setelah 24 jam.</p>
        </section>
      ) : null}
    </div>
  );
}

type MPP = Schemas["MPPReport"];
const pct = (n: number) => `${n.toLocaleString("id-ID", { minimumFractionDigits: 2, maximumFractionDigits: 2 })}%`;

/** Laporan MPP Fulfillment per PTK (BRD Bab 6 no. 1): PTK disetujui dalam rentang, angka per PTK dan ringkasan per track. */
function MPPSection({ from, to, track, unit, onFilter, onExport }: {
  from: string;
  to: string;
  track: string;
  unit: string;
  onFilter: (k: "track" | "unit", v: string) => void;
  onExport?: () => void;
}) {
  const tracks = useTracks();
  const qs = new URLSearchParams({ from, to, ...(track ? { track } : {}), ...(unit ? { unit } : {}) }).toString();
  const q = useQuery<MPP>(`/reports/mpp?${qs}`);
  const org = useQuery<Schemas["PublicOrg"]>("/org");
  return (
    <section aria-labelledby="mpp" className="mt-10">
      <h2 id="mpp" className="mb-1 text-[20px]">
        MPP Fulfillment per PTK
      </h2>
      <p className="mb-3 text-sm text-ink-2">PTK yang disetujui pada rentang tanggal di atas. Hanya unit dan lowongan dalam akses Anda.</p>
      <div className="mb-4 flex flex-wrap items-end gap-3">
        <label className="flex flex-col gap-1 text-sm font-semibold">
          Track
          <Select value={track} onChange={(e) => onFilter("track", e.target.value)}>
            <option value="">Semua track</option>
            {tracks.all.map((t) => (
              <option key={t.code} value={t.code}>
                {t.name}
              </option>
            ))}
          </Select>
        </label>
        <label className="flex flex-col gap-1 text-sm font-semibold">
          Unit
          <Select value={unit} onChange={(e) => onFilter("unit", e.target.value)}>
            <option value="">Semua unit</option>
            {org.data?.units.map((u) => (
              <option key={u.code} value={u.code}>
                {u.name}
              </option>
            ))}
          </Select>
        </label>
        {onExport ? <Button onClick={onExport}>Ekspor MPP (CSV)</Button> : null}
      </div>
      <PageState loading={q.loading} error={q.error} onRetry={q.reload} empty={q.data?.rows.length === 0} emptyText="Tidak ada PTK disetujui pada rentang dan filter ini.">
        {q.data ? (
          <>
            {q.data.tracks.length ? (
              <dl className="mb-4 grid gap-3 sm:grid-cols-3">
                {q.data.tracks.map((t) => (
                  <div key={t.track} className="border-l-4 border-primary bg-surface px-3 py-2">
                    <dt className="text-sm text-ink-2">Track {tracks.label(t.track)}</dt>
                    <dd className="text-[15px]">
                      <span className="text-[22px] font-bold">{pct(t.filledPercent)}</span> terpenuhi · {t.hired} dari {t.headcount} · gap {t.gap} · {t.requisitions} PTK
                    </dd>
                  </div>
                ))}
              </dl>
            ) : null}
            <div className="overflow-x-auto">
              <table className="w-full border-collapse text-left text-[15px]">
                <caption className="mb-2 text-left text-sm text-ink-2">
                  Per PTK. Disetujui {q.data.range.from} sampai {q.data.range.to} ({q.data.range.timezone}).
                </caption>
                <thead>
                  <tr className="border-b border-line text-sm text-ink-2">
                    {["PTK", "Track", "Unit", "Disetujui", "Headcount", "Kuota", "Lamaran", "Kandidat unik", "Aktif", "Diterima", "Gap", "Terpenuhi", "Time-to-fill"].map((h) => (
                      <th key={h} scope="col" className="py-2 pr-4 font-semibold">
                        {h}
                      </th>
                    ))}
                  </tr>
                </thead>
                <tbody>
                  {q.data.rows.map((r) => (
                    <tr key={r.requisitionId} className="border-b border-line">
                      <th scope="row" className="py-2 pr-4 font-semibold">
                        {r.title}
                      </th>
                      <td className="py-2 pr-4">{tracks.label(r.track)}</td>
                      <td className="py-2 pr-4">{r.unitName}</td>
                      <td className="py-2 pr-4">{r.approvedDate}</td>
                      <td className="py-2 pr-4">{r.headcount}</td>
                      <td className="py-2 pr-4">{r.totalQuota}</td>
                      <td className="py-2 pr-4">{r.applications}</td>
                      <td className="py-2 pr-4">{r.candidates}</td>
                      <td className="py-2 pr-4">{r.active}</td>
                      <td className="py-2 pr-4">{r.hired}</td>
                      <td className="py-2 pr-4">{r.gap}</td>
                      <td className="py-2 pr-4">{pct(r.filledPercent)}</td>
                      <td className="py-2 pr-4">{r.timeToFillDays === null ? "Belum penuh" : `${r.timeToFillDays} hari`}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
            <details className="mt-4 text-sm text-ink-2">
              <summary className="cursor-pointer font-semibold text-ink">Cara menghitung MPP</summary>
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
