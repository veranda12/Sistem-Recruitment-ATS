import { useEffect, useState } from "react";
import { ApiError, put, type Schemas } from "../../lib/api";
import { fmtDateTime } from "../../lib/format";
import { useQuery } from "../../lib/useQuery";
import { Alert, Button, Dialog, Field, PageState, Textarea, useToast } from "../../ui";

// Ubah JD (deskripsi) dan kualifikasi lowongan, dengan riwayat versi untuk lowongan tayang (BRD 3.1, pekerjaan 2-4).

type Content = {
  description: string;
  requirements: string;
  version: number;
  status: "draft" | "published" | "closed";
  versions: Schemas["JobContentVersion"][];
};

const fieldLabel: Record<string, string> = { description: "Deskripsi (JD)", requirements: "Kualifikasi", quota: "Kuota" };

function changeText(v: Schemas["JobContentVersion"]) {
  return Object.entries(v.changes)
    .map(([k, c]) => (k === "quota" ? `Kuota ${String(c.from)} menjadi ${String(c.to)}` : `${fieldLabel[k] ?? k} diubah`))
    .join(", ");
}

export function JobContentDialog({ job, canEdit, onClose, onSaved }: { job: { id: string; title: string }; canEdit: boolean; onClose: () => void; onSaved: () => void }) {
  const q = useQuery<Content>(`/staff/jobs/${job.id}/content`);
  const toast = useToast();
  const [form, setForm] = useState({ description: "", requirements: "", reason: "" });
  const [err, setErr] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  useEffect(() => {
    if (q.data) setForm({ description: q.data.description, requirements: q.data.requirements, reason: "" });
  }, [q.data]);
  const published = q.data?.status === "published";
  const save = async () => {
    if (!q.data) return;
    setBusy(true);
    setErr(null);
    try {
      const out = await put<{ notified: number }>(`/staff/jobs/${job.id}/content`, { expectedVersion: q.data.version, ...form });
      toast("success", out.notified > 0 ? `Lowongan diperbarui; ${out.notified} pelamar aktif diberi tahu.` : "Lowongan diperbarui.");
      onSaved();
      q.reload();
    } catch (e) {
      setErr(e as ApiError);
    } finally {
      setBusy(false);
    }
  };
  const fe = err?.fieldErrors ?? {};
  const editable = canEdit && q.data?.status !== "closed";
  return (
    <Dialog open onOpenChange={(o) => (o ? null : onClose())} title="JD dan kualifikasi" description={job.title}>
      <PageState loading={q.loading} error={q.error} onRetry={q.reload}>
        {q.data ? (
          <div className="flex flex-col gap-3">
            {err && Object.keys(fe).length === 0 ? <Alert tone="danger">{err.message}</Alert> : null}
            {published ? (
              <Alert tone="info">Lowongan sudah tayang: perubahan dicatat sebagai versi baru dan pelamar yang masih berjalan menerima pemberitahuan.</Alert>
            ) : null}
            <Field label="Deskripsi (JD)" error={fe.description}>
              {({ id, invalid }) => <Textarea id={id} invalid={invalid} disabled={!editable} value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })} />}
            </Field>
            <Field label="Kualifikasi" error={fe.requirements}>
              {({ id, invalid }) => <Textarea id={id} invalid={invalid} disabled={!editable} value={form.requirements} onChange={(e) => setForm({ ...form, requirements: e.target.value })} />}
            </Field>
            {editable && published ? (
              <Field label="Alasan perubahan" required hint="10 sampai 2000 karakter; tercatat di riwayat versi." error={fe.reason}>
                {({ id, invalid }) => <Textarea id={id} invalid={invalid} maxLength={2000} value={form.reason} onChange={(e) => setForm({ ...form, reason: e.target.value })} />}
              </Field>
            ) : null}
            <section aria-label="Riwayat perubahan" className="border-t border-line pt-3">
              <h3 className="text-[15px] font-semibold">Riwayat perubahan</h3>
              {q.data.versions.length === 0 ? (
                <p className="text-sm text-ink-2">Belum ada perubahan setelah lowongan tayang.</p>
              ) : (
                <ol className="mt-1 flex flex-col gap-1 text-sm">
                  {q.data.versions.map((v) => (
                    <li key={`${v.kind}-${v.jobVersion}`}>
                      Versi {v.jobVersion} · {changeText(v)} · {v.changedByName} · {fmtDateTime(v.createdAt)}
                      {v.reason ? ` · ${v.reason}` : ""}
                      {v.notified > 0 ? ` · ${v.notified} pelamar diberi tahu` : ""}
                    </li>
                  ))}
                </ol>
              )}
            </section>
            <div className="flex justify-end gap-2">
              <Button onClick={onClose}>Tutup</Button>
              {editable ? (
                <Button variant="primary" busy={busy} onClick={save}>
                  Simpan perubahan
                </Button>
              ) : null}
            </div>
          </div>
        ) : null}
      </PageState>
    </Dialog>
  );
}
