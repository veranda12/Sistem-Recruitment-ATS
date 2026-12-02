import { useState, type ReactNode } from "react";
import { Link, useParams } from "react-router";
import { ApiError, post, put, type Schemas } from "../../lib/api";
import { fmtDate, fmtDateTime } from "../../lib/format";
import { useSession } from "../../lib/session";
import { useQuery } from "../../lib/useQuery";
import { Alert, Badge, Button, DL, Dialog, Field, Input, PageHeader, PageState, Select, Textarea, useToast } from "../../ui";

// Migrasi HRIS (pekerjaan 2-7, BRD 7.7, K-10): batch dari lamaran hired, persetujuan empat mata, berkas CSV atau API
// tarik, hasil per item (berhasil + employee ID atau gagal + pesan). Halaman ini tidak pernah menampilkan NIK lengkap;
// berkas CSV memuatnya dan setiap unduhan diaudit server.

type Ready = Schemas["HrisReadyItem"];
type BatchListItem = Schemas["HrisBatchListItem"];
type Batch = Schemas["HrisBatch"];
type BatchItem = Schemas["HrisBatchItem"];
type Mapping = Schemas["HrisMapping"];
type Column = Schemas["HrisColumn"];
type Client = Schemas["IntegrationClient"];
type ImportResult = {
  committed: boolean;
  rows: { row: number; ref: string; outcome: string; employeeId?: string; message?: string }[];
  migrated: number;
  failed: number;
  unchanged: number;
  errors: number;
};

export const batchStatus: Record<Batch["status"], { status: string; text: string }> = {
  pending_approval: { status: "draft", text: "Menunggu persetujuan" },
  approved: { status: "active", text: "Disetujui, menunggu hasil" },
  closed: { status: "closed", text: "Selesai" },
  rejected: { status: "rejected", text: "Ditolak" },
};
export const itemStatus: Record<BatchItem["status"], { status: string; text: string }> = {
  queued: { status: "draft", text: "Antre" },
  migrated: { status: "hired", text: "Berhasil pindah" },
  failed: { status: "rejected", text: "Gagal" },
  cancelled: { status: "withdrawn", text: "Dibatalkan" },
};
const sourceLabel: Record<string, string> = { csv: "impor CSV", api: "API HRIS", manual: "isian manual" };
const errText = (e: ApiError | null) => (e ? (Object.values(e.fieldErrors)[0] ?? e.message) : "");

// ---- Daftar siap + batch

export function HrisPage() {
  const { can } = useSession();
  const canManage = can("hris.manage");
  const ready = useQuery<{ items: Ready[]; mappingVersion: number }>(canManage ? "/hris/ready" : null);
  const batches = useQuery<{ items: BatchListItem[] }>("/hris/batches");
  const [picked, setPicked] = useState<string[]>([]);
  const [creating, setCreating] = useState(false);
  const toggle = (id: string) => setPicked((xs) => (xs.includes(id) ? xs.filter((x) => x !== id) : [...xs, id]));
  const okItems = ready.data?.items.filter((r) => r.problems.length === 0) ?? [];

  return (
    <div>
      <PageHeader
        title="Migrasi HRIS"
        subtitle="Kirim kandidat yang sudah diterima ke sistem HR perusahaan. Batch wajib disetujui orang lain sebelum berkas atau API dapat diambil."
        actions={can("settings.manage") || can("credentials.manage") ? <Link className="font-semibold text-primary underline" to="/staf/pengaturan-hris">Pengaturan HRIS</Link> : null}
      />
      {canManage ? (
        <section aria-labelledby="h-siap" className="mb-8">
          <div className="mb-2 flex flex-wrap items-center justify-between gap-2">
            <h2 id="h-siap" className="text-xl">
              Siap dimigrasi
            </h2>
            <div className="flex flex-wrap gap-2">
              <Button size="sm" disabled={okItems.length === 0} onClick={() => setPicked(okItems.map((r) => r.applicationId))}>
                Pilih semua yang lengkap
              </Button>
              <Button size="sm" variant="primary" disabled={picked.length === 0} onClick={() => setCreating(true)}>
                Buat batch ({picked.length})
              </Button>
            </div>
          </div>
          <PageState loading={ready.loading} error={ready.error} empty={ready.data?.items.length === 0} emptyText="Belum ada kandidat diterima yang menunggu migrasi." onRetry={ready.reload}>
            <ul className="flex flex-col gap-2">
              {ready.data?.items.map((r) => (
                <li key={r.applicationId} className="rounded-md border border-line p-3">
                  <label className="flex min-h-11 cursor-pointer items-start gap-3">
                    <input type="checkbox" className="mt-1 h-5 w-5" checked={picked.includes(r.applicationId)} onChange={() => toggle(r.applicationId)} aria-describedby={`siap-${r.applicationId}`} />
                    <span className="min-w-0 flex-1">
                      <span className="font-semibold">{r.fullName}</span> <span className="text-ink-2">· {r.nikMasked}</span>
                      <span className="block text-sm text-ink-2">
                        {r.jobTitle} · {r.unitCode} · diterima {fmtDate(r.hiredAt)}
                        {r.lastItemStatus ? ` · percobaan sebelumnya: ${itemStatus[r.lastItemStatus as BatchItem["status"]]?.text ?? r.lastItemStatus}` : ""}
                      </span>
                      <span id={`siap-${r.applicationId}`} className="mt-1 flex flex-wrap gap-2">
                        {r.problems.length === 0 ? <Badge status="published">Data lengkap</Badge> : <Badge status="rejected">Belum lengkap</Badge>}
                        {r.rehire ? <Badge status="draft">Mantan karyawan</Badge> : null}
                      </span>
                      {r.problems.length > 0 ? (
                        <ul className="mt-1 list-disc pl-5 text-sm">
                          {r.problems.map((p) => (
                            <li key={p}>{p}</li>
                          ))}
                        </ul>
                      ) : null}
                    </span>
                  </label>
                </li>
              ))}
            </ul>
          </PageState>
        </section>
      ) : null}

      <section aria-labelledby="h-batch">
        <h2 id="h-batch" className="mb-2 text-xl">
          Batch migrasi
        </h2>
        <PageState loading={batches.loading} error={batches.error} empty={batches.data?.items.length === 0} emptyText="Belum ada batch migrasi." onRetry={batches.reload}>
          <ul className="flex flex-col gap-2">
            {batches.data?.items.map((b) => (
              <li key={b.id} className="flex flex-wrap items-center justify-between gap-2 rounded-md border border-line p-3">
                <div>
                  <Link to={`/staf/hris/${b.id}`} className="font-semibold text-primary underline">
                    {b.number}
                  </Link>{" "}
                  <Badge status={batchStatus[b.status].status}>{batchStatus[b.status].text}</Badge>
                  {b.canApprove ? <span className="ml-2 text-sm font-semibold text-warning">Perlu keputusan Anda</span> : null}
                  <p className="text-sm text-ink-2">
                    {b.total} kandidat: {b.migrated} berhasil, {b.failed} gagal, {b.queued} antre, {b.cancelled} batal · dibuat {b.createdByName}, {fmtDateTime(b.createdAt)}
                  </p>
                </div>
              </li>
            ))}
          </ul>
        </PageState>
      </section>

      {creating ? (
        <CreateBatchDialog
          ids={picked}
          names={Object.fromEntries((ready.data?.items ?? []).map((r) => [r.applicationId, r.fullName]))}
          onClose={() => setCreating(false)}
          onDone={() => {
            setCreating(false);
            setPicked([]);
            ready.reload();
            batches.reload();
          }}
        />
      ) : null}
    </div>
  );
}

type Problem = { applicationId: string; fullName: string; problems: string[] };

function CreateBatchDialog({ ids, names, onClose, onDone }: { ids: string[]; names: Record<string, string>; onClose: () => void; onDone: () => void }) {
  const toast = useToast();
  const [note, setNote] = useState("");
  const [err, setErr] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  const problems = err?.code === "hris_validation_failed" ? ((err.details as { items?: Problem[] } | undefined)?.items ?? []) : [];
  const submit = async () => {
    setBusy(true);
    setErr(null);
    try {
      const r = await post<Schemas["HrisBatchRef"]>("/hris/batches", { applicationIds: ids, note });
      toast("success", `Batch ${r.number} dibuat dan menunggu persetujuan.`);
      onDone();
    } catch (e) {
      setErr(e as ApiError);
    } finally {
      setBusy(false);
    }
  };
  return (
    <Dialog open onOpenChange={(o) => !o && onClose()} title={`Buat batch migrasi (${ids.length} kandidat)`} description="Semua kandidat diperiksa ulang. Bila satu saja belum lengkap, batch tidak dibuat.">
      {err ? (
        <Alert tone="danger" title={err.message}>
          {problems.length > 0 ? (
            <ul className="mt-1 list-disc pl-5">
              {problems.map((p) => (
                <li key={p.applicationId}>
                  {p.fullName || names[p.applicationId] || p.applicationId}: {p.problems.join(" ")}
                </li>
              ))}
            </ul>
          ) : (
            errText(err) !== err.message ? errText(err) : null
          )}
        </Alert>
      ) : null}
      <Field label="Catatan untuk penyetuju" hint="Opsional, maksimal 500 karakter.">
        {({ id, describedBy }) => <Textarea id={id} aria-describedby={describedBy} value={note} maxLength={500} onChange={(e) => setNote(e.target.value)} />}
      </Field>
      <div className="mt-4 flex justify-end gap-2">
        <Button onClick={onClose}>Batal</Button>
        <Button variant="primary" busy={busy} onClick={submit}>
          Buat batch
        </Button>
      </div>
    </Dialog>
  );
}

// ---- Detail batch

async function downloadCsv(id: string, number: string) {
  let res: Response;
  try {
    res = await fetch(`/api/v1/hris/batches/${id}/csv`, { credentials: "same-origin" });
  } catch {
    throw new ApiError(0, null, null);
  }
  if (!res.ok) {
    const body = await res.json().catch(() => null);
    const ra = res.headers.get("Retry-After");
    throw new ApiError(res.status, body, ra ? Number(ra) : null);
  }
  const url = URL.createObjectURL(await res.blob());
  const a = document.createElement("a");
  a.href = url;
  a.download = `${number.replaceAll("/", "-")}.csv`;
  document.body.append(a);
  a.click();
  a.remove();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}

export function HrisBatchPage() {
  const { id = "" } = useParams();
  const q = useQuery<Batch>(`/hris/batches/${id}`);
  const toast = useToast();
  const [deciding, setDeciding] = useState<"approve" | "reject" | null>(null);
  const [importing, setImporting] = useState(false);
  const [recording, setRecording] = useState<BatchItem | null>(null);
  const [cancelling, setCancelling] = useState<BatchItem | null>(null);
  const [dlErr, setDlErr] = useState<ApiError | null>(null);
  const [dlBusy, setDlBusy] = useState(false);
  const b = q.data;
  const download = async () => {
    if (!b) return;
    setDlBusy(true);
    setDlErr(null);
    try {
      await downloadCsv(b.id, b.number);
      toast("success", "Berkas diunduh. Isinya data pribadi lengkap: simpan hanya di tempat yang diizinkan dan hapus setelah diimpor ke HRIS.");
    } catch (e) {
      setDlErr(e as ApiError);
    } finally {
      setDlBusy(false);
    }
  };
  return (
    <div>
      <p className="mb-2">
        <Link to="/staf/hris" className="text-primary underline">
          Kembali ke migrasi HRIS
        </Link>
      </p>
      <PageState loading={q.loading && !b} error={q.error} onRetry={q.reload}>
        {b ? (
          <>
            <PageHeader title={`Batch ${b.number}`} subtitle={<Badge status={batchStatus[b.status].status}>{batchStatus[b.status].text}</Badge>} />
            <DL
              items={[
                ["Dibuat", `${b.createdByName}, ${fmtDateTime(b.createdAt)}`],
                ["Catatan", b.note || "-"],
                ["Keputusan", b.decidedAt ? `${b.decidedByName ?? "-"}, ${fmtDateTime(b.decidedAt)}${b.decisionNote ? `: ${b.decisionNote}` : ""}` : "Belum diputus"],
                ["Mapping", `Versi ${b.mappingVersion} (${b.columns.length} kolom)`],
                ...(b.closedAt ? ([["Selesai", fmtDateTime(b.closedAt)]] as [string, string][]) : []),
              ]}
            />
            {dlErr ? (
              <div className="mt-3">
                <Alert tone="danger">{errText(dlErr)}</Alert>
              </div>
            ) : null}
            <div className="mt-4 flex flex-wrap gap-2">
              {b.canApprove ? (
                <>
                  <Button variant="primary" onClick={() => setDeciding("approve")}>
                    Setujui batch
                  </Button>
                  <Button onClick={() => setDeciding("reject")}>Tolak batch</Button>
                </>
              ) : null}
              {b.status === "pending_approval" && !b.canApprove ? <p className="text-sm text-ink-2">Menunggu persetujuan pemegang izin persetujuan HRIS selain pembuat batch.</p> : null}
              {b.canDownload ? (
                <Button busy={dlBusy} onClick={download}>
                  Unduh berkas CSV untuk HRIS
                </Button>
              ) : null}
              {b.canRecord ? <Button onClick={() => setImporting(true)}>Impor hasil dari HRIS</Button> : null}
            </div>
            <h2 className="mt-6 mb-2 text-xl">Kandidat ({b.items.length})</h2>
            <ul className="flex flex-col gap-2">
              {b.items.map((it) => (
                <li key={it.id} className="rounded-md border border-line p-3">
                  <div className="flex flex-wrap items-center gap-2">
                    <Link to={`/staf/lamaran/${it.applicationId}`} className="font-semibold text-primary underline">
                      {it.fullName}
                    </Link>
                    <span className="text-ink-2">{it.nikMasked}</span>
                    <Badge status={itemStatus[it.status].status}>{itemStatus[it.status].text}</Badge>
                  </div>
                  <p className="text-sm text-ink-2">
                    {it.jobTitle} · Referensi <code className="break-all">{it.id}</code>
                  </p>
                  {it.status === "migrated" ? <p className="text-sm">Employee ID: <strong>{it.employeeId}</strong></p> : null}
                  {it.status === "failed" ? <p className="text-sm">Pesan HRIS: {it.message}</p> : null}
                  {it.status === "cancelled" && it.cancelReason ? <p className="text-sm">Alasan batal: {it.cancelReason}</p> : null}
                  {it.resultAt ? (
                    <p className="text-sm text-ink-2">
                      Dicatat {fmtDateTime(it.resultAt)} lewat {sourceLabel[it.resultSource] ?? it.resultSource}
                      {it.resultByName ? ` oleh ${it.resultByName}` : it.resultClientName ? ` (${it.resultClientName})` : ""}
                    </p>
                  ) : null}
                  <div className="mt-2 flex flex-wrap gap-2">
                    {b.canRecord && (it.status === "queued" || it.status === "failed") ? (
                      <Button size="sm" onClick={() => setRecording(it)}>
                        Catat hasil
                      </Button>
                    ) : null}
                    {it.canCancel ? (
                      <Button size="sm" onClick={() => setCancelling(it)}>
                        Batalkan migrasi
                      </Button>
                    ) : null}
                  </div>
                </li>
              ))}
            </ul>
            {deciding ? <DecideDialog batch={b} decision={deciding} onClose={() => setDeciding(null)} onDone={() => { setDeciding(null); q.reload(); }} /> : null}
            {importing ? <ImportResultsDialog batch={b} onClose={() => setImporting(false)} onDone={q.reload} /> : null}
            {recording ? <RecordDialog item={recording} onClose={() => setRecording(null)} onDone={() => { setRecording(null); q.reload(); }} /> : null}
            {cancelling ? <CancelItemDialog item={cancelling} onClose={() => setCancelling(null)} onDone={() => { setCancelling(null); q.reload(); }} /> : null}
          </>
        ) : null}
      </PageState>
    </div>
  );
}

function DecideDialog({ batch, decision, onClose, onDone }: { batch: Batch; decision: "approve" | "reject"; onClose: () => void; onDone: () => void }) {
  const toast = useToast();
  const [note, setNote] = useState("");
  const [err, setErr] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  const submit = async () => {
    setBusy(true);
    setErr(null);
    try {
      await post(`/hris/batches/${batch.id}/decision`, { decision, note, version: batch.version });
      toast("success", decision === "approve" ? "Batch disetujui. Berkas dan API HRIS kini tersedia." : "Batch ditolak; kandidat kembali ke daftar siap.");
      onDone();
    } catch (e) {
      setErr(e as ApiError);
    } finally {
      setBusy(false);
    }
  };
  return (
    <Dialog
      open
      onOpenChange={(o) => !o && onClose()}
      title={decision === "approve" ? `Setujui batch ${batch.number}` : `Tolak batch ${batch.number}`}
      description={decision === "approve" ? "Setelah disetujui, data pribadi lengkap kandidat dapat diunduh atau diambil HRIS." : "Kandidat di batch ini kembali ke daftar siap dimigrasi."}
    >
      {err ? <Alert tone="danger">{errText(err)}</Alert> : null}
      <Field label={decision === "reject" ? "Alasan menolak" : "Catatan"} required={decision === "reject"} hint={decision === "reject" ? "5 sampai 500 karakter." : "Opsional."} error={err?.fieldErrors.note}>
        {({ id, describedBy, invalid }) => <Textarea id={id} aria-describedby={describedBy} invalid={invalid} value={note} maxLength={500} onChange={(e) => setNote(e.target.value)} />}
      </Field>
      <div className="mt-4 flex justify-end gap-2">
        <Button onClick={onClose}>Batal</Button>
        <Button variant={decision === "approve" ? "primary" : "danger"} busy={busy} onClick={submit}>
          {decision === "approve" ? "Setujui" : "Tolak"}
        </Button>
      </div>
    </Dialog>
  );
}

const outcomeText: Record<string, string> = { migrated: "Berhasil", failed: "Gagal", unchanged: "Tidak berubah", error: "Galat" };

function ImportResultsDialog({ batch, onClose, onDone }: { batch: Batch; onClose: () => void; onDone: () => void }) {
  const toast = useToast();
  const [csv, setCsv] = useState("");
  const [res, setRes] = useState<ImportResult | null>(null);
  const [err, setErr] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  const run = async (commit: boolean) => {
    setBusy(true);
    setErr(null);
    try {
      const r = await post<ImportResult>(`/hris/batches/${batch.id}/results/import`, { csv, commit });
      setRes(r);
      if (commit) {
        toast("success", `Hasil diterapkan: ${r.migrated} berhasil, ${r.failed} gagal, ${r.unchanged} tidak berubah, ${r.errors} galat.`);
        onDone();
      }
    } catch (e) {
      setErr(e as ApiError);
    } finally {
      setBusy(false);
    }
  };
  return (
    <Dialog open onOpenChange={(o) => !o && onClose()} title={`Impor hasil batch ${batch.number}`} description="Pratinjau dulu; baris bergalat dilewati. Impor ulang berkas yang sama aman (per referensi).">
      {err ? <Alert tone="danger">{errText(err)}</Alert> : null}
      <Field label="Berkas CSV hasil dari HRIS" hint="Kolom wajib: ref, status (berhasil/gagal). Opsional: employee_id (wajib bila berhasil), pesan (wajib bila gagal). Pemisah koma atau titik koma.">
        {({ id, describedBy }) => (
          <input
            id={id}
            aria-describedby={describedBy}
            type="file"
            accept=".csv,text/csv"
            className="min-h-11"
            onChange={async (e) => {
              const file = e.target.files?.[0];
              setRes(null);
              setCsv(file ? await file.text() : "");
            }}
          />
        )}
      </Field>
      {res ? (
        <div className="mt-3">
          <p className="text-[15px]">
            {res.committed ? "Hasil impor" : "Pratinjau"}: {res.migrated} berhasil, {res.failed} gagal, {res.unchanged} tidak berubah, {res.errors} galat.
          </p>
          <ul className="mt-2 max-h-60 overflow-y-auto text-sm">
            {res.rows
              .filter((r) => r.outcome !== "unchanged")
              .map((r) => (
                <li key={r.row}>
                  Baris {r.row}: {outcomeText[r.outcome] ?? r.outcome}
                  {r.employeeId ? ` ${r.employeeId}` : ""}
                  {r.message ? ` (${r.message})` : ""}
                </li>
              ))}
          </ul>
        </div>
      ) : null}
      <div className="mt-4 flex justify-end gap-2">
        <Button onClick={onClose}>Tutup</Button>
        <Button busy={busy} disabled={!csv} onClick={() => run(false)}>
          Pratinjau
        </Button>
        <Button variant="primary" busy={busy} disabled={!csv || !res || res.committed} onClick={() => run(true)}>
          Terapkan
        </Button>
      </div>
    </Dialog>
  );
}

function RecordDialog({ item, onClose, onDone }: { item: BatchItem; onClose: () => void; onDone: () => void }) {
  const toast = useToast();
  const [status, setStatus] = useState("berhasil");
  const [employeeId, setEmployeeId] = useState("");
  const [message, setMessage] = useState("");
  const [err, setErr] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  const submit = async () => {
    setBusy(true);
    setErr(null);
    try {
      await post(`/hris/items/${item.id}/result`, { status, employeeId, message });
      toast("success", "Hasil migrasi dicatat.");
      onDone();
    } catch (e) {
      setErr(e as ApiError);
    } finally {
      setBusy(false);
    }
  };
  return (
    <Dialog open onOpenChange={(o) => !o && onClose()} title={`Catat hasil: ${item.fullName}`} description="Pakai bila HRIS tidak memakai API dan tidak mengirim berkas hasil.">
      {err && Object.keys(err.fieldErrors).length === 0 ? <Alert tone="danger">{err.message}</Alert> : null}
      <Field label="Hasil" required>
        {({ id }) => (
          <Select id={id} value={status} onChange={(e) => setStatus(e.target.value)}>
            <option value="berhasil">Berhasil pindah</option>
            <option value="gagal">Gagal</option>
          </Select>
        )}
      </Field>
      {status === "berhasil" ? (
        <Field label="Employee ID dari HRIS" required error={err?.fieldErrors.employeeId}>
          {({ id, describedBy, invalid }) => <Input id={id} aria-describedby={describedBy} invalid={invalid} value={employeeId} maxLength={50} onChange={(e) => setEmployeeId(e.target.value)} />}
        </Field>
      ) : (
        <Field label="Pesan galat dari HRIS" required error={err?.fieldErrors.message}>
          {({ id, describedBy, invalid }) => <Textarea id={id} aria-describedby={describedBy} invalid={invalid} value={message} maxLength={500} onChange={(e) => setMessage(e.target.value)} />}
        </Field>
      )}
      <div className="mt-4 flex justify-end gap-2">
        <Button onClick={onClose}>Batal</Button>
        <Button variant="primary" busy={busy} onClick={submit}>
          Simpan hasil
        </Button>
      </div>
    </Dialog>
  );
}

function CancelItemDialog({ item, onClose, onDone }: { item: BatchItem; onClose: () => void; onDone: () => void }) {
  const toast = useToast();
  const [reason, setReason] = useState("");
  const [err, setErr] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  const submit = async () => {
    setBusy(true);
    setErr(null);
    try {
      await post(`/hris/items/${item.id}/cancel`, { reason, version: item.version });
      toast("success", "Migrasi dibatalkan; kandidat kembali ke daftar siap.");
      onDone();
    } catch (e) {
      setErr(e as ApiError);
    } finally {
      setBusy(false);
    }
  };
  return (
    <Dialog open onOpenChange={(o) => !o && onClose()} title={`Batalkan migrasi ${item.fullName}`} description={`Employee ID ${item.employeeId} dilepas. Pastikan data karyawan di HRIS sudah dibatalkan atau dihapus.`}>
      {err && !err.fieldErrors.reason ? <Alert tone="danger">{err.message}</Alert> : null}
      <Field label="Alasan pembatalan" required hint="10 sampai 500 karakter." error={err?.fieldErrors.reason}>
        {({ id, describedBy, invalid }) => <Textarea id={id} aria-describedby={describedBy} invalid={invalid} value={reason} maxLength={500} onChange={(e) => setReason(e.target.value)} />}
      </Field>
      <div className="mt-4 flex justify-end gap-2">
        <Button onClick={onClose}>Kembali</Button>
        <Button variant="danger" busy={busy} onClick={submit}>
          Batalkan migrasi
        </Button>
      </div>
    </Dialog>
  );
}

// ---- Pengaturan: mapping kolom (settings.manage) dan token integrasi (credentials.manage)

export function HrisSettingsPage() {
  const { can } = useSession();
  return (
    <div>
      <PageHeader title="Pengaturan HRIS" subtitle="Format kolom berkas/API untuk HRIS dan token yang dipakai HRIS mengambil data." />
      {can("settings.manage") || can("hris.manage") ? <MappingEditor /> : null}
      {can("credentials.manage") ? <ClientsSection {...hrisClients} /> : null}
    </div>
  );
}

function MappingEditor() {
  const q = useQuery<Mapping>("/hris/mapping");
  const toast = useToast();
  const [draft, setDraft] = useState<Column[] | null>(null);
  const [reason, setReason] = useState("");
  const [err, setErr] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  const m = q.data;
  const cols = draft ?? m?.items ?? [];
  const label = (k: string) => m?.fields.find((f) => f.key === k)?.label ?? k;
  const setCol = (i: number, patch: Partial<Column>) => setDraft(cols.map((c, j) => (j === i ? { ...c, ...patch } : c)));
  const unused = (m?.fields ?? []).filter((f) => !cols.some((c) => c.field === f.key));
  const save = async () => {
    if (!m) return;
    setBusy(true);
    setErr(null);
    try {
      await put("/hris/mapping", { items: cols, expectedVersion: m.version, reason });
      toast("success", "Mapping disimpan. Batch berikutnya memakai format ini.");
      setDraft(null);
      setReason("");
      q.reload();
    } catch (e) {
      setErr(e as ApiError);
    } finally {
      setBusy(false);
    }
  };
  return (
    <section aria-labelledby="h-mapping" className="mb-8">
      <h2 id="h-mapping" className="mb-1 text-xl">
        Mapping kolom
      </h2>
      <p className="mb-3 text-sm text-ink-2">
        Urutan baris = urutan kolom berkas. Kolom wajib harus terisi sebelum kandidat dapat dimasukkan ke batch. Batch yang sudah dibuat tetap memakai mapping saat dibuat.
      </p>
      <PageState loading={q.loading && !m} error={q.error} onRetry={q.reload}>
        {m ? (
          <>
            <p className="mb-2 text-sm">{m.isDefault ? "Memakai mapping bawaan (belum pernah disimpan)." : `Versi ${m.version}.`}</p>
            {err && Object.keys(err.fieldErrors).length > 0 ? (
              <Alert tone="danger" title="Mapping belum sah">
                <ul className="list-disc pl-5">
                  {Object.entries(err.fieldErrors).map(([k, v]) => (
                    <li key={k}>
                      {k.startsWith("items.") ? `Baris ${Number(k.split(".")[1]) + 1}: ` : ""}
                      {v}
                    </li>
                  ))}
                </ul>
              </Alert>
            ) : err ? (
              <Alert tone="danger">{err.message}</Alert>
            ) : null}
            <ol className="mt-2 flex flex-col gap-2">
              {cols.map((c, i) => (
                <li key={`${c.field}-${i}`} className="flex flex-wrap items-end gap-2 rounded-md border border-line p-2">
                  <span className="min-w-[200px] flex-1 text-sm">
                    <span className="block font-semibold">{label(c.field)}</span>
                    <span className="text-ink-2">{c.field}</span>
                  </span>
                  <label className="flex flex-col text-sm">
                    Nama kolom
                    <Input aria-label={`Nama kolom ${label(c.field)}`} disabled={!m.canEdit} value={c.column} maxLength={64} onChange={(e) => setCol(i, { column: e.target.value })} />
                  </label>
                  <label className="flex min-h-11 items-center gap-2 text-sm">
                    <input type="checkbox" className="h-5 w-5" disabled={!m.canEdit || c.field === "ref"} checked={c.required || c.field === "ref"} onChange={(e) => setCol(i, { required: e.target.checked })} />
                    Wajib
                  </label>
                  {m.canEdit && c.field !== "ref" ? (
                    <Button size="sm" variant="ghost" onClick={() => setDraft(cols.filter((_, j) => j !== i))} aria-label={`Hapus kolom ${label(c.field)}`}>
                      Hapus
                    </Button>
                  ) : null}
                </li>
              ))}
            </ol>
            {m.canEdit ? (
              <div className="mt-3 flex flex-col gap-3">
                {unused.length > 0 ? (
                  <Field label="Tambah field">
                    {({ id }) => (
                      <Select
                        id={id}
                        value=""
                        onChange={(e) => e.target.value && setDraft([...cols, { field: e.target.value, column: e.target.value, required: false }])}
                      >
                        <option value="">Pilih field</option>
                        {unused.map((f) => (
                          <option key={f.key} value={f.key}>
                            {f.label}
                          </option>
                        ))}
                      </Select>
                    )}
                  </Field>
                ) : null}
                <Field label="Alasan perubahan" required hint="5 sampai 500 karakter; tercatat di riwayat pengaturan." error={err?.fieldErrors.reason}>
                  {({ id, describedBy, invalid }) => <Input id={id} aria-describedby={describedBy} invalid={invalid} value={reason} maxLength={500} onChange={(e) => setReason(e.target.value)} />}
                </Field>
                <div className="flex gap-2">
                  <Button variant="primary" busy={busy} disabled={!draft} onClick={save}>
                    Simpan mapping
                  </Button>
                  <Button disabled={!draft} onClick={() => setDraft(null)}>
                    Batalkan perubahan
                  </Button>
                </div>
              </div>
            ) : (
              <p className="mt-2 text-sm text-ink-2">Mapping hanya dapat diubah pemegang izin pengaturan sistem.</p>
            )}
          </>
        ) : null}
      </PageState>
    </section>
  );
}

type ClientsProps = { path: string; title: string; intro: ReactNode; nameHint: string; revokeNote: string; headingId: string };

const hrisClients: ClientsProps = {
  path: "/hris/clients",
  title: "Token integrasi HRIS",
  intro: (
    <>
      HRIS memakai token ini sebagai header <code>Authorization: Bearer</code> untuk <code>GET /api/v1/integrations/hris/items</code> dan{" "}
      <code>POST /api/v1/integrations/hris/items/&#123;ref&#125;/result</code>. Token hanya tampil sekali.
    </>
  ),
  nameHint: "Mis. HRIS Payroll produksi.",
  revokeNote: "HRIS yang memakai token ini langsung ditolak. Tidak dapat dibatalkan; buat token baru bila perlu.",
  headingId: "h-token",
};

/** Token klien integrasi (credentials.manage): HRIS dan webhook status email memakai tabel yang sama, tujuan berbeda. */
export function ClientsSection({ path, title, intro, nameHint, revokeNote, headingId }: ClientsProps) {
  const q = useQuery<{ items: Client[] }>(path);
  const toast = useToast();
  const [name, setName] = useState("");
  const [created, setCreated] = useState<{ name: string; token: string } | null>(null);
  const [err, setErr] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  const [revoking, setRevoking] = useState<Client | null>(null);
  const create = async () => {
    setBusy(true);
    setErr(null);
    try {
      const r = await post<{ id: string; name: string; tokenHint: string; token: string }>(path, { name });
      setCreated({ name: r.name, token: r.token });
      setName("");
      q.reload();
    } catch (e) {
      setErr(e as ApiError);
    } finally {
      setBusy(false);
    }
  };
  const revoke = async () => {
    if (!revoking) return;
    try {
      await post(`${path}/${revoking.id}/revoke`);
      toast("success", `Token ${revoking.name} dicabut.`);
      setRevoking(null);
      q.reload();
    } catch (e) {
      toast("danger", (e as ApiError).message);
    }
  };
  return (
    <section aria-labelledby={headingId}>
      <h2 id={headingId} className="mb-1 text-xl">
        {title}
      </h2>
      <p className="mb-3 text-sm text-ink-2">{intro}</p>
      {created ? (
        <Alert tone="warning" title={`Token untuk ${created.name}: salin sekarang, tidak akan ditampilkan lagi`}>
          <code className="block break-all rounded-sm bg-white p-2 text-[13px]" aria-label="Token baru">
            {created.token}
          </code>
          <Button size="sm" className="mt-2" onClick={() => setCreated(null)}>
            Sudah disalin
          </Button>
        </Alert>
      ) : null}
      <div className="mt-3 flex flex-wrap items-end gap-2">
        <Field label="Nama klien" hint={nameHint} error={err?.fieldErrors.name}>
          {({ id, describedBy, invalid }) => <Input id={id} aria-describedby={describedBy} invalid={invalid} value={name} maxLength={100} onChange={(e) => setName(e.target.value)} />}
        </Field>
        <Button variant="primary" busy={busy} disabled={name.trim().length < 3} onClick={create}>
          Buat token
        </Button>
      </div>
      <PageState loading={q.loading && !q.data} error={q.error} empty={q.data?.items.length === 0} emptyText="Belum ada token integrasi." onRetry={q.reload}>
        <ul className="mt-3 flex flex-col gap-2">
          {q.data?.items.map((c) => (
            <li key={c.id} className="flex flex-wrap items-center justify-between gap-2 rounded-md border border-line p-3">
              <div>
                <span className="font-semibold">{c.name}</span> <span className="text-ink-2">· akhiran {c.tokenHint}</span>{" "}
                {c.revokedAt ? <Badge status="withdrawn">Dicabut</Badge> : <Badge status="published">Aktif</Badge>}
                <p className="text-sm text-ink-2">
                  Dibuat {c.createdByName}, {fmtDateTime(c.createdAt)} · terakhir dipakai {c.lastUsedAt ? fmtDateTime(c.lastUsedAt) : "belum pernah"}
                  {c.revokedAt ? ` · dicabut ${c.revokedByName ?? ""} ${fmtDateTime(c.revokedAt)}` : ""}
                </p>
              </div>
              {!c.revokedAt ? (
                <Button size="sm" onClick={() => setRevoking(c)}>
                  Cabut
                </Button>
              ) : null}
            </li>
          ))}
        </ul>
      </PageState>
      {revoking ? (
        <Dialog open onOpenChange={(o) => !o && setRevoking(null)} title={`Cabut token ${revoking.name}?`} description={revokeNote}>
          <div className="flex justify-end gap-2">
            <Button onClick={() => setRevoking(null)}>Kembali</Button>
            <Button variant="danger" onClick={revoke}>
              Cabut token
            </Button>
          </div>
        </Dialog>
      ) : null}
    </section>
  );
}

/** Ringkasan migrasi HRIS di detail lamaran staf. */
export function HrisSummarySection({ summary }: { summary: Schemas["HrisSummary"] | null | undefined }) {
  const { can } = useSession();
  if (!summary) return null;
  const s = itemStatus[summary.status];
  return (
    <section aria-label="Migrasi HRIS" className="mt-6 border-t border-line pt-4">
      <div className="flex flex-wrap items-center gap-2">
        <h3 className="font-semibold">Migrasi HRIS</h3>
        <Badge status={s.status}>{s.text}</Badge>
      </div>
      <p className="mt-1 text-sm">
        Batch{" "}
        {can("hris.manage") || can("hris.approve") ? (
          <Link to={`/staf/hris/${summary.batchId}`} className="text-primary underline">
            {summary.batchNumber}
          </Link>
        ) : (
          summary.batchNumber
        )}
        {summary.status === "migrated" ? ` · Employee ID ${summary.employeeId}` : ""}
        {summary.resultAt ? ` · ${fmtDate(summary.resultAt)}` : ""}
      </p>
    </section>
  );
}
