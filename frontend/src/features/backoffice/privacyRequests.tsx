import { useState } from "react";
import { ApiError, post, type Schemas } from "../../lib/api";
import { fmtDateTime } from "../../lib/format";
import {
  consentPurposeLabel,
  consentSourceLabel,
  latestConsents,
  requestBadge,
  requestKindLabel,
  requestOutcomeLabel,
  requestStatusLabel,
} from "../../lib/privacyLabels";
import { useQuery } from "../../lib/useQuery";
import { NikCorrectionSection } from "./nikCorrections";
import { Alert, Badge, Button, Dialog, Field, Input, PageState, Select, Textarea, useToast } from "../../ui";

type Req = Schemas["DataSubjectRequest"];
type Kind = Req["kind"];
type Detail = { candidate: Schemas["PrivacyCandidate"]; requests: Req[]; consents: Schemas["ConsentRecord"][] };
const channelLabel: Record<Req["channel"], string> = { portal: "Portal (akun berverifikasi email)", manual: "Dicatat petugas" };

/** Antrean permintaan hak subjek data (BRD 7.5, UAT-21): terbuka urut tenggat, atau yang ditutup 90 hari terakhir. */
export function RequestQueue({ onOpen, version }: { onOpen: (candidateId: string) => void; version: number }) {
  const [state, setState] = useState<"open" | "closed">("open");
  const q = useQuery<{ items: Schemas["DataSubjectRequestQueueItem"][] }>(`/admin/privacy/requests?state=${state}&v=${version}`);
  return (
    <section aria-label="Antrean permintaan hak subjek data" className="mb-10">
      <h2 className="mb-1 text-[20px]">Antrean permintaan hak subjek data</h2>
      <p className="mb-3 text-sm text-ink-2">Permintaan dari portal kandidat dan yang dicatat petugas. Tenggat mengikuti pengaturan privacy.dsar_due_hours.</p>
      <div className="mb-3 flex gap-2" role="group" aria-label="Tampilkan">
        <Button variant={state === "open" ? "primary" : "secondary"} aria-pressed={state === "open"} onClick={() => setState("open")}>
          Terbuka
        </Button>
        <Button variant={state === "closed" ? "primary" : "secondary"} aria-pressed={state === "closed"} onClick={() => setState("closed")}>
          Ditutup 90 hari terakhir
        </Button>
      </div>
      <PageState loading={q.loading} error={q.error} onRetry={q.reload} empty={q.data?.items.length === 0} emptyText="Tidak ada permintaan.">
        <ul className="divide-y divide-line border-y border-line">
          {q.data?.items.map((r) => (
            <li key={r.id} className="flex flex-wrap items-center justify-between gap-2 py-3">
              <div>
                <p className="font-semibold">
                  {requestKindLabel[r.kind]} <span className="font-normal text-ink-2">· {r.candidateName} ({r.candidateEmail})</span>
                </p>
                <p className="text-sm text-ink-2">
                  {requestStatusLabel[r.status]}
                  {r.outcome ? ` (${requestOutcomeLabel[r.outcome]})` : ""} · diajukan {fmtDateTime(r.createdAt)} ·{" "}
                  {r.closedAt ? `ditutup ${fmtDateTime(r.closedAt)}` : <span className={r.overdue ? "font-semibold text-danger" : ""}>{r.overdue ? "Lewat tenggat " : "Tenggat "}{fmtDateTime(r.dueAt)}</span>}
                  {r.handlerName ? ` · ditangani ${r.handlerName}` : ""}
                </p>
              </div>
              <Button onClick={() => onOpen(r.userId)}>Buka</Button>
            </li>
          ))}
        </ul>
      </PageState>
    </section>
  );
}

type DialogState =
  | { kind: "complete" | "reject"; req: Req }
  | { kind: "record" }
  | { kind: "freeze" | "unfreeze" };

/** Permintaan, consent log, dan pembekuan akun satu kandidat. */
export function CandidatePrivacy({ id, onChanged }: { id: string; onChanged: () => void }) {
  const toast = useToast();
  const q = useQuery<Detail>(`/admin/privacy/candidates/${id}`);
  const [dlg, setDlg] = useState<DialogState | null>(null);
  const [err, setErr] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  const [outcome, setOutcome] = useState<"fulfilled" | "partially_fulfilled">("fulfilled");
  const [text, setText] = useState("");
  const [confirm, setConfirm] = useState("");
  const [kind, setKind] = useState<Kind | "">("");
  const [note, setNote] = useState("");

  const open = (d: DialogState) => {
    setErr(null);
    setText("");
    setConfirm("");
    setOutcome("fulfilled");
    setKind("");
    setNote("");
    setDlg(d);
  };
  const refresh = () => {
    q.reload();
    onChanged();
  };
  const start = async (r: Req) => {
    try {
      await post(`/admin/privacy/requests/${r.id}/start`, { expectedVersion: r.version });
      toast("success", "Permintaan sedang diproses.");
      refresh();
    } catch (x) {
      toast("danger", (x as ApiError).message);
    }
  };
  const submit = async () => {
    if (!dlg) return;
    setBusy(true);
    setErr(null);
    try {
      if (dlg.kind === "complete") {
        await post(`/admin/privacy/requests/${dlg.req.id}/complete`, { expectedVersion: dlg.req.version, outcome, response: text, confirmEmail: confirm });
        toast("success", dlg.req.kind === "erasure" ? "Permintaan dipenuhi, data kandidat dianonimkan." : "Permintaan ditutup sebagai dipenuhi.");
      } else if (dlg.kind === "reject") {
        await post(`/admin/privacy/requests/${dlg.req.id}/reject`, { expectedVersion: dlg.req.version, response: text });
        toast("success", "Permintaan ditolak dengan alasan.");
      } else if (dlg.kind === "record") {
        await post(`/admin/privacy/candidates/${id}/requests`, { kind, detail: text, verificationNote: note });
        toast("success", "Permintaan dicatat.");
      } else {
        await post(`/admin/privacy/candidates/${id}/freeze`, { freeze: dlg.kind === "freeze", reason: text });
        toast("success", dlg.kind === "freeze" ? "Akun dibekukan, sesi kandidat dicabut." : "Akun aktif kembali.");
      }
      setDlg(null);
      refresh();
    } catch (x) {
      setErr(x as ApiError);
    } finally {
      setBusy(false);
    }
  };

  const d = q.data;
  const c = d?.candidate;
  const erasure = dlg?.kind === "complete" && dlg.req.kind === "erasure";
  const title =
    dlg?.kind === "complete"
      ? `Penuhi permintaan: ${requestKindLabel[dlg.req.kind]}`
      : dlg?.kind === "reject"
        ? `Tolak permintaan: ${requestKindLabel[dlg.req.kind]}`
        : dlg?.kind === "record"
          ? "Catat permintaan dari kanal lain"
          : dlg?.kind === "freeze"
            ? "Bekukan akun kandidat"
            : "Aktifkan kembali akun";
  const latest = latestConsents(d?.consents ?? []);

  return (
    <section aria-label="Permintaan dan persetujuan kandidat" className="mt-4 rounded-md border border-line p-4">
      <PageState loading={q.loading} error={q.error} onRetry={q.reload}>
        {d && c ? (
          <>
            <h3 className="text-[18px] font-semibold">
              Permintaan dan persetujuan: {c.name} <span className="font-normal text-ink-2">{c.email}</span>
            </h3>
            <p className="text-sm text-ink-2">Email {c.emailVerified ? "terverifikasi" : "belum terverifikasi"}.</p>
            {c.frozenAt ? (
              <p className="mt-1 text-sm font-semibold text-danger">
                Akun dibekukan sejak {fmtDateTime(c.frozenAt)}: {c.frozenReason}
              </p>
            ) : null}
            {!c.anonymizedAt ? (
              <div className="mt-3 flex flex-wrap gap-2">
                <Button onClick={() => open({ kind: "record" })}>Catat permintaan dari kanal lain</Button>
                {c.frozenAt ? <Button onClick={() => open({ kind: "unfreeze" })}>Aktifkan kembali akun</Button> : <Button onClick={() => open({ kind: "freeze" })}>Bekukan akun</Button>}
              </div>
            ) : null}

            <h4 className="mb-1 mt-5 font-semibold">Permintaan ({d.requests.length})</h4>
            {d.requests.length === 0 ? <p className="text-sm text-ink-2">Belum ada permintaan.</p> : null}
            <ul className="divide-y divide-line border-y border-line">
              {d.requests.map((r) => (
                <li key={r.id} className="py-3">
                  <div className="flex flex-wrap items-center gap-2">
                    <span className="font-semibold">{requestKindLabel[r.kind]}</span>
                    <Badge status={requestBadge[r.status]}>{requestStatusLabel[r.status]}</Badge>
                    {r.outcome ? <span className="text-sm">{requestOutcomeLabel[r.outcome]}</span> : null}
                    {r.overdue ? <span className="text-sm font-semibold text-danger">Lewat tenggat</span> : null}
                  </div>
                  <p className="text-sm text-ink-2">
                    {channelLabel[r.channel]} · diajukan {fmtDateTime(r.createdAt)} · tenggat {fmtDateTime(r.dueAt)}
                    {r.closedAt ? ` · ditutup ${fmtDateTime(r.closedAt)}` : ""}
                  </p>
                  {r.verificationNote ? <p className="text-sm">Verifikasi: {r.verificationNote}</p> : null}
                  <p className="mt-1 whitespace-pre-line text-[15px]">{r.detail}</p>
                  {r.response ? <p className="mt-1 whitespace-pre-line text-sm">Tanggapan: {r.response}</p> : null}
                  {r.status === "submitted" || r.status === "in_progress" ? (
                    <div className="mt-2 flex flex-wrap gap-2">
                      {r.status === "submitted" ? <Button onClick={() => start(r)}>Mulai proses</Button> : null}
                      <Button variant={r.kind === "erasure" ? "danger" : "primary"} onClick={() => open({ kind: "complete", req: r })}>
                        {r.kind === "erasure" ? "Penuhi dan anonimkan" : "Tandai dipenuhi"}
                      </Button>
                      <Button onClick={() => open({ kind: "reject", req: r })}>Tolak dengan alasan</Button>
                    </div>
                  ) : null}
                </li>
              ))}
            </ul>

            <h4 className="mb-1 mt-5 font-semibold">Persetujuan</h4>
            <ul className="text-sm">
              {(["privacy_notice", "whatsapp", "talent_pool"] as const).map((p) => {
                const x = latest.get(p);
                return (
                  <li key={p} className="py-1">
                    {consentPurposeLabel[p]}: {x ? `${x.granted ? "disetujui" : "tidak / dicabut"} sejak ${fmtDateTime(x.createdAt)} (versi ${x.version})` : "belum pernah disetujui"}
                  </li>
                );
              })}
            </ul>
            {d.consents.length ? (
              <details className="mt-1">
                <summary className="inline-flex min-h-11 cursor-pointer items-center font-medium text-primary">Consent log ({d.consents.length})</summary>
                <ul className="text-sm">
                  {d.consents.map((x, i) => (
                    <li key={i} className="py-1">
                      {fmtDateTime(x.createdAt)}: {consentPurposeLabel[x.purpose]} {x.granted ? "disetujui" : "dicabut"} (versi {x.version}, {consentSourceLabel[x.source]})
                    </li>
                  ))}
                </ul>
              </details>
            ) : null}
            {!c.anonymizedAt ? <NikCorrectionSection basePath={`/candidates/${id}/nik-corrections`} /> : null}
          </>
        ) : null}
      </PageState>

      <Dialog
        open={!!dlg}
        onOpenChange={(o) => !o && setDlg(null)}
        title={title}
        description={
          erasure
            ? "Data pribadi kandidat dianonimkan permanen di transaksi yang sama. Tidak dapat dibatalkan. Ditolak bila kandidat dalam legal hold atau masih punya lamaran aktif."
            : dlg?.kind === "complete" && dlg.req.kind === "access"
              ? "Kandidat dapat mengunduh salinan datanya di portal selama 7 hari."
              : dlg?.kind === "freeze"
                ? "Sesi kandidat dicabut dan login ditolak sampai akun diaktifkan kembali. Data tidak dihapus."
                : undefined
        }
      >
        {err ? <Alert tone="danger">{Object.values(err.fieldErrors)[0] ?? err.message}</Alert> : null}
        <div className="flex flex-col gap-3">
          {dlg?.kind === "complete" && !erasure ? (
            <Field label="Hasil" required>
              {({ id: fid }) => (
                <Select id={fid} value={outcome} onChange={(e) => setOutcome(e.target.value as typeof outcome)}>
                  <option value="fulfilled">Dipenuhi</option>
                  <option value="partially_fulfilled">Dipenuhi sebagian</option>
                </Select>
              )}
            </Field>
          ) : null}
          {dlg?.kind === "record" ? (
            <Field label="Jenis permintaan" required>
              {({ id: fid }) => (
                <Select id={fid} value={kind} onChange={(e) => setKind(e.target.value as Kind | "")}>
                  <option value="">Pilih jenis</option>
                  {(Object.keys(requestKindLabel) as Kind[]).map((k) => (
                    <option key={k} value={k}>
                      {requestKindLabel[k]}
                    </option>
                  ))}
                </Select>
              )}
            </Field>
          ) : null}
          <Field
            label={dlg?.kind === "record" ? "Uraian permintaan" : dlg?.kind === "freeze" || dlg?.kind === "unfreeze" ? "Alasan" : "Tanggapan untuk kandidat"}
            required
            hint={dlg?.kind === "complete" || dlg?.kind === "reject" ? "Dibaca kandidat di portal. Jangan memuat data pribadi pihak lain." : undefined}
          >
            {({ id: fid, describedBy }) => <Textarea id={fid} aria-describedby={describedBy} value={text} onChange={(e) => setText(e.target.value)} />}
          </Field>
          {dlg?.kind === "record" ? (
            <Field label="Catatan verifikasi pemohon" required hint="Kanal permintaan dan dokumen yang diperiksa, misalnya surat bertanda tangan dan KTP di kantor HR.">
              {({ id: fid, describedBy }) => <Textarea id={fid} aria-describedby={describedBy} value={note} onChange={(e) => setNote(e.target.value)} />}
            </Field>
          ) : null}
          {erasure && c ? (
            <Field label={`Ketik ulang email ${c.email}`} required>
              {({ id: fid }) => <Input id={fid} value={confirm} autoComplete="off" onChange={(e) => setConfirm(e.target.value)} />}
            </Field>
          ) : null}
        </div>
        <div className="mt-4 flex justify-end gap-2">
          <Button onClick={() => setDlg(null)}>Batal</Button>
          <Button variant={erasure || dlg?.kind === "freeze" ? "danger" : "primary"} busy={busy} onClick={submit}>
            {erasure ? "Anonimkan permanen" : dlg?.kind === "reject" ? "Tolak permintaan" : "Simpan"}
          </Button>
        </div>
      </Dialog>
    </section>
  );
}
