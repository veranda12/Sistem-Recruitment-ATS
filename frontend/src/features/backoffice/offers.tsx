import { useState } from "react";
import { ApiError, get, post, type Schemas } from "../../lib/api";
import { fmtDate, fmtDateTime } from "../../lib/format";
import { printElement } from "../../lib/print";
import { Alert, Badge, Button, Dialog, Field, Input, Select, Textarea, useToast } from "../../ui";

// Offering/PKWT dan onboarding di detail lamaran staf (pekerjaan 2-6, BRD 2.4, 3.5, K-07). Ketentuan dan dokumen hanya
// untuk offers.manage/offers.approve; recruiter/HM melihat ringkasan status. NIK di dokumen tersamar, kecuali cetak
// dengan NIK lengkap (identity.reveal + alasan, teraudit). Data karyawan tersamar 4 digit, lengkap lewat onboarding.reveal.

type Summary = Schemas["OfferSummary"];
type Offer = Schemas["Offer"];
type OfferList = { items: Offer[]; canManage: boolean; canRevealNik: boolean; defaults: Schemas["OfferDefaults"] };
type Onboarding = { profile: Schemas["OnboardingProfile"] | null; tasks: Schemas["OnboardingTask"][]; offerStatus: string; canManage: boolean; canReveal: boolean };

export const offerStatusLabel: Record<string, string> = {
  pending_approval: "Menunggu persetujuan",
  rejected: "Ditolak penyetuju",
  issued: "Terbit, menunggu jawaban kandidat",
  accepted: "Diterima kandidat, menunggu tanda tangan",
  declined: "Ditolak kandidat",
  signed: "Kontrak ditandatangani",
  withdrawn: "Ditarik",
};
export const offerBadge: Record<string, string> = {
  pending_approval: "draft",
  rejected: "rejected",
  issued: "active",
  accepted: "active",
  declined: "rejected",
  signed: "published",
  withdrawn: "withdrawn",
};
export const contractLabel: Record<string, string> = { pkwt: "PKWT", pkwtt: "PKWTT" };

const todayISO = () => new Date(Date.now() - new Date().getTimezoneOffset() * 60_000).toISOString().slice(0, 10);
const errText = (e: ApiError | null) => (e ? (Object.values(e.fieldErrors)[0] ?? e.message) : "");

/** Bagian Offering di detail lamaran staf. */
export function OfferSection({ applicationId, summary, onChanged }: { applicationId: string; summary: Summary; onChanged: () => void }) {
  const [list, setList] = useState<OfferList | null>(null);
  const [createOpen, setCreateOpen] = useState(false);
  const [err, setErr] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  if (!summary.atStage && summary.total === 0 && !summary.canManage) return null;
  const canDetail = summary.canManage || summary.canApprove;

  const load = async () => {
    setBusy(true);
    setErr(null);
    try {
      setList(await get<OfferList>(`/applications/${applicationId}/offers`));
    } catch (e) {
      setErr(e as ApiError);
    } finally {
      setBusy(false);
    }
  };
  const changed = () => {
    onChanged();
    void load();
  };
  const open = summary.openStatus;
  return (
    <section aria-label="Offering" className="mt-6 border-t border-line pt-4">
      <div className="flex flex-wrap items-center gap-2">
        <h3 className="font-semibold">Offering dan kontrak</h3>
        <Badge status={(open && offerBadge[open]) || "draft"}>{open ? `${summary.openNumber}: ${offerStatusLabel[open]}` : "Belum ada offer berjalan"}</Badge>
      </div>
      {summary.atStage ? (
        <ul className="mt-2 text-[15px]" aria-label="Syarat melanjutkan dari tahap offering">
          <li>{summary.signed ? "Terpenuhi" : "Belum"}: kontrak bertanda tangan tercatat</li>
          <li>{summary.profileComplete ? "Terpenuhi" : "Belum"}: data karyawan diisi kandidat</li>
          <li>
            {summary.requiredDone === summary.requiredTasks && summary.requiredTasks > 0 ? "Terpenuhi" : "Belum"}: tugas onboarding wajib selesai ({summary.requiredDone}/
            {summary.requiredTasks})
          </li>
        </ul>
      ) : null}
      {open === "issued" && summary.respondBy ? <p className="mt-1 text-sm text-ink-2">Batas jawaban kandidat {fmtDate(summary.respondBy)}.</p> : null}
      {err ? <Alert tone="danger">{errText(err)}</Alert> : null}
      <div className="mt-2 flex flex-wrap gap-2">
        {canDetail && !list ? (
          <Button size="sm" busy={busy} onClick={load}>
            Lihat offer
          </Button>
        ) : null}
        {summary.canManage && !open ? (
          <Button
            size="sm"
            variant="primary"
            onClick={async () => {
              if (!list) await load();
              setCreateOpen(true);
            }}
          >
            Buat offer
          </Button>
        ) : null}
      </div>
      {list ? (
        <ul className="mt-3 flex flex-col gap-3">
          {list.items.map((o) => (
            <OfferItem key={o.id} o={o} canRevealNik={list.canRevealNik} onChanged={changed} />
          ))}
          {list.items.length === 0 ? <li className="text-sm text-ink-2">Belum ada offer.</li> : null}
        </ul>
      ) : null}
      {createOpen && list ? <CreateOfferDialog applicationId={applicationId} defaults={list.defaults} onClose={() => setCreateOpen(false)} onSaved={changed} /> : null}
      {summary.canOnboarding && (open === "accepted" || open === "signed" || summary.requiredTasks > 0) ? <OnboardingPanel applicationId={applicationId} /> : null}
    </section>
  );
}

function CreateOfferDialog({ applicationId, defaults, onClose, onSaved }: { applicationId: string; defaults: Schemas["OfferDefaults"]; onClose: () => void; onSaved: () => void }) {
  const toast = useToast();
  const [f, setF] = useState({
    contractType: defaults.contractType || "pkwt",
    contractMonths: defaults.contractMonths ? String(defaults.contractMonths) : "",
    joinDate: defaults.joinDate,
    respondBy: "",
    terms: "",
  });
  const [err, setErr] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  const save = async () => {
    setBusy(true);
    setErr(null);
    try {
      await post(`/applications/${applicationId}/offers`, {
        contractType: f.contractType,
        contractMonths: f.contractType === "pkwt" && f.contractMonths ? Number(f.contractMonths) : null,
        joinDate: f.joinDate,
        respondBy: f.respondBy,
        terms: f.terms,
      });
      toast("success", "Offer dibuat dan menunggu persetujuan.");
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
    <Dialog open onOpenChange={(o) => (o ? null : onClose())} title="Buat offer" description="Dokumen dibuat dari template terbit terbaru dan menunggu persetujuan sebelum terkirim ke kandidat.">
      {err && Object.keys(fe).length === 0 ? <Alert tone="danger">{err.message}</Alert> : null}
      {defaults.ptkNumber ? <p className="mb-2 text-sm text-ink-2">Isian awal mengikuti PTK {defaults.ptkNumber}.</p> : null}
      <div className="flex flex-col gap-3">
        <Field label="Jenis perjanjian kerja" required error={fe.contractType}>
          {({ id, invalid }) => (
            <Select id={id} invalid={invalid} value={f.contractType} onChange={(e) => setF({ ...f, contractType: e.target.value })}>
              <option value="pkwt">PKWT (waktu tertentu)</option>
              <option value="pkwtt">PKWTT (waktu tidak tertentu)</option>
            </Select>
          )}
        </Field>
        {f.contractType === "pkwt" ? (
          <Field label="Lama kontrak (bulan)" required hint="1 sampai 60 bulan." error={fe.contractMonths}>
            {({ id, invalid }) => <Input id={id} invalid={invalid} type="number" min={1} max={60} value={f.contractMonths} onChange={(e) => setF({ ...f, contractMonths: e.target.value })} />}
          </Field>
        ) : null}
        <Field label="Tanggal mulai bekerja" required error={fe.joinDate}>
          {({ id, invalid }) => <Input id={id} invalid={invalid} type="date" value={f.joinDate} onChange={(e) => setF({ ...f, joinDate: e.target.value })} />}
        </Field>
        <Field label="Batas jawaban kandidat" required hint="Paling lambat tanggal mulai bekerja." error={fe.respondBy}>
          {({ id, invalid }) => <Input id={id} invalid={invalid} type="date" value={f.respondBy} onChange={(e) => setF({ ...f, respondBy: e.target.value })} />}
        </Field>
        <Field label="Ketentuan yang disetujui" required hint="Gaji, tunjangan, fasilitas, grade. Tampil di dokumen dan untuk kandidat; tidak dikirim lewat email." error={fe.terms}>
          {({ id, invalid }) => <Textarea id={id} invalid={invalid} maxLength={2000} value={f.terms} onChange={(e) => setF({ ...f, terms: e.target.value })} />}
        </Field>
      </div>
      <div className="mt-4 flex justify-end gap-2">
        <Button onClick={onClose}>Batal</Button>
        <Button variant="primary" busy={busy} onClick={save}>
          Buat offer
        </Button>
      </div>
    </Dialog>
  );
}

type Mode = "approve" | "reject" | "withdraw" | "sign" | "reveal" | null;

function OfferItem({ o, canRevealNik, onChanged }: { o: Offer; canRevealNik: boolean; onChanged: () => void }) {
  const [mode, setMode] = useState<Mode>(null);
  const [docs, setDocs] = useState<{ letter: string; contract: string } | null>(null);
  const [showDocs, setShowDocs] = useState(false);
  const letter = docs?.letter ?? o.letterBody;
  const contract = docs?.contract ?? o.contractBody;
  const printId = `offer-${o.id}`;
  const close = () => setMode(null);
  return (
    <li className="rounded-md border border-line p-3">
      <div className="flex flex-wrap items-center gap-2">
        <p className="font-semibold">
          {o.number} · {contractLabel[o.contractType]}
          {o.contractMonths ? ` ${o.contractMonths} bulan` : ""}
        </p>
        <Badge status={offerBadge[o.status] ?? "draft"}>{offerStatusLabel[o.status]}</Badge>
        {o.expired ? <Badge status="rejected">Batas jawaban lewat</Badge> : null}
      </div>
      <p className="text-sm text-ink-2">
        Mulai {fmtDate(o.joinDate)}
        {o.endDate ? ` s.d. ${fmtDate(o.endDate)}` : ""} · batas jawaban {fmtDate(o.respondBy)} · dibuat {o.createdByName}, {fmtDateTime(o.createdAt)}
        {o.decidedByName ? ` · diputus ${o.decidedByName}` : ""}
      </p>
      <p className="mt-1 whitespace-pre-line text-[15px]">Ketentuan: {o.terms}</p>
      {o.decisionNote ? <p className="text-sm text-ink-2">Catatan penyetuju: {o.decisionNote}</p> : null}
      {o.declineReason ? <p className="text-sm text-ink-2">Alasan kandidat menolak: {o.declineReason}</p> : null}
      {o.withdrawnReason ? <p className="text-sm text-ink-2">Alasan ditarik: {o.withdrawnReason}</p> : null}
      {o.status === "signed" ? (
        <p className="text-sm text-ink-2">
          Kontrak ditandatangani {fmtDate(o.signedOn)}, arsip {o.signedRef}
        </p>
      ) : null}
      <div className="mt-2 flex flex-wrap gap-2">
        {o.canApprove ? (
          <>
            <Button size="sm" variant="primary" onClick={() => setMode("approve")}>
              Setujui dan terbitkan
            </Button>
            <Button size="sm" onClick={() => setMode("reject")}>
              Tolak offer
            </Button>
          </>
        ) : null}
        {o.canManage && o.status === "accepted" ? (
          <Button size="sm" variant="primary" onClick={() => setMode("sign")}>
            Catat kontrak bertanda tangan
          </Button>
        ) : null}
        {o.canManage && ["pending_approval", "issued", "accepted"].includes(o.status) ? (
          <Button size="sm" onClick={() => setMode("withdraw")}>
            Tarik offer
          </Button>
        ) : null}
        <Button size="sm" onClick={() => setShowDocs(!showDocs)}>
          {showDocs ? "Sembunyikan dokumen" : "Lihat dokumen"}
        </Button>
      </div>
      {showDocs ? (
        <div className="mt-3">
          <div className="flex flex-wrap gap-2 print:hidden">
            <Button size="sm" variant="secondary" onClick={() => printElement(printId)}>
              {docs ? "Cetak dengan NIK lengkap" : "Cetak (NIK tersamar)"}
            </Button>
            {canRevealNik && !docs && ["accepted", "signed"].includes(o.status) ? (
              <Button size="sm" onClick={() => setMode("reveal")}>
                Buka NIK lengkap untuk cetak kontrak
              </Button>
            ) : null}
            {docs ? (
              <Button size="sm" onClick={() => setDocs(null)}>
                Samarkan NIK lagi
              </Button>
            ) : null}
          </div>
          <div data-print-id={printId} className="printable mt-2 flex flex-col gap-4">
            <article className="whitespace-pre-wrap rounded-md border border-line bg-white p-4 text-[15px]" aria-label="Offering letter">
              {letter}
            </article>
            <article className="whitespace-pre-wrap rounded-md border border-line bg-white p-4 text-[15px] print:break-before-page" aria-label="Perjanjian kerja">
              {contract}
            </article>
          </div>
        </div>
      ) : null}
      {mode === "approve" || mode === "reject" ? <DecisionDialog o={o} decision={mode} onClose={close} onSaved={onChanged} /> : null}
      {mode === "withdraw" ? <ReasonDialog title="Tarik offer" path={`/offers/${o.id}/withdraw`} version={o.version} label="Alasan menarik offer" action="Tarik offer" done="Offer ditarik." onClose={close} onSaved={onChanged} /> : null}
      {mode === "sign" ? <SignDialog o={o} onClose={close} onSaved={onChanged} /> : null}
      {mode === "reveal" ? (
        <RevealDialog
          title="Buka NIK lengkap"
          description="Akses ini tercatat di audit. Gunakan hanya untuk mencetak kontrak yang akan ditandatangani."
          path={`/offers/${o.id}/reveal`}
          onClose={close}
          onRevealed={(r: { letterBody: string; contractBody: string }) => setDocs({ letter: r.letterBody, contract: r.contractBody })}
        />
      ) : null}
    </li>
  );
}

function DecisionDialog({ o, decision, onClose, onSaved }: { o: Offer; decision: "approve" | "reject"; onClose: () => void; onSaved: () => void }) {
  const toast = useToast();
  const [note, setNote] = useState("");
  const [err, setErr] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  const save = async () => {
    setBusy(true);
    setErr(null);
    try {
      await post(`/offers/${o.id}/decision`, { decision, note, version: o.version });
      toast("success", decision === "approve" ? "Offer disetujui dan terkirim ke kandidat." : "Offer ditolak.");
      onSaved();
      onClose();
    } catch (e) {
      setErr(e as ApiError);
    } finally {
      setBusy(false);
    }
  };
  return (
    <Dialog
      open
      onOpenChange={(x) => (x ? null : onClose())}
      title={decision === "approve" ? `Setujui offer ${o.number}?` : `Tolak offer ${o.number}`}
      description={decision === "approve" ? "Kandidat menerima email dan dapat membaca dokumen di portal." : "Pembuat offer dapat membuat offer baru setelah ini."}
    >
      <Field label={decision === "approve" ? "Catatan (opsional)" : "Alasan menolak"} required={decision === "reject"} error={err?.fieldErrors.note}>
        {({ id, invalid }) => <Textarea id={id} invalid={invalid} maxLength={500} value={note} onChange={(e) => setNote(e.target.value)} />}
      </Field>
      {err && !err.fieldErrors.note ? <Alert tone="danger">{errText(err)}</Alert> : null}
      <div className="mt-4 flex justify-end gap-2">
        <Button onClick={onClose}>Batal</Button>
        <Button variant={decision === "approve" ? "primary" : "danger"} busy={busy} onClick={save}>
          {decision === "approve" ? "Setujui dan terbitkan" : "Tolak offer"}
        </Button>
      </div>
    </Dialog>
  );
}

function ReasonDialog(props: { title: string; path: string; version: number; label: string; action: string; done: string; onClose: () => void; onSaved: () => void }) {
  const toast = useToast();
  const [reason, setReason] = useState("");
  const [err, setErr] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  const save = async () => {
    setBusy(true);
    setErr(null);
    try {
      await post(props.path, { reason, version: props.version });
      toast("success", props.done);
      props.onSaved();
      props.onClose();
    } catch (e) {
      setErr(e as ApiError);
    } finally {
      setBusy(false);
    }
  };
  return (
    <Dialog open onOpenChange={(x) => (x ? null : props.onClose())} title={props.title}>
      <Field label={props.label} required hint="5 sampai 500 karakter." error={err?.fieldErrors.reason}>
        {({ id, invalid }) => <Textarea id={id} invalid={invalid} maxLength={500} value={reason} onChange={(e) => setReason(e.target.value)} />}
      </Field>
      {err && !err.fieldErrors.reason ? <Alert tone="danger">{errText(err)}</Alert> : null}
      <div className="mt-4 flex justify-end gap-2">
        <Button onClick={props.onClose}>Kembali</Button>
        <Button variant="danger" busy={busy} onClick={save}>
          {props.action}
        </Button>
      </div>
    </Dialog>
  );
}

function SignDialog({ o, onClose, onSaved }: { o: Offer; onClose: () => void; onSaved: () => void }) {
  const toast = useToast();
  const [f, setF] = useState({ signedOn: todayISO(), signedRef: "" });
  const [err, setErr] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  const save = async () => {
    setBusy(true);
    setErr(null);
    try {
      await post(`/offers/${o.id}/signature`, { ...f, version: o.version });
      toast("success", "Kontrak bertanda tangan tercatat.");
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
    <Dialog open onOpenChange={(x) => (x ? null : onClose())} title="Catat kontrak bertanda tangan" description="Catat setelah kontrak yang ditandatangani basah oleh kandidat dan perusahaan diterima HR.">
      {err && Object.keys(fe).length === 0 ? <Alert tone="danger">{err.message}</Alert> : null}
      <div className="flex flex-col gap-3">
        <Field label="Tanggal tanda tangan" required error={fe.signedOn}>
          {({ id, invalid }) => <Input id={id} invalid={invalid} type="date" value={f.signedOn} onChange={(e) => setF({ ...f, signedOn: e.target.value })} />}
        </Field>
        <Field label="Nomor arsip kontrak" required error={fe.signedRef}>
          {({ id, invalid }) => <Input id={id} invalid={invalid} maxLength={100} value={f.signedRef} onChange={(e) => setF({ ...f, signedRef: e.target.value })} />}
        </Field>
      </div>
      <div className="mt-4 flex justify-end gap-2">
        <Button onClick={onClose}>Batal</Button>
        <Button variant="primary" busy={busy} onClick={save}>
          Simpan
        </Button>
      </div>
    </Dialog>
  );
}

function RevealDialog<T>({ title, description, path, onClose, onRevealed }: { title: string; description: string; path: string; onClose: () => void; onRevealed: (r: T) => void }) {
  const [reason, setReason] = useState("");
  const [err, setErr] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  const save = async () => {
    setBusy(true);
    setErr(null);
    try {
      onRevealed(await post<T>(path, { reason }));
      onClose();
    } catch (e) {
      setErr(e as ApiError);
    } finally {
      setBusy(false);
    }
  };
  return (
    <Dialog open onOpenChange={(x) => (x ? null : onClose())} title={title} description={description}>
      <Field label="Alasan" required hint="Minimal 10 karakter." error={err?.fieldErrors.reason}>
        {({ id, invalid }) => <Textarea id={id} invalid={invalid} maxLength={500} value={reason} onChange={(e) => setReason(e.target.value)} />}
      </Field>
      {err && !err.fieldErrors.reason ? <Alert tone="danger">{errText(err)}</Alert> : null}
      <div className="mt-4 flex justify-end gap-2">
        <Button onClick={onClose}>Batal</Button>
        <Button variant="primary" busy={busy} onClick={save}>
          Buka
        </Button>
      </div>
    </Dialog>
  );
}

// ---- Onboarding

type Secrets = { bankAccount: string; bpjsTk: string; bpjsKes: string; npwp: string };

function OnboardingPanel({ applicationId }: { applicationId: string }) {
  const [data, setData] = useState<Onboarding | null>(null);
  const [secrets, setSecrets] = useState<Secrets | null>(null);
  const [revealOpen, setRevealOpen] = useState(false);
  const [err, setErr] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  const toast = useToast();
  const load = async () => {
    setBusy(true);
    setErr(null);
    try {
      setData(await get<Onboarding>(`/applications/${applicationId}/onboarding`));
    } catch (e) {
      setErr(e as ApiError);
    } finally {
      setBusy(false);
    }
  };
  const toggle = async (t: Schemas["OnboardingTask"]) => {
    setErr(null);
    try {
      await post(`/onboarding/tasks/${t.id}`, { done: !t.doneAt, version: t.version });
      toast("success", t.doneAt ? `Tugas "${t.label}" dibuka kembali.` : `Tugas "${t.label}" selesai.`);
      await load();
    } catch (e) {
      setErr(e as ApiError);
    }
  };
  const p = data?.profile;
  const num = (full: string | undefined, last4: string) => (full ? full : last4 ? `****${last4}` : "-");
  return (
    <div className="mt-4 rounded-md border border-line p-3">
      <h4 className="font-semibold">Onboarding</h4>
      {err ? <Alert tone="danger">{errText(err)}</Alert> : null}
      {!data ? (
        <Button size="sm" className="mt-2" busy={busy} onClick={load}>
          Lihat data onboarding
        </Button>
      ) : (
        <>
          {p ? (
            <dl className="mt-2 grid grid-cols-1 gap-x-4 gap-y-1 text-[15px] sm:grid-cols-[200px_1fr]">
              <dt className="text-ink-2">Bank</dt>
              <dd>
                {p.bankName} · {p.bankAccountHolder} · {num(secrets?.bankAccount, p.bankAccountLast4)}
              </dd>
              <dt className="text-ink-2">BPJS Ketenagakerjaan</dt>
              <dd>{num(secrets?.bpjsTk, p.bpjsTkLast4)}</dd>
              <dt className="text-ink-2">BPJS Kesehatan</dt>
              <dd>{num(secrets?.bpjsKes, p.bpjsKesLast4)}</dd>
              <dt className="text-ink-2">NPWP</dt>
              <dd>{num(secrets?.npwp, p.npwpLast4)}</dd>
              <dt className="text-ink-2">Seragam / sepatu</dt>
              <dd>
                {p.uniformSize || "-"} / {p.shoeSize ?? "-"}
              </dd>
              <dt className="text-ink-2">Kontak darurat</dt>
              <dd>
                {p.emergencyName}
                {p.emergencyRelation ? ` (${p.emergencyRelation})` : ""} · {p.emergencyPhone}
              </dd>
            </dl>
          ) : (
            <p className="mt-2 text-sm text-ink-2">Kandidat belum mengisi data karyawan.</p>
          )}
          {data.canReveal && !secrets ? (
            <Button size="sm" className="mt-2" onClick={() => setRevealOpen(true)}>
              Buka nomor lengkap untuk payroll
            </Button>
          ) : null}
          <h5 className="mt-3 font-semibold">Checklist</h5>
          {data.tasks.length === 0 ? <p className="text-sm text-ink-2">Checklist tersalin saat kandidat menerima offer.</p> : null}
          <ul className="mt-1 flex flex-col gap-1">
            {data.tasks.map((t) => (
              <li key={t.id} className="flex items-start gap-2 text-[15px]">
                <input
                  type="checkbox"
                  className="mt-0.5 h-5 w-5"
                  aria-label={`${t.label}${t.required ? " (wajib)" : ""}`}
                  checked={!!t.doneAt}
                  disabled={!data.canManage}
                  onChange={() => toggle(t)}
                />
                <span>
                  {t.label}
                  {t.required ? " (wajib)" : " (opsional)"}
                  {t.doneAt ? <span className="text-sm text-ink-2"> · selesai {fmtDateTime(t.doneAt)}{t.doneByName ? ` oleh ${t.doneByName}` : ""}</span> : null}
                </span>
              </li>
            ))}
          </ul>
        </>
      )}
      {revealOpen ? (
        <RevealDialog<Secrets>
          title="Buka nomor lengkap"
          description="Nomor rekening, BPJS, dan NPWP lengkap. Akses ini tercatat di audit."
          path={`/applications/${applicationId}/onboarding/reveal`}
          onClose={() => setRevealOpen(false)}
          onRevealed={setSecrets}
        />
      ) : null}
    </div>
  );
}
