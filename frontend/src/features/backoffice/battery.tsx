import { useState } from "react";
import { ApiError, post, type Schemas } from "../../lib/api";
import { fmtDateTime } from "../../lib/format";
import { useQuery } from "../../lib/useQuery";
import { Alert, Button, Field, Input, PageHeader, PageState, Select, useToast } from "../../ui";

type Battery = Schemas["Battery"];
type Pkg = { key: string; name: string; latestVersionNo: number | null };
type Row = { packageKey: string; weight: string; cutoff: string };
type Result = {
  id: string;
  candidateName: string;
  jobTitle: string;
  versionNo: number;
  score: number;
  passed: boolean;
  components: { packageKey: string; score: number; cutoff: number; passed: boolean; source: string }[];
  computedAt: string;
};

const NEW = "__baru__";
const trackLabel: Record<string, string> = { OPERATOR: "Operator", STAFF: "Staff", MT_S1_D4: "MT S1/D4" };
const num = (v: number) => v.toLocaleString("id-ID", { maximumFractionDigits: 2 });

/** Assessment battery: kombinasi subtes per track dengan bobot, cut-off, dan ambang; hasil per lamaran. */
export function BatteryPage() {
  const q = useQuery<{ items: Battery[] }>("/batteries");
  const pk = useQuery<{ packages: Pkg[] }>("/exam-banks");
  const toast = useToast();
  const [err, setErr] = useState<ApiError | null>(null);
  const [f, setF] = useState({ key: NEW, newKey: "", name: "", track: "OPERATOR", pass: "60" });
  const [rows, setRows] = useState<Row[]>([{ packageKey: "", weight: "1", cutoff: "0" }]);
  const [view, setView] = useState<string>("");
  const packages = (pk.data?.packages ?? []).filter((p) => p.latestVersionNo);
  const items = q.data?.items ?? [];

  const loadVersion = (key: string) => {
    const b = items.find((x) => x.key === key);
    setF({ ...f, key, pass: String(b?.passScore ?? 60) });
    if (b?.components?.length) setRows(b.components.map((c) => ({ packageKey: c.packageKey, weight: String(c.weight), cutoff: String(c.cutoff) })));
  };
  const publish = async () => {
    setErr(null);
    const key = f.key === NEW ? f.newKey.trim() : f.key;
    try {
      const r = await post<{ versionNo: number }>(`/batteries/${encodeURIComponent(key)}/versions`, {
        name: f.name,
        track: f.key === NEW ? f.track : undefined,
        passScore: Number(f.pass),
        components: rows.map((r) => ({ packageKey: r.packageKey, weight: Number(r.weight), cutoff: Number(r.cutoff) })),
      });
      toast("success", `Battery ${key} versi ${r.versionNo} diterbitkan.`);
      q.reload();
    } catch (e) {
      setErr(e as ApiError);
    }
  };
  const setRow = (i: number, patch: Partial<Row>) => setRows(rows.map((r, j) => (j === i ? { ...r, ...patch } : r)));
  const totalWeight = rows.reduce((s, r) => s + (Number(r.weight) || 0), 0);

  return (
    <div className="max-w-6xl">
      <PageHeader
        title="Assessment battery"
        subtitle="Gabungan subtes (paket ujian) per track dengan bobot dan cut-off. Pasang kunci battery pada tahap Ujian di workflow; hasil battery memindahkan tahap sekali setelah semua subtes dirilis dan dinilai."
      />
      <PageState loading={q.loading || pk.loading} error={q.error ?? pk.error} onRetry={q.reload}>
        <div className="grid gap-8 lg:grid-cols-2">
          <section>
            <h2 className="mb-2 text-[20px]">Battery</h2>
            {items.length === 0 ? <p className="text-ink-2">Belum ada battery.</p> : null}
            <ul className="divide-y divide-line border-y border-line" aria-label="Daftar battery">
              {items.map((b) => (
                <li key={b.id} className="py-3">
                  <div className="flex items-start justify-between gap-2">
                    <span>
                      <span className="font-semibold">{b.name}</span> <span className="text-sm text-ink-2">({b.key})</span>
                      <span className="block text-sm text-ink-2">
                        {b.track ? `Track ${trackLabel[b.track] ?? b.track} · ` : ""}
                        {b.versionNo ? `Versi ${b.versionNo} · ambang ${num(b.passScore ?? 0)} · terbit ${fmtDateTime(b.publishedAt!)}` : "Belum ada versi"}
                      </span>
                    </span>
                    <Button size="sm" variant={view === b.key ? "primary" : "secondary"} onClick={() => setView(b.key)}>
                      Hasil
                    </Button>
                  </div>
                  {b.components?.length ? (
                    <ul className="mt-1 text-sm">
                      {b.components.map((c) => (
                        <li key={c.packageKey}>
                          {c.packageKey}: bobot {num(c.weight)}, cut-off {num(c.cutoff)}
                        </li>
                      ))}
                    </ul>
                  ) : null}
                </li>
              ))}
            </ul>
          </section>
          <section>
            <h2 className="mb-2 text-[20px]">Terbitkan versi battery</h2>
            {err ? (
              <div className="mb-3">
                <Alert tone="danger">{Object.values(err.fieldErrors)[0] ?? err.message}</Alert>
              </div>
            ) : null}
            <div className="flex flex-col gap-3">
              <Field label="Battery" required>
                {({ id }) => (
                  <Select id={id} value={f.key} onChange={(e) => (e.target.value === NEW ? setF({ ...f, key: NEW }) : loadVersion(e.target.value))}>
                    <option value={NEW}>Battery baru...</option>
                    {items.map((b) => (
                      <option key={b.key} value={b.key}>
                        {b.key}
                      </option>
                    ))}
                  </Select>
                )}
              </Field>
              {f.key === NEW ? (
                <div className="grid gap-3 sm:grid-cols-3">
                  <Field label="Kunci battery" required hint="Huruf kecil, angka, tanda hubung.">
                    {({ id, describedBy }) => <Input id={id} aria-describedby={describedBy} value={f.newKey} onChange={(e) => setF({ ...f, newKey: e.target.value })} />}
                  </Field>
                  <Field label="Nama battery" required>{({ id }) => <Input id={id} value={f.name} onChange={(e) => setF({ ...f, name: e.target.value })} />}</Field>
                  <Field label="Track">
                    {({ id }) => (
                      <Select id={id} value={f.track} onChange={(e) => setF({ ...f, track: e.target.value })}>
                        {Object.entries(trackLabel).map(([k, v]) => (
                          <option key={k} value={k}>
                            {v}
                          </option>
                        ))}
                        <option value="">Semua track</option>
                      </Select>
                    )}
                  </Field>
                </div>
              ) : null}
              <fieldset className="flex flex-col gap-2">
                <legend className="mb-1 text-sm font-semibold">Subtes</legend>
                {rows.map((r, i) => (
                  <div key={i} className="grid grid-cols-[1fr_80px_80px_auto] items-end gap-2">
                    <Field label={`Paket subtes ${i + 1}`}>
                      {({ id }) => (
                        <Select id={id} value={r.packageKey} onChange={(e) => setRow(i, { packageKey: e.target.value })}>
                          <option value="">Pilih paket</option>
                          {packages.map((p) => (
                            <option key={p.key} value={p.key}>
                              {p.name} ({p.key})
                            </option>
                          ))}
                        </Select>
                      )}
                    </Field>
                    <Field label={`Bobot ${i + 1}`}>{({ id }) => <Input id={id} inputMode="decimal" value={r.weight} onChange={(e) => setRow(i, { weight: e.target.value })} />}</Field>
                    <Field label={`Cut-off ${i + 1}`}>{({ id }) => <Input id={id} inputMode="decimal" value={r.cutoff} onChange={(e) => setRow(i, { cutoff: e.target.value })} />}</Field>
                    <Button variant="ghost" aria-label={`Hapus subtes ${i + 1}`} disabled={rows.length === 1} onClick={() => setRows(rows.filter((_, j) => j !== i))}>
                      Hapus
                    </Button>
                  </div>
                ))}
                <div>
                  <Button size="sm" disabled={rows.length >= 10} onClick={() => setRows([...rows, { packageKey: "", weight: "1", cutoff: "0" }])}>
                    Tambah subtes
                  </Button>
                </div>
                <p className="text-sm text-ink-2">
                  Skor battery = jumlah (nilai subtes x bobot) / {num(totalWeight || 0)}. Kraepelin dan hasil bertanda memakai nilai tinjauan (Kurang 40, Cukup 60, Baik 80, Baik Sekali 100).
                </p>
              </fieldset>
              <Field label="Ambang lulus battery" required>{({ id }) => <Input id={id} inputMode="decimal" value={f.pass} onChange={(e) => setF({ ...f, pass: e.target.value })} />}</Field>
              <Button variant="primary" onClick={publish}>
                Terbitkan versi battery
              </Button>
            </div>
          </section>
        </div>
      </PageState>
      {view ? <BatteryResults key={view} batteryKey={view} /> : null}
    </div>
  );
}

function BatteryResults({ batteryKey }: { batteryKey: string }) {
  const q = useQuery<{ items: Result[] }>(`/batteries/${encodeURIComponent(batteryKey)}/results`);
  return (
    <section className="mt-10 border-t border-line pt-6">
      <h2 className="text-[20px]">Hasil battery {batteryKey}</h2>
      <PageState loading={q.loading} error={q.error} onRetry={q.reload} empty={q.data?.items.length === 0} emptyText="Belum ada hasil battery dalam akses Anda.">
        <div className="mt-2 overflow-x-auto">
          <table className="w-full border-collapse text-left text-sm">
            <caption className="sr-only">Hasil battery</caption>
            <thead>
              <tr className="border-b border-line text-ink-2">
                <th scope="col" className="py-2 pr-3">Kandidat</th>
                <th scope="col" className="py-2 pr-3">Lowongan</th>
                <th scope="col" className="py-2 pr-3">Skor</th>
                <th scope="col" className="py-2 pr-3">Hasil</th>
                <th scope="col" className="py-2 pr-3">Subtes</th>
                <th scope="col" className="py-2">Dihitung</th>
              </tr>
            </thead>
            <tbody>
              {q.data?.items.map((r) => (
                <tr key={r.id} className="border-b border-line align-top">
                  <td className="py-2 pr-3">{r.candidateName}</td>
                  <td className="py-2 pr-3">{r.jobTitle}</td>
                  <td className="py-2 pr-3 tabular-nums">{num(r.score)}</td>
                  <td className="py-2 pr-3">{r.passed ? "Lulus" : "Tidak lulus"}</td>
                  <td className="py-2 pr-3">
                    {r.components.map((c) => (
                      <span key={c.packageKey} className="block">
                        {c.packageKey}: {num(c.score)}
                        {c.source === "tinjauan" ? " (tinjauan)" : ""}
                        {c.passed ? "" : ` < cut-off ${num(c.cutoff)}`}
                      </span>
                    ))}
                  </td>
                  <td className="py-2">{fmtDateTime(r.computedAt)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </PageState>
    </section>
  );
}
