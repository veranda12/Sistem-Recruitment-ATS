import { useState } from "react";
import { ApiError, newIdempotencyKey, post, put, type Schemas } from "../../lib/api";
import { fmtDate } from "../../lib/format";
import { printElement } from "../../lib/print";
import { Alert, Badge, Button, Dialog, Field, Input, Select, Textarea, useToast } from "../../ui";

// Offer untuk kandidat (pekerjaan 2-6): baca dokumen, cetak, terima (konfirmasi elektronik, bukan tanda tangan
// elektronik tersertifikasi) atau tolak; lalu isi data karyawan untuk onboarding.

type Offer = Schemas["CandidateOffer"];
type Onboarding = Schemas["CandidateOnboarding"];

const statusText: Record<string, string> = {
  issued: "Menunggu jawaban Anda",
  accepted: "Anda menerima, menunggu tanda tangan kontrak",
  declined: "Anda menolak",
  signed: "Kontrak ditandatangani",
  withdrawn: "Ditarik perusahaan",
};
const badge: Record<string, string> = { issued: "active", accepted: "active", declined: "rejected", signed: "published", withdrawn: "withdrawn" };
const errText = (e: ApiError | null) => (e ? (Object.values(e.fieldErrors)[0] ?? e.message) : "");

export function CandidateOffers({ items, onboarding, applicationId, onChanged }: { items: Offer[]; onboarding: Onboarding; applicationId: string; onChanged: () => void }) {
  if (items.length === 0) return null;
  return (
    <section aria-label="Penawaran kerja" className="mb-6 flex flex-col gap-3">
      {items.map((o) => (
        <OfferCard key={o.id} o={o} onChanged={onChanged} />
      ))}
      {onboarding.available ? <OnboardingForm applicationId={applicationId} onboarding={onboarding} onChanged={onChanged} /> : null}
    </section>
  );
}

function OfferCard({ o, onChanged }: { o: Offer; onChanged: () => void }) {
  const toast = useToast();
  const [confirm, setConfirm] = useState(false);
  const [declineOpen, setDeclineOpen] = useState(false);
  const [reason, setReason] = useState("");
  const [err, setErr] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  const [key] = useState(() => newIdempotencyKey("offer"));
  const respond = async (decision: "accept" | "decline") => {
    setBusy(true);
    setErr(null);
    try {
      await post(`/me/offers/${o.id}/respond`, { decision, confirm, reason, version: o.version }, { "Idempotency-Key": `${key}-${decision}` });
      toast("success", decision === "accept" ? "Terima kasih. Penawaran diterima; lengkapi data karyawan di bawah." : "Penolakan Anda terkirim ke tim rekrutmen.");
      setDeclineOpen(false);
      onChanged();
    } catch (e) {
      setErr(e as ApiError);
    } finally {
      setBusy(false);
    }
  };
  const printId = `offer-${o.id}`;
  const open = o.status === "issued" && !o.expired;
  return (
    <article className="rounded-lg border border-line bg-white p-4">
      <div className="flex flex-wrap items-center gap-2">
        <h2 className="text-[20px]">Penawaran kerja {o.number}</h2>
        <Badge status={badge[o.status] ?? "draft"}>{o.expired ? "Batas jawaban lewat" : statusText[o.status]}</Badge>
      </div>
      {o.status === "withdrawn" ? <p className="mt-1 text-[15px]">Penawaran ini ditarik. Tim rekrutmen akan menghubungi Anda bila ada penawaran baru.</p> : null}
      {o.status === "issued" ? (
        <p className="mt-1 text-[15px]">{o.expired ? "Batas waktu menjawab sudah lewat. Hubungi tim rekrutmen." : `Mohon jawab paling lambat ${fmtDate(o.respondBy)}.`}</p>
      ) : null}
      {o.status === "accepted" ? <p className="mt-1 text-[15px]">Tim HR akan menyiapkan kontrak untuk ditandatangani langsung (tanda tangan basah).</p> : null}
      {o.letterBody ? (
        <>
          <div data-print-id={printId} className="printable mt-3 flex flex-col gap-4">
            <div className="whitespace-pre-wrap rounded-md border border-line p-4 text-[15px]" aria-label="Offering letter">
              {o.letterBody}
            </div>
            <div className="whitespace-pre-wrap rounded-md border border-line p-4 text-[15px] print:break-before-page" aria-label="Draf perjanjian kerja">
              {o.contractBody}
            </div>
          </div>
          <div className="mt-3 print:hidden">
            <Button variant="secondary" onClick={() => printElement(printId)}>
              Cetak dokumen
            </Button>
          </div>
        </>
      ) : null}
      {open ? (
        <div className="mt-4 border-t border-line pt-4 print:hidden">
          <label className="flex items-start gap-2 text-[15px]">
            <input type="checkbox" className="mt-0.5 h-5 w-5 shrink-0" checked={confirm} onChange={(e) => setConfirm(e.target.checked)} />
            <span>
              Saya telah membaca offering letter dan draf perjanjian kerja di atas dan menyetujui ketentuannya. Ini konfirmasi elektronik, bukan tanda tangan
              elektronik tersertifikasi; kontrak tetap ditandatangani langsung.
            </span>
          </label>
          {err && !declineOpen ? <Alert tone="danger">{errText(err)}</Alert> : null}
          <div className="mt-3 flex flex-wrap gap-2">
            <Button variant="primary" busy={busy} disabled={!confirm} onClick={() => respond("accept")}>
              Terima penawaran
            </Button>
            <Button onClick={() => { setErr(null); setDeclineOpen(true); }}>Tolak penawaran</Button>
          </div>
        </div>
      ) : null}
      <Dialog open={declineOpen} onOpenChange={setDeclineOpen} title="Tolak penawaran?" description="Penolakan tidak dapat dibatalkan dari portal. Tim rekrutmen akan menindaklanjuti lamaran Anda.">
        <Field label="Alasan (opsional)" error={err?.fieldErrors.reason}>
          {({ id, invalid }) => <Textarea id={id} invalid={invalid} maxLength={500} value={reason} onChange={(e) => setReason(e.target.value)} />}
        </Field>
        {err && !err.fieldErrors.reason ? <Alert tone="danger">{errText(err)}</Alert> : null}
        <div className="mt-4 flex justify-end gap-2">
          <Button onClick={() => setDeclineOpen(false)}>Kembali</Button>
          <Button variant="danger" busy={busy} onClick={() => respond("decline")}>
            Tolak penawaran
          </Button>
        </div>
      </Dialog>
    </article>
  );
}

const sizes = ["XS", "S", "M", "L", "XL", "XXL", "XXXL"];

function OnboardingForm({ applicationId, onboarding, onChanged }: { applicationId: string; onboarding: Onboarding; onChanged: () => void }) {
  const toast = useToast();
  const p = onboarding.profile;
  const [f, setF] = useState({
    bankName: p?.bankName ?? "",
    bankAccountHolder: p?.bankAccountHolder ?? "",
    bankAccount: "",
    bpjsTk: "",
    bpjsKes: "",
    npwp: "",
    uniformSize: p?.uniformSize ?? "",
    shoeSize: p?.shoeSize ? String(p.shoeSize) : "",
    emergencyName: p?.emergencyName ?? "",
    emergencyRelation: p?.emergencyRelation ?? "",
    emergencyPhone: p?.emergencyPhone ?? "",
  });
  const [err, setErr] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  const save = async () => {
    setBusy(true);
    setErr(null);
    try {
      await put(`/me/applications/${applicationId}/onboarding`, { ...f, shoeSize: f.shoeSize ? Number(f.shoeSize) : null, version: p?.version ?? 0 });
      toast("success", "Data karyawan tersimpan.");
      onChanged();
    } catch (e) {
      setErr(e as ApiError);
    } finally {
      setBusy(false);
    }
  };
  const fe = err?.fieldErrors ?? {};
  const set = (k: keyof typeof f, v: string) => setF({ ...f, [k]: v });
  const saved = (last4: string | undefined) => (last4 ? `Tersimpan: ****${last4}. Kosongkan bila tidak berubah.` : undefined);
  return (
    <article aria-label="Data karyawan" className="rounded-lg border border-line bg-white p-4">
      <h2 className="text-[20px]">Data karyawan</h2>
      <p className="text-sm text-ink-2">Untuk administrasi penggajian dan BPJS. Nomor rekening, BPJS, dan NPWP disimpan terenkripsi dan hanya ditampilkan 4 digit terakhir.</p>
      {err && Object.keys(fe).length === 0 ? <Alert tone="danger">{err.message}</Alert> : null}
      <div className="mt-3 grid grid-cols-1 gap-3 sm:grid-cols-2">
        <Field label="Nama bank" required error={fe.bankName}>{({ id, invalid }) => <Input id={id} invalid={invalid} maxLength={100} value={f.bankName} onChange={(e) => set("bankName", e.target.value)} />}</Field>
        <Field label="Nama pemilik rekening" required error={fe.bankAccountHolder}>{({ id, invalid }) => <Input id={id} invalid={invalid} maxLength={150} value={f.bankAccountHolder} onChange={(e) => set("bankAccountHolder", e.target.value)} />}</Field>
        <Field label="Nomor rekening" required={!p?.bankAccountLast4} hint={saved(p?.bankAccountLast4)} error={fe.bankAccount}>
          {({ id, invalid }) => <Input id={id} invalid={invalid} inputMode="numeric" autoComplete="off" value={f.bankAccount} onChange={(e) => set("bankAccount", e.target.value)} />}
        </Field>
        <Field label="Nomor BPJS Ketenagakerjaan" hint={saved(p?.bpjsTkLast4) ?? "11 digit, bila sudah punya."} error={fe.bpjsTk}>
          {({ id, invalid }) => <Input id={id} invalid={invalid} inputMode="numeric" autoComplete="off" value={f.bpjsTk} onChange={(e) => set("bpjsTk", e.target.value)} />}
        </Field>
        <Field label="Nomor BPJS Kesehatan" hint={saved(p?.bpjsKesLast4) ?? "13 digit, bila sudah punya."} error={fe.bpjsKes}>
          {({ id, invalid }) => <Input id={id} invalid={invalid} inputMode="numeric" autoComplete="off" value={f.bpjsKes} onChange={(e) => set("bpjsKes", e.target.value)} />}
        </Field>
        <Field label="NPWP" hint={saved(p?.npwpLast4) ?? "15 atau 16 digit, bila sudah punya."} error={fe.npwp}>
          {({ id, invalid }) => <Input id={id} invalid={invalid} inputMode="numeric" autoComplete="off" value={f.npwp} onChange={(e) => set("npwp", e.target.value)} />}
        </Field>
        <Field label="Ukuran seragam" error={fe.uniformSize}>
          {({ id, invalid }) => (
            <Select id={id} invalid={invalid} value={f.uniformSize} onChange={(e) => set("uniformSize", e.target.value)}>
              <option value="">Pilih ukuran</option>
              {sizes.map((s) => (
                <option key={s} value={s}>
                  {s}
                </option>
              ))}
            </Select>
          )}
        </Field>
        <Field label="Ukuran sepatu" hint="34 sampai 50." error={fe.shoeSize}>
          {({ id, invalid }) => <Input id={id} invalid={invalid} type="number" min={34} max={50} value={f.shoeSize} onChange={(e) => set("shoeSize", e.target.value)} />}
        </Field>
        <Field label="Nama kontak darurat" required error={fe.emergencyName}>{({ id, invalid }) => <Input id={id} invalid={invalid} maxLength={100} value={f.emergencyName} onChange={(e) => set("emergencyName", e.target.value)} />}</Field>
        <Field label="Hubungan" error={fe.emergencyRelation}>{({ id, invalid }) => <Input id={id} invalid={invalid} maxLength={50} value={f.emergencyRelation} onChange={(e) => set("emergencyRelation", e.target.value)} />}</Field>
        <Field label="Telepon kontak darurat" required hint="Contoh 081234567890." error={fe.emergencyPhone}>
          {({ id, invalid }) => <Input id={id} invalid={invalid} type="tel" value={f.emergencyPhone} onChange={(e) => set("emergencyPhone", e.target.value)} />}
        </Field>
      </div>
      <div className="mt-4">
        <Button variant="primary" busy={busy} onClick={save}>
          Simpan data karyawan
        </Button>
      </div>
      {onboarding.tasks.length > 0 ? (
        <>
          <h3 className="mt-5 font-semibold">Persiapan hari pertama</h3>
          <ul className="mt-1 flex flex-col gap-1 text-[15px]">
            {onboarding.tasks.map((t, i) => (
              <li key={i}>
                {t.done ? "Selesai" : "Belum"}: {t.label}
              </li>
            ))}
          </ul>
        </>
      ) : null}
    </article>
  );
}
