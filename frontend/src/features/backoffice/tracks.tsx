import { useState } from "react";
import { ApiError, post, put, type Schemas } from "../../lib/api";
import { minEducationLabel } from "../../lib/format";
import { invalidateTracks } from "../../lib/tracks";
import { useQuery } from "../../lib/useQuery";
import { Alert, Badge, Button, Dialog, Field, Input, PageHeader, PageState, Select, Textarea, useToast } from "../../ui";

// Master track rekrutmen (Pekerjaan 2-9). Kode tidak dapat diubah dan track tidak dapat dihapus; nonaktif menutup
// pilihan untuk data baru tanpa mengubah PTK, lowongan, atau lamaran yang sudah ada.
type Track = Schemas["TrackAdmin"];

type Form = {
  code: string;
  name: string;
  programLabel: string;
  description: string;
  minEducation: string;
  requiresTrackWorkflow: boolean;
  sortOrder: string;
  active: boolean;
};

const emptyForm: Form = { code: "", name: "", programLabel: "", description: "", minEducation: "", requiresTrackWorkflow: false, sortOrder: "100", active: true };

export function TracksPage() {
  const q = useQuery<{ items: Track[] }>("/admin/tracks");
  const toast = useToast();
  const [edit, setEdit] = useState<Track | null>(null);
  const [open, setOpen] = useState(false);
  const [form, setForm] = useState<Form>(emptyForm);
  const [err, setErr] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  const fe = err?.fieldErrors ?? {};

  const start = (t: Track | null) => {
    setErr(null);
    setEdit(t);
    setForm(
      t
        ? { code: t.code, name: t.name, programLabel: t.programLabel, description: t.description, minEducation: t.minEducation ?? "", requiresTrackWorkflow: t.requiresTrackWorkflow, sortOrder: String(t.sortOrder), active: t.active }
        : emptyForm,
    );
    setOpen(true);
  };

  const save = async () => {
    setBusy(true);
    setErr(null);
    const body = { ...form, minEducation: form.minEducation || null, sortOrder: Number(form.sortOrder) };
    try {
      if (edit) await put(`/admin/tracks/${edit.code}`, { ...body, expectedVersion: edit.version });
      else await post("/admin/tracks", body);
      toast("success", edit ? `Track ${form.name} disimpan.` : `Track ${form.name} ditambahkan.`);
      setOpen(false);
      invalidateTracks();
      q.reload();
    } catch (e) {
      setErr(e as ApiError);
    } finally {
      setBusy(false);
    }
  };

  const off = edit && edit.active && !form.active;
  return (
    <div className="max-w-5xl">
      <PageHeader
        title="Track rekrutmen"
        subtitle="Jalur rekrutmen yang dipilih saat membuat PTK, lowongan, pengumuman, dan template. Setiap track punya pengaturan cooldown histori dan interpretasi AI sendiri di halaman Pengaturan."
        actions={
          <Button variant="primary" onClick={() => start(null)}>
            Tambah track
          </Button>
        }
      />
      <PageState loading={q.loading} error={q.error} onRetry={q.reload} empty={q.data?.items.length === 0} emptyText="Belum ada track.">
        <ul className="divide-y divide-line border-y border-line">
          {q.data?.items.map((t) => (
            <li key={t.code} className="flex flex-wrap items-center justify-between gap-3 py-4">
              <div className="min-w-0">
                <p className="text-[17px] font-semibold">
                  {t.name} <span className="text-sm font-normal text-ink-2">({t.code})</span>{" "}
                  <Badge status={t.active ? "active" : "closed"}>{t.active ? "Aktif" : "Nonaktif"}</Badge>
                </p>
                <p className="text-sm text-ink-2">
                  Program di dokumen offer: {t.programLabel}
                  {t.minEducation ? ` · pendidikan minimal ${minEducationLabel[t.minEducation]}` : " · tanpa syarat pendidikan"}
                  {t.requiresTrackWorkflow ? " · wajib workflow khusus track" : ""} · urutan {t.sortOrder}
                </p>
                <p className="text-sm text-ink-2">
                  Dipakai {t.usage.requisitions} PTK, {t.usage.jobs} lowongan ({t.usage.publishedJobs} tayang), {t.usage.workflows} workflow khusus
                </p>
              </div>
              <Button size="sm" onClick={() => start(t)}>
                Ubah
              </Button>
            </li>
          ))}
        </ul>
      </PageState>
      <Dialog open={open} onOpenChange={(o) => !o && setOpen(false)} title={edit ? `Ubah track ${edit.code}` : "Tambah track"}>
        {err && Object.keys(fe).length === 0 ? <Alert tone="danger">{err.message}</Alert> : null}
        <div className="flex flex-col gap-3">
          {edit ? null : (
            <Field label="Kode" required error={fe.code} hint="Huruf besar, angka, atau garis bawah, diawali huruf. Tidak dapat diubah sesudah disimpan.">
              {({ id, invalid, describedBy }) => (
                <Input id={id} invalid={invalid} aria-describedby={describedBy} value={form.code} onChange={(e) => setForm({ ...form, code: e.target.value.toUpperCase() })} />
              )}
            </Field>
          )}
          <Field label="Nama" required error={fe.name}>
            {({ id, invalid }) => <Input id={id} invalid={invalid} value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} />}
          </Field>
          <Field label="Label program di dokumen offer" required error={fe.programLabel} hint="Mengisi placeholder {{program}}.">
            {({ id, invalid, describedBy }) => <Input id={id} invalid={invalid} aria-describedby={describedBy} value={form.programLabel} onChange={(e) => setForm({ ...form, programLabel: e.target.value })} />}
          </Field>
          <Field label="Keterangan" error={fe.description}>
            {({ id, invalid }) => <Textarea id={id} invalid={invalid} value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })} />}
          </Field>
          <Field label="Pendidikan minimal lowongan" error={fe.minEducation} hint="Lowongan baru track ini wajib mensyaratkan jenjang ini atau lebih tinggi.">
            {({ id, invalid, describedBy }) => (
              <Select id={id} invalid={invalid} aria-describedby={describedBy} value={form.minEducation} onChange={(e) => setForm({ ...form, minEducation: e.target.value })}>
                <option value="">Tanpa syarat</option>
                {Object.entries(minEducationLabel).map(([k, v]) => (
                  <option key={k} value={k}>
                    {v}
                  </option>
                ))}
              </Select>
            )}
          </Field>
          <Field label="Urutan tampil" required error={fe.sortOrder} hint="0 sampai 9999, kecil tampil lebih dulu.">
            {({ id, invalid, describedBy }) => <Input id={id} invalid={invalid} aria-describedby={describedBy} inputMode="numeric" value={form.sortOrder} onChange={(e) => setForm({ ...form, sortOrder: e.target.value })} />}
          </Field>
          <label className="flex min-h-11 items-center gap-3">
            <input type="checkbox" className="h-5 w-5" checked={form.requiresTrackWorkflow} onChange={(e) => setForm({ ...form, requiresTrackWorkflow: e.target.checked })} />
            Lowongan wajib memakai workflow khusus track ini
          </label>
          {fe.requiresTrackWorkflow ? <Alert tone="danger">{fe.requiresTrackWorkflow}</Alert> : null}
          {edit ? (
            <label className="flex min-h-11 items-center gap-3">
              <input type="checkbox" className="h-5 w-5" checked={form.active} onChange={(e) => setForm({ ...form, active: e.target.checked })} />
              Aktif (dapat dipilih untuk PTK dan lowongan baru)
            </label>
          ) : null}
          {off ? (
            <Alert tone="warning" title="Track akan dinonaktifkan">
              Data lama tetap ada. {edit.usage.publishedJobs} lowongan tayang tetap berjalan; draft lowongan track ini tidak dapat diterbitkan.
            </Alert>
          ) : null}
        </div>
        <div className="mt-4 flex justify-end gap-2">
          <Button onClick={() => setOpen(false)}>Batal</Button>
          <Button variant="primary" disabled={busy} onClick={save}>
            Simpan
          </Button>
        </div>
      </Dialog>
    </div>
  );
}
