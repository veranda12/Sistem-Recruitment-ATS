import { useState } from "react";
import { ApiError, post, type Schemas } from "../../lib/api";
import { fmtDateTime } from "../../lib/format";
import { useSession } from "../../lib/session";
import { useQuery } from "../../lib/useQuery";
import { Alert, Badge, Button, Dialog, Field, Input, Textarea, useToast } from "../../ui";

// Koreksi NIK berapproval empat mata (2-10b, BRD 4.1, K-06, UAT-16). basePath = /applications/:id/nik-corrections
// (scope lamaran) atau /candidates/:id/nik-corrections (scope organisasi, akun tanpa lamaran). Snapshot lamaran tidak
// berubah; NIK lengkap tidak pernah dikirim ke peramban.

type Correction = Schemas["NikCorrection"];

const statusText: Record<Correction["status"], string> = {
  pending: "Menunggu persetujuan",
  approved: "Disetujui",
  rejected: "Ditolak",
  cancelled: "Dibatalkan",
};
const statusBadge: Record<Correction["status"], string> = { pending: "draft", approved: "published", rejected: "rejected", cancelled: "withdrawn" };

export function NikCorrectionSection({ basePath, onChanged }: { basePath: string; onChanged?: () => void }) {
  const { session } = useSession();
  const perms = session?.permissions ?? [];
  if (!perms.includes("identity.correct") && !perms.includes("identity.correct_approve")) return null;
  return <NikCorrectionList basePath={basePath} onChanged={onChanged} />;
}

function NikCorrectionList({ basePath, onChanged }: { basePath: string; onChanged?: () => void }) {
  const toast = useToast();
  const q = useQuery<{ items: Correction[]; canRequest: boolean }>(basePath);
  const [open, setOpen] = useState(false);
  const [nik, setNik] = useState("");
  const [reason, setReason] = useState("");
  const [evidence, setEvidence] = useState("");
  const [err, setErr] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  if (q.error?.status === 403 || q.error?.status === 404 || !q.data) return null;
  const items = q.data.items;
  const pending = items.find((c) => c.status === "pending");

  const submit = async () => {
    setBusy(true);
    setErr(null);
    try {
      await post(basePath, { nik, reason, evidenceNote: evidence });
      toast("success", "Koreksi NIK diajukan dan menunggu persetujuan orang lain.");
      setOpen(false);
      q.reload();
      onChanged?.();
    } catch (x) {
      setErr(x as ApiError);
    } finally {
      setBusy(false);
    }
  };
  const cancel = async (c: Correction) => {
    try {
      await post(`/nik-corrections/${c.id}/cancel`, { expectedVersion: c.version });
      toast("success", "Koreksi NIK dibatalkan.");
      q.reload();
    } catch (x) {
      toast("danger", (x as ApiError).message);
    }
  };

  return (
    <section aria-label="Koreksi NIK" className="mt-6">
      <h3 className="mb-1 font-semibold">Koreksi NIK</h3>
      <p className="mb-2 text-sm text-ink-2">
        Untuk NIK yang salah ketik, setelah dokumen identitas asli diperiksa. Diputus orang lain di halaman Persetujuan. Data saat melamar tetap memakai NIK lama.
      </p>
      {items.length === 0 ? <p className="text-sm text-ink-2">Belum pernah dikoreksi.</p> : null}
      <ul className="text-[15px]">
        {items.map((c) => (
          <li key={c.id} className="border-b border-line py-2">
            <div className="flex flex-wrap items-center gap-2">
              <Badge status={statusBadge[c.status]}>{statusText[c.status]}</Badge>
              <span>
                {c.oldNikMasked} menjadi {c.newNikMasked}
              </span>
            </div>
            <p className="text-sm text-ink-2">
              Diajukan {c.requestedByName}, {fmtDateTime(c.createdAt)}
              {c.decidedByName ? ` · diputus ${c.decidedByName}, ${fmtDateTime(c.decidedAt)}` : ""}
            </p>
            <p className="text-sm">Alasan: {c.reason}</p>
            <p className="text-sm">Bukti: {c.evidenceNote}</p>
            {c.decisionNote ? <p className="text-sm">Catatan keputusan: {c.decisionNote}</p> : null}
            {c.status === "approved" && c.reconciliation.reviewsOpened ? (
              <p className="text-sm font-semibold">NIK baru cocok data eks-karyawan; {c.reconciliation.reviewsOpened} lamaran aktif masuk Need Review.</p>
            ) : null}
            {c.status === "pending" && q.data?.canRequest ? (
              <Button size="sm" className="mt-1" onClick={() => cancel(c)}>
                Batalkan koreksi
              </Button>
            ) : null}
          </li>
        ))}
      </ul>
      {q.data.canRequest && !pending ? (
        <Button
          className="mt-2"
          onClick={() => {
            setNik("");
            setReason("");
            setEvidence("");
            setErr(null);
            setOpen(true);
          }}
        >
          Ajukan koreksi NIK
        </Button>
      ) : null}
      <Dialog open={open} onOpenChange={setOpen} title="Ajukan koreksi NIK" description="NIK baru disimpan terenkripsi dan berlaku setelah disetujui orang lain. Kandidat menerima email pemberitahuan tanpa nilai NIK.">
        {err && !Object.keys(err.fieldErrors).length ? <Alert tone="danger">{err.message}</Alert> : null}
        <div className="flex flex-col gap-3">
          <Field label="NIK baru" required hint="16 digit sesuai KTP" error={err?.fieldErrors.nik}>
            {({ id, describedBy, invalid }) => (
              <Input id={id} aria-describedby={describedBy} invalid={invalid} inputMode="numeric" autoComplete="off" value={nik} onChange={(e) => setNik(e.target.value)} />
            )}
          </Field>
          <Field label="Alasan koreksi" required error={err?.fieldErrors.reason}>
            {({ id, describedBy, invalid }) => <Textarea id={id} aria-describedby={describedBy} invalid={invalid} value={reason} onChange={(e) => setReason(e.target.value)} />}
          </Field>
          <Field label="Dokumen yang diperiksa" required hint="Misalnya KTP asli dan Kartu Keluarga di meja verifikasi berkas." error={err?.fieldErrors.evidenceNote}>
            {({ id, describedBy, invalid }) => <Textarea id={id} aria-describedby={describedBy} invalid={invalid} value={evidence} onChange={(e) => setEvidence(e.target.value)} />}
          </Field>
        </div>
        <div className="mt-4 flex justify-end gap-2">
          <Button onClick={() => setOpen(false)}>Batal</Button>
          <Button variant="primary" busy={busy} onClick={submit}>
            Ajukan
          </Button>
        </div>
      </Dialog>
    </section>
  );
}
