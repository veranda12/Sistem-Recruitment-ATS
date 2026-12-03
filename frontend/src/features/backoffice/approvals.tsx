import { useState } from "react";
import { Link } from "react-router";
import { ApiError, post, type Schemas } from "../../lib/api";
import { fmtDateTime } from "../../lib/format";
import { useSession } from "../../lib/session";
import { useQuery } from "../../lib/useQuery";
import { Alert, Badge, Button, Dialog, Field, Input, PageHeader, PageState, Select, Textarea, useToast } from "../../ui";

// Pekerjaan 2-3 (BRD 4.4): antrean persetujuan dengan SLA dan eskalasi, serta delegasi kewenangan.

type Queue = Schemas["ApprovalQueue"];
type Item = Schemas["ApprovalQueueItem"];
type Delegation = Schemas["ApprovalDelegationItem"];

const kindLabel: Record<Item["kind"], string> = {
  application: "Lamaran",
  requisition: "PTK",
  requisition_amendment: "Amandemen PTK",
  history_review: "Need Review",
  objection: "Keberatan",
  offer: "Offering",
  nik_correction: "Koreksi NIK",
};

/** Status SLA berteks (bukan warna saja). now = jam server dari respons agar tidak bergantung jam perangkat. */
function slaStatus(it: Item, now: string): { badge: string; text: string } {
  if (it.breached) return { badge: "rejected", text: "Lewat SLA, dieskalasi" };
  if (!it.dueAt) return { badge: "closed", text: "Tanpa SLA (diajukan sebelum fitur SLA)" };
  const ms = new Date(it.dueAt).getTime() - new Date(now).getTime();
  if (ms <= 0) return { badge: "rejected", text: "Lewat batas waktu" };
  const h = Math.floor(ms / 3_600_000);
  return h < 24 ? { badge: "draft", text: `Sisa ${Math.max(h, 1)} jam` } : { badge: "active", text: `Sisa ${Math.floor(h / 24)} hari ${h % 24} jam` };
}

export function ApprovalsPage() {
  const q = useQuery<Queue>("/approvals/queue");
  const [tab, setTab] = useState<"mine" | "escalated">("mine");
  const d = q.data;
  const list = tab === "mine" ? d?.items : d?.escalated;
  return (
    <div className="max-w-5xl">
      <PageHeader
        title="Persetujuan"
        subtitle="Lamaran di tahap persetujuan dan PTK yang menunggu keputusan. Lewat batas waktu hanya memicu pengingat dan eskalasi; tidak ada yang diloloskan atau ditolak otomatis."
      />
      {d?.canEscalation ? (
        <nav aria-label="Jenis antrean" className="mb-4 flex gap-2">
          <Button variant={tab === "mine" ? "primary" : "secondary"} aria-pressed={tab === "mine"} onClick={() => setTab("mine")}>
            Perlu keputusan saya ({d.items.length})
          </Button>
          <Button variant={tab === "escalated" ? "primary" : "secondary"} aria-pressed={tab === "escalated"} onClick={() => setTab("escalated")}>
            Tereskalasi ({d.escalated.length})
          </Button>
        </nav>
      ) : null}
      {tab === "escalated" ? (
        <div className="mb-4">
          <Alert tone="info">
            Anda menerima eskalasi karena persetujuan ini melewati batas waktu. Hubungi penyetuju, atau buat delegasi atas nama penyetuju yang
            berhalangan di halaman <Link to="/staf/delegasi" className="text-primary underline">Delegasi</Link>.
          </Alert>
        </div>
      ) : null}
      <PageState
        loading={q.loading}
        error={q.error}
        onRetry={q.reload}
        empty={list?.length === 0}
        emptyText={tab === "mine" ? "Tidak ada persetujuan yang menunggu keputusan Anda." : "Tidak ada persetujuan yang tereskalasi."}
      >
        <ul className="divide-y divide-line border-y border-line">
          {list?.map((it) => <QueueRow key={`${it.kind}-${it.id}`} it={it} now={d?.now ?? new Date().toISOString()} onDone={q.reload} />)}
        </ul>
      </PageState>
    </div>
  );
}

function QueueRow({ it, now, onDone }: { it: Item; now: string; onDone: () => void }) {
  const s = slaStatus(it, now);
  const delegated = it.capacities.filter((c) => c.onBehalfOf);
  return (
    <li className="py-4">
      <div className="flex flex-wrap items-center gap-2">
        <Badge status={s.badge}>{s.text}</Badge>
        <span className="text-sm text-ink-2">{kindLabel[it.kind]}</span>
      </div>
      <p className="mt-1 font-semibold">
        {it.kind === "application" || it.kind === "history_review" || it.kind === "offer" || (it.kind === "nik_correction" && it.applicationId) ? (
          <Link to={`/staf/lamaran/${it.kind === "application" ? it.id : it.applicationId}`} className="text-primary hover:underline">
            {it.subtitle} · {it.title}
          </Link>
        ) : it.kind === "objection" ? (
          <Link to="/staf/keberatan" className="text-primary hover:underline">
            {it.subtitle} · {it.title}
          </Link>
        ) : (
          it.title
        )}
      </p>
      <p className="text-sm text-ink-2">
        {it.unitName} · {it.stageName}
        {it.kind === "requisition" || it.kind === "requisition_amendment" ? ` · diajukan ${it.subtitle}` : ""} · masuk {fmtDateTime(it.enteredAt)}
        {it.dueAt ? ` · batas ${fmtDateTime(it.dueAt)} (${it.slaHours} jam)` : ""}
      </p>
      {delegated.length > 0 ? <p className="mt-1 text-sm">Dapat Anda putuskan atas nama: {delegated.map((c) => c.name).join(", ")} (delegasi)</p> : null}
      {(it.kind === "requisition" || it.kind === "requisition_amendment") && it.capacities.length > 0 ? <RequisitionDecision it={it} onDone={onDone} /> : null}
      {it.kind === "nik_correction" && it.nikCorrection ? <NikDecision it={it} d={it.nikCorrection} onDone={onDone} /> : null}
    </li>
  );
}

/** Koreksi NIK (2-10b): diputus orang lain selain pengaju. NIK lengkap tidak pernah dikirim ke peramban. */
function NikDecision({ it, d, onDone }: { it: Item; d: Schemas["NikQueueDetail"]; onDone: () => void }) {
  const toast = useToast();
  const [note, setNote] = useState("");
  const [err, setErr] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  const act = async (action: "approve" | "reject") => {
    setBusy(true);
    setErr(null);
    try {
      const out = await post<{ reconciliation: Schemas["NikReconciliation"] }>(`/nik-corrections/${it.id}/${action}`, { expectedVersion: it.version, note });
      const opened = out.reconciliation.reviewsOpened ?? 0;
      toast(
        "success",
        action === "reject" ? "Koreksi NIK ditolak." : opened > 0 ? `Koreksi NIK disetujui. NIK baru cocok data eks-karyawan; ${opened} lamaran masuk Need Review.` : "Koreksi NIK disetujui.",
      );
      onDone();
    } catch (e) {
      setErr(e as ApiError);
    } finally {
      setBusy(false);
    }
  };
  return (
    <div className="mt-2 flex flex-col gap-2">
      <p className="text-sm">
        NIK {d.oldNikMasked} menjadi <span className="font-semibold">{d.newNikMasked}</span> · diajukan {d.requestedByName}
      </p>
      <p className="text-sm">Alasan: {d.reason}</p>
      <p className="text-sm">Bukti diperiksa: {d.evidenceNote}</p>
      {err ? <Alert tone="danger">{Object.values(err.fieldErrors)[0] ?? err.message}</Alert> : null}
      <div className="flex flex-wrap items-center gap-2">
        <Input aria-label={`Catatan keputusan untuk ${it.title}`} className="max-w-xs" value={note} onChange={(e) => setNote(e.target.value)} placeholder="Catatan (wajib bila menolak)" />
        <Button variant="primary" busy={busy} onClick={() => act("approve")}>
          Setujui koreksi
        </Button>
        <Button busy={busy} onClick={() => act("reject")}>
          Tolak
        </Button>
      </div>
    </div>
  );
}

/** Keputusan PTK dan amandemennya langsung dari antrean (rincian lengkap di halaman Permintaan tenaga kerja). */
function RequisitionDecision({ it, onDone }: { it: Item; onDone: () => void }) {
  const toast = useToast();
  const [note, setNote] = useState("");
  const [cap, setCap] = useState(it.capacities.some((c) => c.onBehalfOf === null) ? "" : (it.capacities[0]?.onBehalfOf ?? ""));
  const [err, setErr] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  const act = async (action: "approve" | "reject") => {
    setBusy(true);
    setErr(null);
    try {
      const amend = it.kind === "requisition_amendment";
      const out = await post<{ status: string }>(`${amend ? "/requisition-amendments" : "/requisitions"}/${it.id}/${action}`, { version: it.version, note, onBehalfOf: cap || null });
      const what = amend ? "Amandemen" : "PTK";
      toast("success", action === "reject" ? `${what} ditolak.` : out.status === "submitted" ? "Level ini disetujui; menunggu level berikutnya." : `${what} disetujui.`);
      onDone();
    } catch (e) {
      setErr(e as ApiError);
    } finally {
      setBusy(false);
    }
  };
  return (
    <div className="mt-2 flex flex-col gap-2">
      {err ? <Alert tone="danger">{Object.values(err.fieldErrors)[0] ?? err.message}</Alert> : null}
      <div className="flex flex-wrap items-center gap-2">
        {it.capacities.length > 1 ? (
          <Select aria-label={`Memutus sebagai untuk ${it.title}`} className="max-w-xs" value={cap} onChange={(e) => setCap(e.target.value)}>
            {it.capacities.map((c) => (
              <option key={c.onBehalfOf ?? "self"} value={c.onBehalfOf ?? ""}>
                {c.onBehalfOf ? `Atas nama ${c.name}` : `Diri sendiri (${c.name})`}
              </option>
            ))}
          </Select>
        ) : null}
        <Input aria-label={`Catatan keputusan untuk ${it.title}`} className="max-w-xs" value={note} onChange={(e) => setNote(e.target.value)} placeholder="Catatan keputusan" />
        <Button variant="primary" busy={busy} onClick={() => act("approve")}>
          Setujui
        </Button>
        <Button busy={busy} onClick={() => act("reject")}>
          Tolak
        </Button>
      </div>
    </div>
  );
}

// ---- Delegasi

const scopeLabel: Record<Delegation["scopeKind"], string> = { all: "Semua (lamaran, PTK, review histori)", application: "Persetujuan lamaran", requisition: "Persetujuan PTK", history_review: "Review histori (Need Review)" };
const statusText: Record<Delegation["status"], string> = { scheduled: "Terjadwal", active: "Aktif", expired: "Berakhir", revoked: "Dicabut" };
const statusBadge: Record<Delegation["status"], string> = { scheduled: "draft", active: "active", expired: "closed", revoked: "withdrawn" };

/** datetime-local (zona perangkat) <-> ISO. */
const toLocal = (d: Date) => new Date(d.getTime() - d.getTimezoneOffset() * 60_000).toISOString().slice(0, 16);
const toIso = (v: string) => (v ? new Date(v).toISOString() : "");

export function DelegationsPage() {
  const { session, can } = useSession();
  const [all, setAll] = useState(false);
  const q = useQuery<{ items: Delegation[]; canManage: boolean }>(all ? "/approvals/delegations?all=true" : "/approvals/delegations");
  const [open, setOpen] = useState(false);
  const [revoking, setRevoking] = useState<Delegation | null>(null);
  const me = session?.user.id;
  const canCreate = can("approvals.decide") || can("requisitions.approve") || can("requisitions.approve_mgmt") || can("approvals.delegate_manage");
  return (
    <div className="max-w-5xl">
      <PageHeader
        title="Delegasi persetujuan"
        subtitle="Saat berhalangan, serahkan kewenangan persetujuan Anda kepada rekan untuk periode tertentu (paling lama 90 hari). Keputusan penerima tercatat atas nama Anda."
        actions={canCreate ? <Button variant="primary" onClick={() => setOpen(true)}>Buat delegasi</Button> : null}
      />
      {q.data?.canManage ? (
        <label className="mb-4 flex min-h-11 items-center gap-2">
          <input type="checkbox" className="size-5" checked={all} onChange={(e) => setAll(e.target.checked)} />
          Tampilkan semua delegasi di organisasi
        </label>
      ) : null}
      <PageState loading={q.loading} error={q.error} onRetry={q.reload} empty={q.data?.items.length === 0} emptyText="Belum ada delegasi.">
        <ul className="divide-y divide-line border-y border-line">
          {q.data?.items.map((d) => {
            const mine = d.delegatorUserId === me || d.delegateUserId === me || d.createdBy === me;
            return (
              <li key={d.id} className="py-4">
                <div className="flex flex-wrap items-center gap-2">
                  <Badge status={statusBadge[d.status]}>{statusText[d.status]}</Badge>
                  <span className="font-semibold">
                    {d.delegatorName} kepada {d.delegateName}
                  </span>
                </div>
                <p className="text-sm text-ink-2">
                  {scopeLabel[d.scopeKind]}
                  {d.unitName ? ` · unit ${d.unitName}` : " · semua unit pemberi"} · {fmtDateTime(d.startsAt)} sampai {fmtDateTime(d.endsAt)}
                  {d.createdBy !== d.delegatorUserId ? ` · dibuat ${d.createdByName}` : ""}
                </p>
                <p className="text-sm">Alasan: {d.reason}</p>
                {d.revokeReason ? <p className="text-sm">Alasan pencabutan: {d.revokeReason}</p> : null}
                {(d.status === "active" || d.status === "scheduled") && (mine || q.data?.canManage) ? (
                  <Button size="sm" className="mt-2" onClick={() => setRevoking(d)}>
                    Cabut delegasi
                  </Button>
                ) : null}
              </li>
            );
          })}
        </ul>
      </PageState>
      {open ? <CreateDelegationDialog onClose={() => setOpen(false)} onDone={q.reload} /> : null}
      {revoking ? <RevokeDialog d={revoking} onClose={() => setRevoking(null)} onDone={q.reload} /> : null}
    </div>
  );
}

function CreateDelegationDialog({ onClose, onDone }: { onClose: () => void; onDone: () => void }) {
  const { session, can } = useSession();
  const toast = useToast();
  const staff = useQuery<{ items: { id: string; displayName: string }[] }>("/approvals/delegate-candidates");
  const org = useQuery<{ units: { code: string; name: string }[] }>("/org");
  const manager = can("approvals.delegate_manage");
  const now = new Date();
  const [f, setF] = useState({
    delegatorUserId: "",
    delegateUserId: "",
    scopeKind: can("approvals.decide") ? "application" : "requisition",
    unitCode: "",
    startsAt: toLocal(now),
    endsAt: toLocal(new Date(now.getTime() + 7 * 86_400_000)),
    reason: "",
  });
  const [err, setErr] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  const set = (k: keyof typeof f, v: string) => setF((x) => ({ ...x, [k]: v }));
  const save = async () => {
    setBusy(true);
    setErr(null);
    try {
      await post("/approvals/delegations", {
        ...f,
        // Kosong dikirim null (bukan "") agar server membalas pesan per kolom, bukan galat format UUID.
        delegateUserId: f.delegateUserId || null,
        delegatorUserId: f.delegatorUserId || null,
        startsAt: toIso(f.startsAt),
        endsAt: toIso(f.endsAt),
      });
      toast("success", "Delegasi dibuat dan tercatat di audit.");
      onDone();
      onClose();
    } catch (e) {
      setErr(e as ApiError);
    } finally {
      setBusy(false);
    }
  };
  const fe = err?.fieldErrors ?? {};
  return (
    <Dialog open onOpenChange={(o) => !o && onClose()} title="Buat delegasi" description="Penerima dapat memutus atas nama pemberi selama periode ini. Pencabutan berlaku seketika.">
      {err && Object.keys(fe).length === 0 ? <Alert tone="danger">{err.message}</Alert> : null}
      <div className="flex flex-col gap-3">
        {manager ? (
          <Field label="Pemberi delegasi" hint="Pengelola dapat mendelegasikan atas nama penyetuju yang berhalangan, tetapi tidak kepada dirinya sendiri." error={fe.delegatorUserId}>
            {({ id, invalid }) => (
              <Select id={id} invalid={invalid} value={f.delegatorUserId} onChange={(e) => set("delegatorUserId", e.target.value)}>
                <option value="">Saya sendiri</option>
                {staff.data?.items
                  .filter((s) => s.id !== session?.user.id)
                  .map((s) => (
                    <option key={s.id} value={s.id}>
                      {s.displayName}
                    </option>
                  ))}
              </Select>
            )}
          </Field>
        ) : null}
        <Field label="Penerima delegasi" required error={fe.delegateUserId}>
          {({ id, invalid }) => (
            <Select id={id} invalid={invalid} value={f.delegateUserId} onChange={(e) => set("delegateUserId", e.target.value)}>
              <option value="">Pilih staf</option>
              {staff.data?.items
                .filter((s) => s.id !== (f.delegatorUserId || session?.user.id))
                .map((s) => (
                  <option key={s.id} value={s.id}>
                    {s.displayName}
                  </option>
                ))}
            </Select>
          )}
        </Field>
        <Field label="Ruang lingkup" required error={fe.scopeKind}>
          {({ id, invalid }) => (
            <Select id={id} invalid={invalid} value={f.scopeKind} onChange={(e) => set("scopeKind", e.target.value)}>
              {Object.entries(scopeLabel).map(([k, v]) => (
                <option key={k} value={k}>
                  {v}
                </option>
              ))}
            </Select>
          )}
        </Field>
        <Field label="Batasi ke unit" error={fe.unitCode}>
          {({ id, invalid }) => (
            <Select id={id} invalid={invalid} value={f.unitCode} onChange={(e) => set("unitCode", e.target.value)}>
              <option value="">Semua unit dalam kewenangan pemberi</option>
              {org.data?.units.map((u) => (
                <option key={u.code} value={u.code}>
                  {u.name}
                </option>
              ))}
            </Select>
          )}
        </Field>
        <Field label="Mulai" required error={fe.startsAt}>
          {({ id, invalid }) => <Input id={id} invalid={invalid} type="datetime-local" value={f.startsAt} onChange={(e) => set("startsAt", e.target.value)} />}
        </Field>
        <Field label="Berakhir" required hint="Paling lama 90 hari setelah mulai." error={fe.endsAt}>
          {({ id, invalid }) => <Input id={id} invalid={invalid} type="datetime-local" value={f.endsAt} onChange={(e) => set("endsAt", e.target.value)} />}
        </Field>
        <Field label="Alasan" required hint="Contoh: cuti tahunan 2 sampai 9 Desember." error={fe.reason}>
          {({ id, invalid }) => <Textarea id={id} invalid={invalid} maxLength={500} value={f.reason} onChange={(e) => set("reason", e.target.value)} />}
        </Field>
      </div>
      <div className="mt-4 flex justify-end gap-2">
        <Button onClick={onClose}>Batal</Button>
        <Button variant="primary" busy={busy} onClick={save}>
          Simpan delegasi
        </Button>
      </div>
    </Dialog>
  );
}

function RevokeDialog({ d, onClose, onDone }: { d: Delegation; onClose: () => void; onDone: () => void }) {
  const toast = useToast();
  const [reason, setReason] = useState("");
  const [err, setErr] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  const save = async () => {
    setBusy(true);
    setErr(null);
    try {
      await post(`/approvals/delegations/${d.id}/revoke`, { reason });
      toast("success", "Delegasi dicabut.");
      onDone();
      onClose();
    } catch (e) {
      setErr(e as ApiError);
    } finally {
      setBusy(false);
    }
  };
  return (
    <Dialog open onOpenChange={(o) => !o && onClose()} title="Cabut delegasi?" description={`${d.delegatorName} kepada ${d.delegateName}. Penerima langsung kehilangan kewenangan ini.`}>
      {err && !err.fieldErrors.reason ? <Alert tone="danger">{err.message}</Alert> : null}
      <Field label="Alasan pencabutan" required error={err?.fieldErrors.reason}>
        {({ id, invalid }) => <Textarea id={id} invalid={invalid} maxLength={500} value={reason} onChange={(e) => setReason(e.target.value)} />}
      </Field>
      <div className="mt-4 flex justify-end gap-2">
        <Button onClick={onClose}>Batal</Button>
        <Button variant="danger" busy={busy} onClick={save}>
          Cabut
        </Button>
      </div>
    </Dialog>
  );
}
