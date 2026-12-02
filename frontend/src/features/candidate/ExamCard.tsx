import qrcode from "qrcode-generator";
import { type Schemas } from "../../lib/api";
import { fmtDateTime } from "../../lib/format";
import { useQuery } from "../../lib/useQuery";
import { Alert, Badge } from "../../ui";

/** Gambar QR dari kode kartu (dibuat di perangkat; kode tidak dikirim ke layanan luar). */
export function qrDataUrl(text: string): string {
  const qr = qrcode(0, "M");
  qr.addData(text);
  qr.make();
  return qr.createDataURL(6, 4);
}

/** Kartu peserta: QR + kode ketik untuk dipindai atau dibacakan ke pengawas. Bukan pengganti PIN sesi. */
export function ExamCardPanel({ invitationId }: { invitationId: string }) {
  const q = useQuery<Schemas["ExamCard"]>(`/exam-invitations/${invitationId}/card`);
  if (q.error) return <Alert tone="danger">{q.error.message}</Alert>;
  if (!q.data) return <p className="mt-3 text-sm text-ink-2">Memuat kartu peserta...</p>;
  const c = q.data;
  return (
    <section className="mt-3 flex max-w-sm flex-col items-center gap-2 rounded-md border border-line p-4 text-center" aria-label="Kartu peserta">
      <img src={qrDataUrl(c.code)} alt={`Kode QR kartu peserta ${c.code}`} width={192} height={192} className="h-48 w-48" />
      <p className="font-mono text-[22px] font-semibold tracking-wider" aria-label="Kode kartu">
        {c.code}
      </p>
      <p className="text-sm text-ink-2">
        {c.scheduleName} · {fmtDateTime(c.opensAt)}
      </p>
      {c.attendedAt ? <Badge status="active">Hadir {fmtDateTime(c.attendedAt)}</Badge> : <p className="text-sm">Tunjukkan QR ini kepada pengawas ujian untuk dicatat hadir.</p>}
    </section>
  );
}
