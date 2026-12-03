import { useState } from "react";
import { ApiError, get, post, type Schemas } from "../../lib/api";
import { fmtDateTime } from "../../lib/format";
import { useQuery } from "../../lib/useQuery";
import { Alert, Badge, Button, Dialog, Field, Input, Select, useToast } from "../../ui";

// Pekerjaan 2-10 bagian c (BRD 2.5, K-02, K-09, UAT-11): status pengiriman email, status penyedia, kirim ulang.

type CandidateDelivery = Schemas["CandidateDelivery"];
type ProviderKind = Schemas["DeliveryEvent"]["kind"];

export const sendStatusLabel: Record<string, string> = { pending: "Menunggu", sent: "Terkirim", failed: "Gagal, akan dicoba lagi", ambiguous: "Perlu rekonsiliasi" };
export const providerLabel: Record<ProviderKind, string> = {
  delivered: "Diterima server penerima",
  deferred: "Tertunda di penyedia",
  bounced: "Ditolak (bounce)",
  complaint: "Ditandai spam",
};
const providerBadge: Record<ProviderKind, string> = { delivered: "published", deferred: "draft", bounced: "rejected", complaint: "rejected" };
const tokenTemplates = new Set(["verify_email", "password_reset"]);

export function ProviderStatus({ status, code }: { status: string | null; code: string | null }) {
  if (!status) return <span className="text-ink-2">Belum dilaporkan</span>;
  const k = status as ProviderKind;
  return (
    <Badge status={providerBadge[k] ?? "draft"}>
      {providerLabel[k] ?? status}
      {code ? ` (${code})` : ""}
    </Badge>
  );
}

/** Alasan tombol kirim ulang tidak tersedia; null = boleh. Server tetap memeriksa ulang. */
export function resendBlock(d: { channel: string; templateKey: string; status: string; providerStatus: string | null }): string | null {
  if (d.channel !== "email") return "WhatsApp tidak dikirim ulang dari sini";
  if (tokenTemplates.has(d.templateKey)) return "Tautan sekali pakai: kandidat memakai Kirim ulang verifikasi atau Lupa sandi";
  if (d.status === "pending") return "Masih diproses";
  if (d.providerStatus === "complaint") return "Penerima menandai spam: hubungi lewat kanal lain";
  return null;
}

/** Riwayat email kandidat di detail lamaran, dengan kirim ulang per email (deliveries.resend). */
export function CandidateDeliveriesSection({ applicationId }: { applicationId: string }) {
  const base = `/applications/${applicationId}/deliveries`;
  const q = useQuery<{ items: CandidateDelivery[]; templateNames: Record<string, string>; canResend: boolean }>(base);
  const toast = useToast();
  const [busy, setBusy] = useState<string | null>(null);
  if (!q.data) return null;
  const resend = async (d: CandidateDelivery) => {
    setBusy(d.id);
    try {
      await post(`${base}/${d.id}/resend`);
      toast("success", "Email diantre untuk dikirim ulang ke alamat email kandidat saat ini.");
      q.reload();
    } catch (e) {
      toast("danger", (e as ApiError).message);
    } finally {
      setBusy(null);
    }
  };
  return (
    <section aria-label="Riwayat email kandidat" className="mt-6">
      <h3 className="mb-1 font-semibold">Riwayat email</h3>
      <p className="mb-2 text-sm text-ink-2">Status penyedia tampil bila penyedia email melaporkannya. Kirim ulang memakai alamat email kandidat saat ini.</p>
      {q.data.items.length === 0 ? (
        <p className="text-sm text-ink-2">Belum ada email.</p>
      ) : (
        <ul className="text-[15px]">
          {q.data.items.map((d) => {
            const block = resendBlock(d);
            return (
              <li key={d.id} className="flex flex-wrap items-center justify-between gap-2 border-b border-line py-2">
                <div>
                  <p>
                    {q.data?.templateNames[d.templateKey] ?? d.templateKey}
                    {d.channel === "whatsapp" ? " (WhatsApp)" : ""} · {fmtDateTime(d.createdAt)}
                  </p>
                  <p className="flex flex-wrap items-center gap-2 text-sm">
                    <span>{sendStatusLabel[d.status] ?? d.status}</span>
                    {d.channel === "email" ? <ProviderStatus status={d.providerStatus} code={d.bounceCode} /> : null}
                    {d.resendOf ? <span className="text-ink-2">kirim ulang oleh {d.resentByName ?? "-"}</span> : null}
                  </p>
                </div>
                {q.data?.canResend && d.channel === "email" ? (
                  block ? (
                    <span className="text-sm text-ink-2">{block}</span>
                  ) : (
                    <Button size="sm" busy={busy === d.id} onClick={() => resend(d)}>
                      Kirim ulang
                    </Button>
                  )
                ) : null}
              </li>
            );
          })}
        </ul>
      )}
    </section>
  );
}

/** Ringkasan per template dan kanal (K-09): dasar laporan deliverability per periode. */
export function DeliverySummarySection() {
  const [days, setDays] = useState(30);
  const q = useQuery<{ items: Schemas["DeliverySummaryItem"][]; templateNames: Record<string, string> }>(`/admin/deliveries/summary?days=${days}`);
  const pct = (n: number, total: number) => (total ? `${((n * 100) / total).toFixed(1)}%` : "-");
  return (
    <section aria-labelledby="h-ringkasan" className="mb-8">
      <div className="mb-2 flex flex-wrap items-end justify-between gap-2">
        <h2 id="h-ringkasan" className="text-[18px]">
          Ringkasan per template
        </h2>
        <Select aria-label="Periode ringkasan" className="max-w-[180px]" value={String(days)} onChange={(e) => setDays(Number(e.target.value))}>
          <option value="7">7 hari terakhir</option>
          <option value="30">30 hari terakhir</option>
          <option value="90">90 hari terakhir</option>
        </Select>
      </div>
      {q.error ? <Alert tone="danger">{q.error.message}</Alert> : null}
      {q.data && q.data.items.length === 0 ? <p className="text-ink-2">Belum ada pengiriman pada periode ini.</p> : null}
      {q.data && q.data.items.length > 0 ? (
        <div className="overflow-x-auto">
          <table className="w-full border-collapse text-left text-sm">
            <thead>
              <tr className="border-b border-line text-ink-2">
                <th scope="col" className="py-2 pr-3">Template</th>
                <th scope="col" className="py-2 pr-3 text-right">Total</th>
                <th scope="col" className="py-2 pr-3 text-right">Terkirim</th>
                <th scope="col" className="py-2 pr-3 text-right">Gagal/rekonsiliasi</th>
                <th scope="col" className="py-2 pr-3 text-right">Diterima</th>
                <th scope="col" className="py-2 pr-3 text-right">Bounce</th>
                <th scope="col" className="py-2 pr-3 text-right">Spam</th>
                <th scope="col" className="py-2 text-right">Kirim ulang</th>
              </tr>
            </thead>
            <tbody>
              {q.data.items.map((r) => (
                <tr key={`${r.templateKey}-${r.channel}`} className="border-b border-line">
                  <td className="py-2 pr-3">
                    {q.data?.templateNames[r.templateKey] ?? r.templateKey}
                    {r.channel === "whatsapp" ? <span className="ml-1 text-[13px] text-ink-2">(WhatsApp)</span> : null}
                  </td>
                  <td className="py-2 pr-3 text-right">{r.total}</td>
                  <td className="py-2 pr-3 text-right">{r.sent}</td>
                  <td className="py-2 pr-3 text-right">{r.failed + r.ambiguous}</td>
                  <td className="py-2 pr-3 text-right">{r.delivered}</td>
                  <td className="py-2 pr-3 text-right">
                    {r.bounced} ({pct(r.bounced, r.sent)})
                  </td>
                  <td className="py-2 pr-3 text-right">{r.complaint}</td>
                  <td className="py-2 text-right">{r.resent}</td>
                </tr>
              ))}
            </tbody>
          </table>
          <p className="mt-1 text-[13px] text-ink-2">Persen bounce dihitung dari yang terkirim. Diterima, bounce, dan spam hanya terisi bila penyedia melaporkan atau dicatat manual.</p>
        </div>
      ) : null}
    </section>
  );
}

type AdminDelivery = { id: string; channel: string; templateKey: string; status: string; providerStatus: string | null };

/** Aksi per baris di Komunikasi (settings.manage): rincian event, catat status manual, kirim ulang. */
export function DeliveryActions({ d, onDone }: { d: AdminDelivery; onDone: () => void }) {
  const toast = useToast();
  const [open, setOpen] = useState<"record" | "events" | null>(null);
  const [kind, setKind] = useState<ProviderKind>("bounced");
  const [code, setCode] = useState("");
  const [err, setErr] = useState<ApiError | null>(null);
  const [events, setEvents] = useState<Schemas["DeliveryEvent"][] | null>(null);
  if (d.channel !== "email") return null;
  const block = resendBlock(d);
  const resend = async () => {
    try {
      await post(`/admin/deliveries/${d.id}/resend`);
      toast("success", "Email diantre untuk dikirim ulang.");
      onDone();
    } catch (e) {
      toast("danger", (e as ApiError).message);
    }
  };
  const record = async () => {
    setErr(null);
    try {
      await post(`/admin/deliveries/${d.id}/events`, { type: kind, code: code.trim() });
      toast("success", "Status dicatat.");
      setOpen(null);
      onDone();
    } catch (e) {
      setErr(e as ApiError);
    }
  };
  const showEvents = async () => {
    setOpen("events");
    try {
      setEvents((await get<{ items: Schemas["DeliveryEvent"][] }>(`/admin/deliveries/${d.id}/events`)).items);
    } catch (e) {
      toast("danger", (e as ApiError).message);
    }
  };
  return (
    <span className="inline-flex flex-wrap gap-1">
      {block ? null : (
        <Button size="sm" onClick={resend}>
          Kirim ulang
        </Button>
      )}
      <Button
        size="sm"
        onClick={() => {
          setErr(null);
          setCode("");
          setOpen("record");
        }}
      >
        Catat status
      </Button>
      <Button size="sm" onClick={showEvents}>
        Rincian
      </Button>
      <Dialog
        open={open === "record"}
        onOpenChange={(o) => !o && setOpen(null)}
        title="Catat status penyedia"
        description="Untuk penyedia tanpa webhook (mis. SMTP biasa: bounce datang sebagai email balasan otomatis). Status hanya naik: diterima tidak menimpa bounce."
      >
        {err && !Object.keys(err.fieldErrors).length ? <Alert tone="danger">{err.message}</Alert> : null}
        <div className="flex flex-col gap-3">
          <Field label="Status">
            {({ id }) => (
              <Select id={id} value={kind} onChange={(e) => setKind(e.target.value as ProviderKind)}>
                {(Object.keys(providerLabel) as ProviderKind[]).map((k) => (
                  <option key={k} value={k}>
                    {providerLabel[k]}
                  </option>
                ))}
              </Select>
            )}
          </Field>
          <Field label="Kode" hint="Opsional, mis. 5.1.1. Tanpa spasi dan tanpa alamat email." error={err?.fieldErrors.code}>
            {({ id, describedBy, invalid }) => <Input id={id} aria-describedby={describedBy} invalid={invalid} value={code} maxLength={40} onChange={(e) => setCode(e.target.value)} />}
          </Field>
        </div>
        <div className="mt-4 flex justify-end gap-2">
          <Button onClick={() => setOpen(null)}>Batal</Button>
          <Button variant="primary" onClick={record}>
            Simpan
          </Button>
        </div>
      </Dialog>
      <Dialog open={open === "events"} onOpenChange={(o) => !o && setOpen(null)} title="Rincian status penyedia">
        {events === null ? <p>Memuat...</p> : null}
        {events?.length === 0 ? <p className="text-ink-2">Belum ada laporan dari penyedia.</p> : null}
        <ul className="text-sm">
          {events?.map((ev) => (
            <li key={ev.id} className="border-b border-line py-1">
              {providerLabel[ev.kind]}
              {ev.code ? ` (${ev.code})` : ""} · {fmtDateTime(ev.occurredAt)} · {ev.source === "manual" ? `dicatat ${ev.recordedByName ?? "-"}` : `webhook ${ev.clientName ?? ""}`}
            </li>
          ))}
        </ul>
      </Dialog>
    </span>
  );
}
