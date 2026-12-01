import { useState } from "react";
import { ApiError, get, post, put, type Schemas } from "../../lib/api";
import { fmtDate, fmtDateTime } from "../../lib/format";
import { useQuery } from "../../lib/useQuery";
import { Alert, Badge, Button, Dialog, Field, Input, PageHeader, PageState, Select, Textarea, useToast } from "../../ui";

// MCU (pekerjaan 2-5, BRD tahap 4 dan 7): rujukan + surat untuk kandidat, hasil berupa status kelayakan dan ringkasan
// pembatasan (tanpa diagnosis). Rincian hasil hanya untuk mcu.read/mcu.manage dan setiap pembukaannya diaudit server.

type Summary = Schemas["McuSummary"];
type Referral = Schemas["McuReferral"];
type Clinic = Schemas["McuClinic"];

export const fitLabel: Record<string, string> = { fit: "Fit", fit_restricted: "Fit dengan pembatasan", unfit: "Tidak fit" };
const statusLabel: Record<string, string> = { scheduled: "Terjadwal", completed: "Hasil tercatat", cancelled: "Dibatalkan" };
const kindLabel: Record<string, string> = { awal: "MCU awal", ulang: "MCU ulang" };

const deviceZone = () => Intl.DateTimeFormat().resolvedOptions().timeZone || "Asia/Jakarta";
const todayISO = () => new Date(Date.now() - new Date().getTimezoneOffset() * 60_000).toISOString().slice(0, 10);
const errText = (e: ApiError | null) => (e ? (Object.values(e.fieldErrors)[0] ?? e.message) : "");

/** Bagian MCU di detail lamaran staf. */
export function McuSection({ applicationId, summary, onChanged }: { applicationId: string; summary: Summary; onChanged: () => void }) {
  const [scheduleOpen, setScheduleOpen] = useState(false);
  const [detail, setDetail] = useState<{ items: Referral[]; canManage: boolean } | null>(null);
  const [err, setErr] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  if (!summary.atStage && summary.scheduled + summary.completed === 0 && !summary.canManage) return null;

  const loadDetail = async () => {
    setBusy(true);
    setErr(null);
    try {
      setDetail(await get<{ items: Referral[]; canManage: boolean }>(`/applications/${applicationId}/mcu`));
    } catch (e) {
      setErr(e as ApiError);
    } finally {
      setBusy(false);
    }
  };
  const changed = () => {
    onChanged();
    if (detail) void loadDetail();
  };
  const status =
    summary.scheduled > 0
      ? `Dijadwalkan ${fmtDateTime(summary.nextAt)}`
      : summary.completed > 0
        ? summary.canRead
          ? "Hasil tercatat"
          : "Hasil tercatat (akses terbatas untuk HR)"
        : "Belum dijadwalkan";
  return (
    <section aria-label="MCU" className="mt-6 border-t border-line pt-4">
      <div className="flex flex-wrap items-center gap-2">
        <h3 className="font-semibold">MCU</h3>
        <Badge status={summary.gateOk ? "success" : summary.atStage ? "pending" : "draft"}>{summary.gateOk ? "Syarat MCU terpenuhi" : status}</Badge>
      </div>
      {summary.atStage && !summary.gateOk ? (
        <p className="mt-1 text-sm text-ink-2">Lamaran berada di tahap MCU: dapat dilanjutkan setelah ada hasil fit atau fit dengan pembatasan yang masih berlaku. Hasil tidak fit tidak menolak otomatis.</p>
      ) : null}
      {err ? <Alert tone="danger">{errText(err)}</Alert> : null}
      <div className="mt-2 flex flex-wrap gap-2">
        {summary.canManage && summary.scheduled === 0 ? (
          <Button size="sm" onClick={() => setScheduleOpen(true)}>
            Buat rujukan MCU
          </Button>
        ) : null}
        {summary.canRead && summary.scheduled + summary.completed > 0 && !detail ? (
          <Button size="sm" busy={busy} onClick={loadDetail}>
            Lihat rincian MCU
          </Button>
        ) : null}
      </div>
      {detail ? (
        <div className="mt-3">
          <p className="mb-2 text-sm text-ink-2">Data kesehatan: akses ini tercatat di audit. Jangan menyalin isinya ke catatan lain.</p>
          <ul className="flex flex-col gap-3">
            {detail.items.map((r) => (
              <ReferralItem key={r.id} r={r} canManage={detail.canManage} onChanged={changed} />
            ))}
          </ul>
        </div>
      ) : null}
      {scheduleOpen ? <ScheduleDialog applicationId={applicationId} onClose={() => setScheduleOpen(false)} onSaved={changed} /> : null}
    </section>
  );
}

function ScheduleDialog({ applicationId, onClose, onSaved }: { applicationId: string; onClose: () => void; onSaved: () => void }) {
  const clinics = useQuery<{ items: Clinic[] }>("/mcu/clinics");
  const toast = useToast();
  const [f, setF] = useState({ clinicId: "", kind: "awal", when: "", validUntil: "", instructions: "" });
  const [custom, setCustom] = useState(false);
  const [err, setErr] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  const clinic = clinics.data?.items.find((c) => c.id === f.clinicId);
  const save = async () => {
    setBusy(true);
    setErr(null);
    try {
      await post(`/applications/${applicationId}/mcu`, {
        clinicId: f.clinicId,
        kind: f.kind,
        scheduledAt: f.when ? new Date(f.when).toISOString() : null,
        timezone: deviceZone(),
        referralValidUntil: f.validUntil,
        instructions: custom ? f.instructions : null,
      });
      toast("success", "Rujukan MCU dibuat; kandidat menerima email dan surat rujukan.");
      onSaved();
      onClose();
    } catch (e) {
      setErr(e as ApiError);
    } finally {
      setBusy(false);
    }
  };
  const fe = err?.fieldErrors ?? {};
  return (
    <Dialog open onOpenChange={(o) => (o ? null : onClose())} title="Buat rujukan MCU" description="Kandidat menerima email dan surat rujukan yang dapat dicetak di halaman lamarannya.">
      {err && Object.keys(fe).length === 0 ? <Alert tone="danger">{err.message}</Alert> : null}
      <div className="flex flex-col gap-3">
        <Field label="Klinik" required error={fe.clinicId}>
          {({ id, invalid }) => (
            <Select id={id} invalid={invalid} value={f.clinicId} onChange={(e) => setF({ ...f, clinicId: e.target.value })}>
              <option value="">Pilih klinik</option>
              {clinics.data?.items.map((c) => (
                <option key={c.id} value={c.id}>
                  {c.name} ({c.city})
                </option>
              ))}
            </Select>
          )}
        </Field>
        <Field label="Jenis rujukan" required error={fe.kind}>
          {({ id }) => (
            <Select id={id} value={f.kind} onChange={(e) => setF({ ...f, kind: e.target.value })}>
              <option value="awal">MCU awal</option>
              <option value="ulang">MCU ulang</option>
            </Select>
          )}
        </Field>
        <Field label="Jadwal MCU" required hint={`Zona waktu ${deviceZone()}.`} error={fe.scheduledAt ?? fe.timezone}>
          {({ id, invalid }) => <Input id={id} invalid={invalid} type="datetime-local" value={f.when} onChange={(e) => setF({ ...f, when: e.target.value })} />}
        </Field>
        <Field label="Rujukan berlaku sampai" required hint="Paling lama 90 hari sejak jadwal." error={fe.referralValidUntil}>
          {({ id, invalid }) => <Input id={id} invalid={invalid} type="date" value={f.validUntil} onChange={(e) => setF({ ...f, validUntil: e.target.value })} />}
        </Field>
        <label className="flex items-center gap-2 text-[15px]">
          <input type="checkbox" className="h-5 w-5" checked={custom} onChange={(e) => setCustom(e.target.checked)} />
          Ganti instruksi bawaan klinik
        </label>
        {custom ? (
          <Field label="Instruksi untuk kandidat" error={fe.instructions}>
            {({ id, invalid }) => <Textarea id={id} invalid={invalid} maxLength={2000} value={f.instructions} onChange={(e) => setF({ ...f, instructions: e.target.value })} />}
          </Field>
        ) : clinic?.instructions ? (
          <p className="text-sm text-ink-2">Instruksi bawaan: {clinic.instructions}</p>
        ) : null}
      </div>
      <div className="mt-4 flex justify-end gap-2">
        <Button onClick={onClose}>Batal</Button>
        <Button variant="primary" busy={busy} onClick={save}>
          Buat rujukan
        </Button>
      </div>
    </Dialog>
  );
}

function ReferralItem({ r, canManage, onChanged }: { r: Referral; canManage: boolean; onChanged: () => void }) {
  const [mode, setMode] = useState<"result" | "cancel" | null>(null);
  return (
    <li className="rounded-md border border-line p-3">
      <p className="font-semibold">
        {kindLabel[r.kind]} · {r.clinicName} · {statusLabel[r.status]}
      </p>
      <p className="text-sm text-ink-2">
        {fmtDateTime(r.scheduledAt)} · rujukan berlaku s.d. {fmtDate(r.referralValidUntil)}
        {r.status === "cancelled" ? ` · dibatalkan: ${r.cancelReason}` : ""}
      </p>
      {r.status === "completed" ? (
        <p className="mt-1 text-[15px]">
          <span className="font-semibold">{r.fitStatus ? fitLabel[r.fitStatus] : ""}</span>
          {r.restrictionSummary ? ` · pembatasan: ${r.restrictionSummary}` : ""} · diperiksa {fmtDate(r.examinedOn)}
          {r.resultValidUntil ? ` · berlaku s.d. ${fmtDate(r.resultValidUntil)}` : ""} · surat {r.authorizedRef}
        </p>
      ) : null}
      {r.status === "scheduled" && canManage ? (
        <div className="mt-2 flex flex-wrap gap-2">
          <Button size="sm" variant="primary" onClick={() => setMode("result")}>
            Catat hasil
          </Button>
          <Button size="sm" onClick={() => setMode("cancel")}>
            Batalkan rujukan
          </Button>
        </div>
      ) : null}
      {mode === "result" ? <ResultDialog r={r} onClose={() => setMode(null)} onSaved={onChanged} /> : null}
      {mode === "cancel" ? <CancelDialog r={r} onClose={() => setMode(null)} onSaved={onChanged} /> : null}
    </li>
  );
}

function ResultDialog({ r, onClose, onSaved }: { r: Referral; onClose: () => void; onSaved: () => void }) {
  const toast = useToast();
  const [f, setF] = useState({ fitStatus: "", restrictionSummary: "", examinedOn: todayISO(), resultValidUntil: "", authorizedRef: "" });
  const [err, setErr] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  const save = async () => {
    setBusy(true);
    setErr(null);
    try {
      await post(`/mcu/${r.id}/result`, { ...f, version: r.version });
      toast("success", "Hasil MCU tercatat.");
      onSaved();
      onClose();
    } catch (e) {
      setErr(e as ApiError);
    } finally {
      setBusy(false);
    }
  };
  const fe = err?.fieldErrors ?? {};
  return (
    <Dialog open onOpenChange={(o) => (o ? null : onClose())} title="Catat hasil MCU" description="Simpan status kelayakan kerja dan pembatasan saja, tanpa diagnosis atau hasil laboratorium.">
      {err && Object.keys(fe).length === 0 ? <Alert tone="danger">{err.message}</Alert> : null}
      <div className="flex flex-col gap-3">
        <Field label="Status kelayakan" required error={fe.fitStatus}>
          {({ id, invalid }) => (
            <Select id={id} invalid={invalid} value={f.fitStatus} onChange={(e) => setF({ ...f, fitStatus: e.target.value, restrictionSummary: e.target.value === "fit" ? "" : f.restrictionSummary })}>
              <option value="">Pilih status</option>
              {Object.entries(fitLabel).map(([k, v]) => (
                <option key={k} value={k}>
                  {v}
                </option>
              ))}
            </Select>
          )}
        </Field>
        {f.fitStatus && f.fitStatus !== "fit" ? (
          <Field label="Ringkasan pembatasan" required={f.fitStatus === "fit_restricted"} hint="Contoh: tidak bekerja di ketinggian. Jangan menulis diagnosis. Maksimal 500 karakter." error={fe.restrictionSummary}>
            {({ id, invalid }) => <Textarea id={id} invalid={invalid} maxLength={500} value={f.restrictionSummary} onChange={(e) => setF({ ...f, restrictionSummary: e.target.value })} />}
          </Field>
        ) : null}
        <Field label="Tanggal pemeriksaan" required error={fe.examinedOn}>
          {({ id, invalid }) => <Input id={id} invalid={invalid} type="date" value={f.examinedOn} onChange={(e) => setF({ ...f, examinedOn: e.target.value })} />}
        </Field>
        <Field label="Hasil berlaku sampai (opsional)" error={fe.resultValidUntil}>
          {({ id, invalid }) => <Input id={id} invalid={invalid} type="date" value={f.resultValidUntil} onChange={(e) => setF({ ...f, resultValidUntil: e.target.value })} />}
        </Field>
        <Field label="Nomor surat hasil dari klinik" required error={fe.authorizedRef}>
          {({ id, invalid }) => <Input id={id} invalid={invalid} maxLength={100} value={f.authorizedRef} onChange={(e) => setF({ ...f, authorizedRef: e.target.value })} />}
        </Field>
      </div>
      <div className="mt-4 flex justify-end gap-2">
        <Button onClick={onClose}>Batal</Button>
        <Button variant="primary" busy={busy} onClick={save}>
          Simpan hasil
        </Button>
      </div>
    </Dialog>
  );
}

function CancelDialog({ r, onClose, onSaved }: { r: Referral; onClose: () => void; onSaved: () => void }) {
  const toast = useToast();
  const [reason, setReason] = useState("");
  const [err, setErr] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  const save = async () => {
    setBusy(true);
    setErr(null);
    try {
      await post(`/mcu/${r.id}/cancel`, { reason, version: r.version });
      toast("success", "Rujukan MCU dibatalkan; kandidat diberi tahu.");
      onSaved();
      onClose();
    } catch (e) {
      setErr(e as ApiError);
    } finally {
      setBusy(false);
    }
  };
  return (
    <Dialog open onOpenChange={(o) => (o ? null : onClose())} title="Batalkan rujukan MCU">
      <Field label="Alasan pembatalan" required hint="5 sampai 500 karakter." error={err?.fieldErrors.reason}>
        {({ id, invalid }) => <Textarea id={id} invalid={invalid} maxLength={500} value={reason} onChange={(e) => setReason(e.target.value)} />}
      </Field>
      {err && !err.fieldErrors.reason ? <Alert tone="danger">{errText(err)}</Alert> : null}
      <div className="mt-4 flex justify-end gap-2">
        <Button onClick={onClose}>Kembali</Button>
        <Button variant="danger" busy={busy} onClick={save}>
          Batalkan rujukan
        </Button>
      </div>
    </Dialog>
  );
}

// ---- Klinik MCU (master data)

const emptyClinic = { name: "", address: "", city: "", phone: "", instructions: "", active: true, expectedVersion: 0 };

export function McuClinicsPage() {
  const q = useQuery<{ items: Clinic[] }>("/mcu/clinics?all=true");
  const toast = useToast();
  const [edit, setEdit] = useState<{ id: string | null; f: typeof emptyClinic } | null>(null);
  const [err, setErr] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  const save = async () => {
    if (!edit) return;
    setBusy(true);
    setErr(null);
    try {
      if (edit.id) await put(`/mcu/clinics/${edit.id}`, edit.f);
      else await post("/mcu/clinics", edit.f);
      toast("success", "Klinik disimpan.");
      setEdit(null);
      q.reload();
    } catch (e) {
      setErr(e as ApiError);
    } finally {
      setBusy(false);
    }
  };
  const fe = err?.fieldErrors ?? {};
  const set = (k: keyof typeof emptyClinic, v: string | boolean) => edit && setEdit({ ...edit, f: { ...edit.f, [k]: v } });
  return (
    <div className="max-w-4xl">
      <PageHeader
        title="Klinik MCU"
        subtitle="Klinik rujukan pemeriksaan kesehatan. Klinik dinonaktifkan, bukan dihapus, agar surat rujukan lama tetap utuh."
        actions={
          <Button variant="primary" onClick={() => { setErr(null); setEdit({ id: null, f: emptyClinic }); }}>
            Tambah klinik
          </Button>
        }
      />
      <PageState loading={q.loading} error={q.error} onRetry={q.reload} empty={q.data?.items.length === 0} emptyText="Belum ada klinik MCU.">
        <ul className="divide-y divide-line border-y border-line">
          {q.data?.items.map((c) => (
            <li key={c.id} className="flex flex-wrap items-center justify-between gap-3 py-4">
              <div>
                <p className="font-semibold">{c.name}</p>
                <p className="text-sm text-ink-2">
                  {c.address}, {c.city}
                  {c.phone ? ` · ${c.phone}` : ""}
                </p>
              </div>
              <div className="flex items-center gap-2">
                <Badge status={c.active ? "success" : "draft"}>{c.active ? "Aktif" : "Nonaktif"}</Badge>
                <Button
                  size="sm"
                  onClick={() => {
                    setErr(null);
                    setEdit({ id: c.id, f: { name: c.name, address: c.address, city: c.city, phone: c.phone, instructions: c.instructions, active: c.active, expectedVersion: c.version } });
                  }}
                >
                  Ubah {c.name}
                </Button>
              </div>
            </li>
          ))}
        </ul>
      </PageState>
      {edit ? (
        <Dialog open onOpenChange={(o) => (o ? null : setEdit(null))} title={edit.id ? "Ubah klinik" : "Tambah klinik"}>
          {err && Object.keys(fe).length === 0 ? <Alert tone="danger">{err.message}</Alert> : null}
          <div className="flex flex-col gap-3">
            <Field label="Nama klinik" required error={fe.name}>{({ id, invalid }) => <Input id={id} invalid={invalid} value={edit.f.name} onChange={(e) => set("name", e.target.value)} />}</Field>
            <Field label="Alamat" required error={fe.address}>{({ id, invalid }) => <Textarea id={id} invalid={invalid} value={edit.f.address} onChange={(e) => set("address", e.target.value)} />}</Field>
            <Field label="Kota" required error={fe.city}>{({ id, invalid }) => <Input id={id} invalid={invalid} value={edit.f.city} onChange={(e) => set("city", e.target.value)} />}</Field>
            <Field label="Telepon" error={fe.phone}>{({ id, invalid }) => <Input id={id} invalid={invalid} value={edit.f.phone} onChange={(e) => set("phone", e.target.value)} />}</Field>
            <Field label="Instruksi bawaan untuk kandidat" error={fe.instructions}>
              {({ id, invalid }) => <Textarea id={id} invalid={invalid} maxLength={2000} value={edit.f.instructions} onChange={(e) => set("instructions", e.target.value)} />}
            </Field>
            {edit.id ? (
              <label className="flex items-center gap-2 text-[15px]">
                <input type="checkbox" className="h-5 w-5" checked={edit.f.active} onChange={(e) => set("active", e.target.checked)} />
                Klinik aktif (dapat dipilih untuk rujukan baru)
              </label>
            ) : null}
          </div>
          <div className="mt-4 flex justify-end gap-2">
            <Button onClick={() => setEdit(null)}>Batal</Button>
            <Button variant="primary" busy={busy} onClick={save}>
              Simpan
            </Button>
          </div>
        </Dialog>
      ) : null}
    </div>
  );
}
