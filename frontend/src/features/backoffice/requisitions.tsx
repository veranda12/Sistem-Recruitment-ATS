import { useState } from "react";
import { ApiError, post, type Schemas } from "../../lib/api";
import { fmtDate, fmtDateTime, reasonLabel } from "../../lib/format";
import { useTracks } from "../../lib/tracks";
import { useSession } from "../../lib/session";
import { useQuery } from "../../lib/useQuery";
import { Alert, Badge, Button, Dialog, Field, Input, PageHeader, PageState, Select, Textarea, useToast } from "../../ui";

// Permintaan tenaga kerja (PTK, BRD 3.1): nomor otomatis, PKWT/PKWTT, JD + kualifikasi, approval bertingkat
// (HR lalu Manajemen), dan amandemen penambahan headcount (pekerjaan 2-4).

type Req = {
  id: string;
  number: string;
  title: string;
  headcount: number;
  employmentType: string;
  contractMonths: number | null;
  status: string;
  unitName: string;
  locationName: string;
  requestedBy: string;
  requestedByName: string;
  version: number;
  decisionNote: string;
  track: string;
  line: string | null;
  targetJoinDate: string | null;
  reasonCategory: string | null;
  approvalLevel: number;
  approvalLevels: number;
};
type Detail = Schemas["RequisitionDetail"];
type Amendment = Schemas["RequisitionAmendment"];
type Capacity = Schemas["ApprovalCapacity"];

export const hubunganKerja: Record<string, string> = {
  full_time: "PKWTT (karyawan tetap)",
  contract: "PKWT (kontrak)",
  internship: "Magang",
  part_time: "Paruh waktu",
};
const levelName: Record<number, string> = { 1: "HR", 2: "Manajemen" };

function statusText(r: { status: string; approvalLevel: number; approvalLevels: number }) {
  if (r.status !== "submitted") return { draft: "Draft", approved: "Disetujui", rejected: "Ditolak", cancelled: "Dibatalkan" }[r.status] ?? r.status;
  if (r.approvalLevels <= 1) return "Menunggu persetujuan";
  return `Menunggu persetujuan level ${r.approvalLevel} dari ${r.approvalLevels} (${levelName[r.approvalLevel]})`;
}
const statusTone: Record<string, string> = { draft: "draft", submitted: "pending", approved: "success", rejected: "danger", cancelled: "draft" };

function errText(e: ApiError | null) {
  return e ? (Object.values(e.fieldErrors)[0] ?? e.message) : "";
}

const emptyForm = {
  unitCode: "",
  locationCode: "",
  title: "",
  headcount: "1",
  employmentType: "full_time",
  contractMonths: "",
  jobDescription: "",
  qualifications: "",
  justification: "",
  track: "",
  reasonCategory: "",
  line: "",
  targetJoinDate: "",
};

export function RequisitionsPage() {
  const tracks = useTracks();
  const q = useQuery<{ items: Req[] }>("/requisitions");
  const org = useQuery<{ units: { code: string; name: string }[]; locations: { code: string; name: string; city: string }[] }>("/org");
  const { session, can } = useSession();
  const toast = useToast();
  const [open, setOpen] = useState(false);
  const [detailId, setDetailId] = useState<string | null>(null);
  const [form, setForm] = useState(emptyForm);
  const [note, setNote] = useState("");
  const [err, setErr] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  const canDecide = can("requisitions.approve") || can("requisitions.approve_mgmt");

  const act = async (r: Req, action: string) => {
    setErr(null);
    try {
      const out = await post<Req>(`/requisitions/${r.id}/${action}`, { version: r.version, note });
      toast("success", action === "approve" && out.status === "submitted" ? `Level ${r.approvalLevel} disetujui; menunggu level berikutnya.` : "Status permintaan diperbarui.");
      setNote("");
      q.reload();
    } catch (e) {
      setErr(e as ApiError);
    }
  };
  const create = async () => {
    setBusy(true);
    setErr(null);
    try {
      await post("/requisitions", {
        ...form,
        headcount: Number(form.headcount),
        contractMonths: form.employmentType === "contract" && form.contractMonths.trim() ? Number(form.contractMonths) : null,
      });
      toast("success", "Permintaan tenaga kerja dibuat sebagai draft.");
      setOpen(false);
      setForm(emptyForm);
      q.reload();
    } catch (e) {
      setErr(e as ApiError);
    } finally {
      setBusy(false);
    }
  };
  const fe = err?.fieldErrors ?? {};
  return (
    <div className="max-w-5xl">
      <PageHeader
        title="Permintaan tenaga kerja"
        subtitle="PTK internal: nomor otomatis, disetujui berjenjang sebelum lowongan dapat diterbitkan."
        actions={can("requisitions.manage") ? <Button variant="primary" onClick={() => { setErr(null); setOpen(true); }}>Ajukan permintaan</Button> : null}
      />
      {err && !open ? (
        <div className="mb-4">
          <Alert tone="danger">{errText(err)}</Alert>
        </div>
      ) : null}
      <PageState loading={q.loading} error={q.error} onRetry={q.reload} empty={q.data?.items.length === 0} emptyText="Belum ada permintaan tenaga kerja.">
        <ul className="divide-y divide-line border-y border-line">
          {q.data?.items.map((r) => (
            <li key={r.id} className="py-4">
              <div className="flex flex-wrap items-center gap-2">
                <Badge status={statusTone[r.status] ?? "draft"}>{statusText(r)}</Badge>
                <span className="text-sm text-ink-2">{r.number}</span>
              </div>
              <p className="mt-1 font-semibold">
                {r.title} · {r.headcount} orang
              </p>
              <p className="text-sm text-ink-2">
                {r.unitName} · {r.locationName} · Track {tracks.label(r.track)} · {hubunganKerja[r.employmentType] ?? r.employmentType}
                {r.contractMonths ? ` ${r.contractMonths} bulan` : ""}
                {r.reasonCategory ? ` · ${reasonLabel[r.reasonCategory]}` : ""}
                {r.line ? ` · ${r.line}` : ""}
                {r.targetJoinDate ? ` · target masuk ${fmtDate(r.targetJoinDate)}` : ""} · diajukan {r.requestedByName}
                {r.decisionNote ? ` · catatan: ${r.decisionNote}` : ""}
              </p>
              <div className="mt-2 flex flex-wrap items-center gap-2">
                <Button size="sm" onClick={() => setDetailId(r.id)}>
                  Rincian {r.number}
                </Button>
                {r.status === "draft" && r.requestedBy === session?.user.id ? (
                  <Button size="sm" onClick={() => act(r, "submit")}>
                    Ajukan untuk persetujuan
                  </Button>
                ) : null}
                {r.status === "submitted" && canDecide && r.requestedBy !== session?.user.id ? (
                  <>
                    <Input aria-label={`Catatan keputusan untuk ${r.title}`} className="max-w-xs" value={note} onChange={(e) => setNote(e.target.value)} placeholder="Catatan keputusan" />
                    <Button size="sm" variant="primary" onClick={() => act(r, "approve")}>
                      Setujui
                    </Button>
                    <Button size="sm" onClick={() => act(r, "reject")}>
                      Tolak
                    </Button>
                  </>
                ) : null}
              </div>
            </li>
          ))}
        </ul>
      </PageState>
      {detailId ? <RequisitionDetail id={detailId} onClose={() => setDetailId(null)} onChanged={q.reload} /> : null}
      <Dialog open={open} onOpenChange={setOpen} title="Ajukan permintaan tenaga kerja">
        {err && open && Object.keys(fe).length === 0 ? <Alert tone="danger">{err.message}</Alert> : null}
        <div className="flex flex-col gap-3">
          <Field label="Posisi" required error={fe.title}>{({ id, invalid }) => <Input id={id} invalid={invalid} value={form.title} onChange={(e) => setForm({ ...form, title: e.target.value })} />}</Field>
          <Field label="Unit" required error={fe.unitCode}>
            {({ id, invalid }) => (
              <Select id={id} invalid={invalid} value={form.unitCode} onChange={(e) => setForm({ ...form, unitCode: e.target.value })}>
                <option value="">Pilih unit</option>
                {org.data?.units.map((u) => (
                  <option key={u.code} value={u.code}>
                    {u.name}
                  </option>
                ))}
              </Select>
            )}
          </Field>
          <Field label="Lokasi" required error={fe.locationCode}>
            {({ id, invalid }) => (
              <Select id={id} invalid={invalid} value={form.locationCode} onChange={(e) => setForm({ ...form, locationCode: e.target.value })}>
                <option value="">Pilih lokasi</option>
                {org.data?.locations.map((l) => (
                  <option key={l.code} value={l.code}>
                    {l.name}
                  </option>
                ))}
              </Select>
            )}
          </Field>
          <Field label="Jumlah kebutuhan" required error={fe.headcount}>
            {({ id, invalid }) => <Input id={id} invalid={invalid} inputMode="numeric" value={form.headcount} onChange={(e) => setForm({ ...form, headcount: e.target.value })} />}
          </Field>
          <Field label="Jenis hubungan kerja" required error={fe.employmentType}>
            {({ id, invalid }) => (
              <Select id={id} invalid={invalid} value={form.employmentType} onChange={(e) => setForm({ ...form, employmentType: e.target.value })}>
                {Object.entries(hubunganKerja).map(([k, v]) => (
                  <option key={k} value={k}>
                    {v}
                  </option>
                ))}
              </Select>
            )}
          </Field>
          {form.employmentType === "contract" ? (
            <Field label="Lama kontrak (bulan)" required hint="1 sampai 60 bulan." error={fe.contractMonths}>
              {({ id, invalid }) => <Input id={id} invalid={invalid} inputMode="numeric" value={form.contractMonths} onChange={(e) => setForm({ ...form, contractMonths: e.target.value })} />}
            </Field>
          ) : null}
          <Field label="Track" required error={fe.track}>
            {({ id, invalid }) => (
              <Select id={id} invalid={invalid} value={form.track} onChange={(e) => setForm({ ...form, track: e.target.value })}>
                <option value="">Pilih track</option>
                {tracks.active.map((t) => (
                  <option key={t.code} value={t.code}>
                    {t.name}
                  </option>
                ))}
              </Select>
            )}
          </Field>
          <Field label="Alasan permintaan" required error={fe.reasonCategory}>
            {({ id, invalid }) => (
              <Select id={id} invalid={invalid} value={form.reasonCategory} onChange={(e) => setForm({ ...form, reasonCategory: e.target.value })}>
                <option value="">Pilih alasan</option>
                {Object.entries(reasonLabel).map(([k, v]) => (
                  <option key={k} value={k}>
                    {v}
                  </option>
                ))}
              </Select>
            )}
          </Field>
          <Field label="Job description" required hint="Tugas dan tanggung jawab utama, 20 sampai 8000 karakter. Dipakai sebagai deskripsi lowongan." error={fe.jobDescription}>
            {({ id, invalid }) => <Textarea id={id} invalid={invalid} maxLength={8000} value={form.jobDescription} onChange={(e) => setForm({ ...form, jobDescription: e.target.value })} />}
          </Field>
          <Field label="Kualifikasi" required hint="Pendidikan, pengalaman, dan syarat lain, 10 sampai 8000 karakter." error={fe.qualifications}>
            {({ id, invalid }) => <Textarea id={id} invalid={invalid} maxLength={8000} value={form.qualifications} onChange={(e) => setForm({ ...form, qualifications: e.target.value })} />}
          </Field>
          <Field label="Line (opsional)" hint="Maksimal 100 karakter, contoh: Lini produksi 3." error={fe.line}>
            {({ id, invalid }) => <Input id={id} invalid={invalid} maxLength={100} value={form.line} onChange={(e) => setForm({ ...form, line: e.target.value })} />}
          </Field>
          <Field label="Target tanggal masuk (opsional)" hint="Tidak boleh sebelum hari ini saat diajukan." error={fe.targetJoinDate}>
            {({ id, invalid }) => <Input id={id} type="date" invalid={invalid} value={form.targetJoinDate} onChange={(e) => setForm({ ...form, targetJoinDate: e.target.value })} />}
          </Field>
          <Field label="Alasan kebutuhan" error={fe.justification}>{({ id }) => <Textarea id={id} value={form.justification} onChange={(e) => setForm({ ...form, justification: e.target.value })} />}</Field>
        </div>
        <div className="mt-4 flex justify-end gap-2">
          <Button onClick={() => setOpen(false)}>Batal</Button>
          <Button variant="primary" busy={busy} onClick={create}>
            Simpan draft
          </Button>
        </div>
      </Dialog>
    </div>
  );
}

/** Pilihan "memutus sebagai" bila principal memegang lebih dari satu kapasitas (diri sendiri dan/atau delegasi). */
function CapacitySelect({ caps, value, onChange, label }: { caps: Capacity[]; value: string; onChange: (v: string) => void; label: string }) {
  if (caps.length <= 1) return null;
  return (
    <Select aria-label={label} className="max-w-xs" value={value} onChange={(e) => onChange(e.target.value)}>
      {caps.map((c) => (
        <option key={c.onBehalfOf ?? "self"} value={c.onBehalfOf ?? ""}>
          {c.onBehalfOf ? `Atas nama ${c.name}` : `Diri sendiri (${c.name})`}
        </option>
      ))}
    </Select>
  );
}
const defaultCap = (caps: Capacity[]) => (caps.some((c) => c.onBehalfOf === null) ? "" : (caps[0]?.onBehalfOf ?? ""));

function RequisitionDetail({ id, onClose, onChanged }: { id: string; onClose: () => void; onChanged: () => void }) {
  const d = useQuery<Detail>(`/requisitions/${id}`);
  const toast = useToast();
  const [err, setErr] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  const [note, setNote] = useState("");
  const [cap, setCap] = useState<string | null>(null);
  const [amendOpen, setAmendOpen] = useState(false);
  const [amend, setAmend] = useState({ headcountTo: "", reason: "" });
  const reload = () => {
    d.reload();
    onChanged();
  };
  const run = async (path: string, body: unknown, ok: string) => {
    setBusy(true);
    setErr(null);
    try {
      await post(path, body);
      toast("success", ok);
      setNote("");
      setAmendOpen(false);
      setAmend({ headcountTo: "", reason: "" });
      reload();
    } catch (e) {
      setErr(e as ApiError);
    } finally {
      setBusy(false);
    }
  };
  const r = d.data?.requisition;
  const title = r ? `Rincian ${r.number}` : "Rincian PTK";
  return (
    <Dialog open onOpenChange={(o) => (o ? null : onClose())} title={title}>
      <PageState loading={d.loading} error={d.error} onRetry={d.reload}>
        {r && d.data ? (
          <div className="flex flex-col gap-4">
            {err ? <Alert tone="danger">{errText(err)}</Alert> : null}
            <div>
              <p className="font-semibold">
                {r.title} · {r.headcount} orang
              </p>
              <p className="text-sm text-ink-2">
                {statusText(r)} · {hubunganKerja[r.employmentType] ?? r.employmentType}
                {r.contractMonths ? ` ${r.contractMonths} bulan` : ""}
              </p>
            </div>
            <section aria-label="Job description">
              <h3 className="text-[15px] font-semibold">Job description</h3>
              <p className="whitespace-pre-line text-[15px]">{r.jobDescription || "Belum diisi (PTK lama)."}</p>
            </section>
            <section aria-label="Kualifikasi">
              <h3 className="text-[15px] font-semibold">Kualifikasi</h3>
              <p className="whitespace-pre-line text-[15px]">{r.qualifications || "Belum diisi (PTK lama)."}</p>
            </section>
            {r.status === "submitted" && d.data.capacities.length > 0 ? (
              <section aria-label="Keputusan PTK" className="border-t border-line pt-3">
                <h3 className="text-[15px] font-semibold">{d.data.stageName}</h3>
                <div className="mt-2 flex flex-wrap items-center gap-2">
                  <CapacitySelect caps={d.data.capacities} value={cap ?? defaultCap(d.data.capacities)} onChange={setCap} label="Memutus PTK sebagai" />
                  <Input aria-label="Catatan keputusan PTK" className="max-w-xs" value={note} onChange={(e) => setNote(e.target.value)} placeholder="Catatan keputusan" />
                  <Button size="sm" variant="primary" busy={busy} onClick={() => run(`/requisitions/${r.id}/approve`, { version: r.version, note, onBehalfOf: (cap ?? defaultCap(d.data!.capacities)) || null }, "Keputusan PTK disimpan.")}>
                    Setujui level {r.approvalLevel}
                  </Button>
                  <Button size="sm" busy={busy} onClick={() => run(`/requisitions/${r.id}/reject`, { version: r.version, note, onBehalfOf: (cap ?? defaultCap(d.data!.capacities)) || null }, "PTK ditolak.")}>
                    Tolak
                  </Button>
                </div>
              </section>
            ) : null}
            <section aria-label="Jejak persetujuan" className="border-t border-line pt-3">
              <h3 className="text-[15px] font-semibold">Jejak persetujuan</h3>
              {d.data.approvals.length === 0 ? (
                <p className="text-sm text-ink-2">Belum ada keputusan.</p>
              ) : (
                <ol className="mt-1 flex flex-col gap-1 text-sm">
                  {d.data.approvals.map((a, i) => (
                    <li key={i}>
                      {a.amendmentId ? "Amandemen · " : ""}Level {a.level} ({a.levelName}) {a.decision === "approved" ? "menyetujui" : "menolak"}: {a.decidedByName}
                      {a.onBehalfOfName ? ` atas nama ${a.onBehalfOfName}` : ""} · {fmtDateTime(a.createdAt)}
                      {a.note ? ` · ${a.note}` : ""}
                    </li>
                  ))}
                </ol>
              )}
            </section>
            <section aria-label="Amandemen" className="border-t border-line pt-3">
              <h3 className="text-[15px] font-semibold">Tambahan kebutuhan (amandemen)</h3>
              <p className="text-sm text-ink-2">Kuota lowongan tidak boleh melebihi kebutuhan yang disetujui; tambah kebutuhan lewat amandemen yang disetujui ulang.</p>
              {d.data.amendments.map((m) => (
                <AmendmentRow key={m.id} m={m} busy={busy} run={run} />
              ))}
              {d.data.canAmend && !amendOpen ? (
                <Button size="sm" className="mt-2" onClick={() => setAmendOpen(true)}>
                  Ajukan tambahan kebutuhan
                </Button>
              ) : null}
              {amendOpen ? (
                <div className="mt-2 flex flex-col gap-2">
                  <Field label="Kebutuhan baru (orang)" required error={err?.fieldErrors.headcountTo}>
                    {({ id: fid, invalid }) => <Input id={fid} invalid={invalid} inputMode="numeric" value={amend.headcountTo} onChange={(e) => setAmend({ ...amend, headcountTo: e.target.value })} />}
                  </Field>
                  <Field label="Alasan tambahan" required hint="10 sampai 2000 karakter." error={err?.fieldErrors.reason}>
                    {({ id: fid, invalid }) => <Textarea id={fid} invalid={invalid} maxLength={2000} value={amend.reason} onChange={(e) => setAmend({ ...amend, reason: e.target.value })} />}
                  </Field>
                  <div className="flex justify-end gap-2">
                    <Button size="sm" onClick={() => setAmendOpen(false)}>
                      Batal
                    </Button>
                    <Button size="sm" variant="primary" busy={busy} onClick={() => run(`/requisitions/${r.id}/amendments`, { headcountTo: Number(amend.headcountTo), reason: amend.reason }, "Amandemen diajukan untuk persetujuan.")}>
                      Kirim amandemen
                    </Button>
                  </div>
                </div>
              ) : null}
            </section>
            <div className="flex justify-end">
              <Button onClick={onClose}>Tutup</Button>
            </div>
          </div>
        ) : null}
      </PageState>
    </Dialog>
  );
}

const amendStatus: Record<string, string> = { approved: "Disetujui", rejected: "Ditolak", cancelled: "Dibatalkan" };

function AmendmentRow({ m, busy, run }: { m: Amendment; busy: boolean; run: (path: string, body: unknown, ok: string) => void }) {
  const [note, setNote] = useState("");
  const [cap, setCap] = useState(defaultCap(m.capacities));
  const label = `${m.headcountFrom} menjadi ${m.headcountTo} orang`;
  return (
    <div className="mt-2 rounded-md border border-line p-3">
      <p className="text-[15px] font-semibold">
        {label} ·{" "}
        {m.status === "submitted" ? statusText({ status: "submitted", approvalLevel: m.approvalLevel, approvalLevels: m.approvalLevels }) : amendStatus[m.status]}
      </p>
      <p className="text-sm text-ink-2">
        {m.requestedByName} · {fmtDateTime(m.createdAt)} · {m.reason}
      </p>
      {m.status === "submitted" ? (
        <div className="mt-2 flex flex-wrap items-center gap-2">
          {m.capacities.length > 0 ? (
            <>
              <CapacitySelect caps={m.capacities} value={cap} onChange={setCap} label={`Memutus amandemen ${label} sebagai`} />
              <Input aria-label={`Catatan keputusan amandemen ${label}`} className="max-w-xs" value={note} onChange={(e) => setNote(e.target.value)} placeholder="Catatan keputusan" />
              <Button size="sm" variant="primary" busy={busy} onClick={() => run(`/requisition-amendments/${m.id}/approve`, { version: m.version, note, onBehalfOf: cap || null }, "Keputusan amandemen disimpan.")}>
                Setujui amandemen
              </Button>
              <Button size="sm" busy={busy} onClick={() => run(`/requisition-amendments/${m.id}/reject`, { version: m.version, note, onBehalfOf: cap || null }, "Amandemen ditolak.")}>
                Tolak amandemen
              </Button>
            </>
          ) : null}
          {m.canCancel ? (
            <Button size="sm" busy={busy} onClick={() => run(`/requisition-amendments/${m.id}/cancel`, { version: m.version }, "Amandemen dibatalkan.")}>
              Batalkan amandemen
            </Button>
          ) : null}
        </div>
      ) : null}
    </div>
  );
}
