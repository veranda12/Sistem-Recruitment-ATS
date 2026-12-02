import { useState } from "react";
import { Link, useParams } from "react-router";
import { ApiError, post, type Schemas } from "../../lib/api";
import { fmtDateTime } from "../../lib/format";
import { useSession } from "../../lib/session";
import { useQuery } from "../../lib/useQuery";
import { Alert, Button, Dialog, Field, Input, PageHeader, PageState, Select, Textarea, useToast } from "../../ui";
import { devicePolicyLabel } from "../exam/device";
import { RichText } from "../exam/RichText";

type Schedule = {
  id: string;
  name: string;
  opensAt: string;
  closesAt: string;
  devicePolicy: Schemas["DevicePolicy"];
  pinRequired: boolean;
  attendanceRequired: boolean;
  packageKey: string;
  packageName: string;
  participantCount: number;
};
type MonitorSchedule = Omit<Schedule, "participantCount"> & {
  durationMinutes: number;
  passScore: number;
  pinExpiresAt: string | null;
  pinIssuedAt: string | null;
};
type Participant = {
  participantId: string;
  participantStatus: string;
  extraMinutes: number;
  candidateName: string;
  attemptId: string | null;
  attemptStatus: string | null;
  startedAt: string | null;
  deadlineAt: string | null;
  lastSeenAt: string | null;
  revision: number | null;
  answered: number;
  totalItems: number;
  score: number | null;
  essayPending: number | null;
  resultStatus: string | null;
  passed: boolean | null;
  reviewRequired: boolean | null;
  attendedAt: string | null;
  attendanceMethod: "qr" | "manual" | null;
  activity: Record<string, { count: number; totalMs: number }>;
};

// Log perilaku (tanpa kamera): catatan untuk panitia, bukan bukti kecurangan dengan sendirinya.
const activityLabel: Record<string, string> = {
  tab_hidden: "Pindah tab",
  window_blur: "Keluar jendela",
  copy: "Salin",
  paste: "Tempel",
  offline: "Koneksi putus",
  tab_visible: "Kembali ke tab",
  online: "Tersambung lagi",
  fullscreen_enter: "Masuk layar penuh",
  fullscreen_exit: "Keluar layar penuh",
};
const summaryKinds = ["tab_hidden", "window_blur", "paste", "copy", "offline", "fullscreen_exit"];

function activitySummary(a: Participant["activity"]): string {
  const parts = summaryKinds
    .filter((k) => a[k]?.count)
    .map((k) => {
      const away = k === "tab_hidden" && a.tab_visible?.totalMs ? ` (${Math.round(a.tab_visible.totalMs / 60000)} mnt)` : "";
      return `${activityLabel[k]} ${a[k]!.count}x${away}`;
    });
  return parts.join(", ") || "Tidak ada catatan";
}

type ActivityEvent = { clientSeq: number; kind: string; occurredAt: string; durationMs: number | null; receivedAt: string };

function ActivityDialog({ attemptId, name, onClose }: { attemptId: string; name: string; onClose: () => void }) {
  const q = useQuery<{ items: ActivityEvent[]; startedAt: string }>(`/exam-attempts/${attemptId}/activity`);
  return (
    <Dialog open onOpenChange={(o) => !o && onClose()} title={`Catatan perilaku: ${name}`} description="Waktu dari perangkat peserta (perkiraan). Catatan ini bukan bukti kecurangan dengan sendirinya.">
      <PageState loading={q.loading} error={q.error} onRetry={q.reload} empty={q.data?.items.length === 0} emptyText="Tidak ada catatan.">
        <ol className="max-h-80 overflow-y-auto text-[15px]">
          {q.data?.items.map((e) => (
            <li key={e.clientSeq} className="flex justify-between gap-3 border-b border-line py-1.5">
              <span>
                {activityLabel[e.kind] ?? e.kind}
                {e.durationMs ? <span className="text-ink-2"> · setelah {Math.max(1, Math.round(e.durationMs / 1000))} detik</span> : null}
              </span>
              <span className="tabular-nums text-ink-2">{fmtDateTime(e.occurredAt)}</span>
            </li>
          ))}
        </ol>
      </PageState>
      <div className="mt-4 flex justify-end">
        <Button onClick={onClose}>Tutup</Button>
      </div>
    </Dialog>
  );
}

const pStatus: Record<string, string> = { invited: "Belum mulai", started: "Mengerjakan", submitted: "Sudah kirim", expired: "Waktu habis", cancelled: "Dibatalkan" };
const rStatus: Record<string, string> = { pending: "Menunggu penilaian esai", graded: "Siap dirilis", released: "Dirilis" };

function scheduleRules(s: { devicePolicy: string; pinRequired: boolean; attendanceRequired: boolean }): string {
  return [devicePolicyLabel[s.devicePolicy] ?? s.devicePolicy, s.pinRequired ? "memerlukan PIN sesi" : "", s.attendanceRequired ? "wajib hadir (kartu peserta)" : ""].filter(Boolean).join(" · ");
}

export function SchedulesPage() {
  const q = useQuery<{ items: Schedule[] }>("/exam-schedules");
  const [createOpen, setCreateOpen] = useState(false);
  return (
    <div>
      <PageHeader title="Jadwal ujian" actions={<Button variant="primary" onClick={() => setCreateOpen(true)}>Buat jadwal</Button>} />
      <PageState loading={q.loading} error={q.error} onRetry={q.reload} empty={q.data?.items.length === 0} emptyText="Belum ada jadwal ujian.">
        <ul className="divide-y divide-line border-y border-line">
          {q.data?.items.map((s) => (
            <li key={s.id} className="flex flex-wrap items-center justify-between gap-2 py-4">
              <div>
                <Link to={`/staf/ujian/${s.id}`} className="text-[17px] font-semibold text-primary hover:underline">
                  {s.name}
                </Link>
                <p className="text-sm text-ink-2">
                  {s.packageName} · {fmtDateTime(s.opensAt)} sampai {fmtDateTime(s.closesAt)}
                </p>
                <p className="text-sm text-ink-2">{scheduleRules(s)}</p>
              </div>
              <span className="text-sm text-ink-2">{s.participantCount} peserta</span>
            </li>
          ))}
        </ul>
      </PageState>
      {createOpen ? <CreateScheduleDialog onClose={() => setCreateOpen(false)} onCreated={q.reload} /> : null}
    </div>
  );
}

type PackageRow = { key: string; name: string; latestVersionNo: number | null; durationMinutes: number | null };

/** Jadwal memakai versi paket terbit terbaru. Waktu diisi menurut zona perangkat staf dan dikirim sebagai waktu absolut. */
function CreateScheduleDialog({ onClose, onCreated }: { onClose: () => void; onCreated: () => void }) {
  const pk = useQuery<{ packages: PackageRow[] }>("/exam-banks");
  const toast = useToast();
  const [f, setF] = useState({ packageKey: "", name: "", opensAt: "", closesAt: "", maxAttempts: "1", devicePolicy: "any", pinRequired: false, attendanceRequired: false });
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState<ApiError | null>(null);
  const published = (pk.data?.packages ?? []).filter((p) => p.latestVersionNo);
  const set = (k: keyof typeof f, v: string | boolean) => setF({ ...f, [k]: v });
  const iso = (v: string) => (v ? new Date(v).toISOString() : "");
  const submit = async () => {
    setBusy(true);
    setErr(null);
    try {
      await post(`/exam-schedules`, {
        packageKey: f.packageKey,
        name: f.name,
        opensAt: iso(f.opensAt),
        closesAt: iso(f.closesAt),
        maxAttempts: Number(f.maxAttempts) || 1,
        devicePolicy: f.devicePolicy,
        pinRequired: f.pinRequired,
        attendanceRequired: f.attendanceRequired,
      });
      toast("success", "Jadwal ujian dibuat.");
      onCreated();
      onClose();
    } catch (e) {
      setErr(e as ApiError);
    } finally {
      setBusy(false);
    }
  };
  const fe = err?.fieldErrors ?? {};
  return (
    <Dialog open onOpenChange={(o) => !o && onClose()} title="Buat jadwal ujian" description="Perubahan bank soal setelah jadwal dibuat tidak memengaruhi jadwal ini.">
      {err && !Object.keys(fe).length ? <Alert tone="danger">{err.message}</Alert> : null}
      <PageState loading={pk.loading} error={pk.error} empty={published.length === 0} emptyText="Belum ada paket ujian yang terbit.">
        <div className="grid gap-3 sm:grid-cols-2">
          <Field label="Paket ujian" required error={fe.packageKey}>
            {({ id, describedBy, invalid }) => (
              <Select id={id} aria-describedby={describedBy} invalid={invalid} value={f.packageKey} onChange={(e) => set("packageKey", e.target.value)}>
                <option value="">Pilih paket</option>
                {published.map((p) => (
                  <option key={p.key} value={p.key}>
                    {p.name} (versi {p.latestVersionNo}, {p.durationMinutes} menit)
                  </option>
                ))}
              </Select>
            )}
          </Field>
          <Field label="Nama jadwal" required error={fe.name}>
            {({ id, describedBy, invalid }) => <Input id={id} aria-describedby={describedBy} invalid={invalid} value={f.name} onChange={(e) => set("name", e.target.value)} />}
          </Field>
          <Field label="Dibuka" required error={fe.opensAt}>
            {({ id, describedBy, invalid }) => <Input id={id} aria-describedby={describedBy} invalid={invalid} type="datetime-local" value={f.opensAt} onChange={(e) => set("opensAt", e.target.value)} />}
          </Field>
          <Field label="Ditutup" required error={fe.closesAt}>
            {({ id, describedBy, invalid }) => <Input id={id} aria-describedby={describedBy} invalid={invalid} type="datetime-local" value={f.closesAt} onChange={(e) => set("closesAt", e.target.value)} />}
          </Field>
          <Field label="Kesempatan mengerjakan" hint="1 sampai 5." error={fe.maxAttempts}>
            {({ id, describedBy, invalid }) => <Input id={id} aria-describedby={describedBy} invalid={invalid} inputMode="numeric" value={f.maxAttempts} onChange={(e) => set("maxAttempts", e.target.value)} />}
          </Field>
          <Field label="Perangkat peserta" required error={fe.devicePolicy} hint="Deteksi berasal dari browser dan dapat dipalsukan; gunakan bersama pengawasan.">
            {({ id, describedBy, invalid }) => (
              <Select id={id} aria-describedby={describedBy} invalid={invalid} value={f.devicePolicy} onChange={(e) => set("devicePolicy", e.target.value)}>
                <option value="any">{devicePolicyLabel.any}</option>
                <option value="desktop_only">{devicePolicyLabel.desktop_only}</option>
              </Select>
            )}
          </Field>
        </div>
        <label className="mt-3 flex min-h-11 items-center gap-3">
          <input type="checkbox" className="h-5 w-5" checked={f.pinRequired} onChange={(e) => set("pinRequired", e.target.checked)} />
          Peserta wajib memasukkan PIN sesi dari pengawas untuk mulai
        </label>
        <label className="mt-1 flex min-h-11 items-center gap-3">
          <input type="checkbox" className="h-5 w-5" checked={f.attendanceRequired} onChange={(e) => set("attendanceRequired", e.target.checked)} />
          Peserta wajib dicatat hadir oleh pengawas (kartu peserta) sebelum mulai
        </label>
      </PageState>
      <div className="mt-4 flex justify-end gap-2">
        <Button onClick={onClose}>Batal</Button>
        <Button variant="primary" busy={busy} disabled={!f.packageKey} onClick={submit}>
          Buat jadwal
        </Button>
      </div>
    </Dialog>
  );
}

type ShownPin = { pin: string; expiresAt: string };

/** Absensi sesi (exams.proctor): ketik atau pindai kode kartu (pemindai USB mengetik lalu Enter). Peserta tanpa kartu dicatat manual beralasan. */
function AttendancePanel({ scheduleId, participants, onChanged }: { scheduleId: string; participants: Participant[]; onChanged: () => void }) {
  const toast = useToast();
  const [code, setCode] = useState("");
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState<ApiError | null>(null);
  const [manualId, setManualId] = useState("");
  const [note, setNote] = useState("");
  const here = participants.filter((p) => p.attendedAt).length;
  const absent = participants.filter((p) => !p.attendedAt);
  const send = async (body: Record<string, string>, ok: (name: string, again: boolean) => string) => {
    setBusy(true);
    setErr(null);
    try {
      const r = await post<{ candidateName: string; alreadyCheckedIn: boolean }>(`/exam-schedules/${scheduleId}/attendance`, body);
      toast(r.alreadyCheckedIn ? "warning" : "success", ok(r.candidateName, r.alreadyCheckedIn));
      setCode("");
      setNote("");
      setManualId("");
      onChanged();
    } catch (e) {
      setErr(e as ApiError);
    } finally {
      setBusy(false);
    }
  };
  const msg = (name: string, again: boolean) => (again ? `${name} sudah tercatat hadir.` : `${name} dicatat hadir.`);
  return (
    <section className="mb-4 rounded-md border border-line p-4" aria-labelledby="judul-hadir">
      <h2 id="judul-hadir" className="text-[18px]">
        Kehadiran
      </h2>
      <p className="mt-1 text-sm text-ink-2">
        {here} dari {participants.length} peserta hadir. Pindai QR kartu peserta atau ketik kodenya, lalu Enter.
      </p>
      {err ? (
        <div className="mt-2">
          <Alert tone="danger">{err.fieldErrors.code ?? err.fieldErrors.note ?? err.message}</Alert>
        </div>
      ) : null}
      <form
        className="mt-3 flex flex-wrap items-end gap-2"
        onSubmit={(e) => {
          e.preventDefault();
          if (code.trim()) void send({ code }, msg);
        }}
      >
        <div className="w-64">
          <Field label="Kode kartu">
            {({ id, describedBy }) => <Input id={id} aria-describedby={describedBy} className="font-mono uppercase" autoComplete="off" value={code} onChange={(e) => setCode(e.target.value)} placeholder="ABCD-EFGH-IJKL" />}
          </Field>
        </div>
        <Button type="submit" variant="primary" busy={busy} disabled={!code.trim()}>
          Catat hadir
        </Button>
      </form>
      {absent.length ? (
        <details className="mt-3">
          <summary className="cursor-pointer text-sm text-primary">Peserta tanpa kartu (check-in manual)</summary>
          <div className="mt-2 flex flex-wrap items-end gap-2">
            <div className="w-64">
              <Field label="Peserta">
                {({ id, describedBy }) => (
                  <Select id={id} aria-describedby={describedBy} value={manualId} onChange={(e) => setManualId(e.target.value)}>
                    <option value="">Pilih peserta</option>
                    {absent.map((p) => (
                      <option key={p.participantId} value={p.participantId}>
                        {p.candidateName}
                      </option>
                    ))}
                  </Select>
                )}
              </Field>
            </div>
            <div className="w-72">
              <Field label="Alasan" hint="Minimal 5 karakter, tercatat di audit.">
                {({ id, describedBy }) => <Input id={id} aria-describedby={describedBy} value={note} onChange={(e) => setNote(e.target.value)} />}
              </Field>
            </div>
            <Button busy={busy} disabled={!manualId || note.trim().length < 5} onClick={() => send({ participantId: manualId, note }, msg)}>
              Catat hadir manual
            </Button>
          </div>
        </details>
      ) : null}
    </section>
  );
}

/** PIN sesi: diterbitkan pengawas (exams.proctor), tampil sekali, berlaku terbatas. Hanya gerbang untuk mulai.
 *  PIN yang baru terbit disimpan di komponen induk: muat ulang monitor memasang ulang panel ini. */
function PinPanel({ schedule, serverNow, onChanged, shown, setShown }: {
  schedule: MonitorSchedule;
  serverNow: number;
  onChanged: () => void;
  shown: ShownPin | null;
  setShown: (p: ShownPin) => void;
}) {
  const [mode, setMode] = useState<"issue" | "extend" | null>(null);
  const [minutes, setMinutes] = useState("10");
  const [reason, setReason] = useState("");
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState<ApiError | null>(null);
  const issued = !!schedule.pinExpiresAt;
  const valid = issued && Date.parse(schedule.pinExpiresAt!) > serverNow;
  const reasonRequired = mode === "extend" || issued;
  const open = (m: "issue" | "extend") => {
    setErr(null);
    setReason("");
    setMinutes("10");
    setMode(m);
  };
  const submit = async () => {
    setBusy(true);
    setErr(null);
    try {
      const body = { minutes: Number(minutes) || 10, reason };
      if (mode === "issue") {
        const r = await post<ShownPin>(`/exam-schedules/${schedule.id}/pin`, body);
        setShown(r);
      }
      if (mode === "extend") await post(`/exam-schedules/${schedule.id}/pin/extend`, body);
      setMode(null);
      onChanged();
    } catch (e) {
      setErr(e as ApiError);
    } finally {
      setBusy(false);
    }
  };
  return (
    <section aria-labelledby="pin-sesi" className="mb-4 rounded-md border border-line p-4">
      <h2 id="pin-sesi" className="text-[17px] font-semibold">
        PIN sesi
      </h2>
      <p className="mt-1 text-sm text-ink-2" role="status">
        {!issued ? "Belum diterbitkan. Peserta belum dapat mulai." : valid ? `Berlaku sampai ${fmtDateTime(schedule.pinExpiresAt!)}.` : `Kedaluwarsa sejak ${fmtDateTime(schedule.pinExpiresAt!)}. Peserta baru belum dapat mulai.`}{" "}
        Peserta yang sudah mulai tidak terpengaruh.
      </p>
      <div className="mt-3 flex flex-wrap gap-2">
        <Button variant={issued ? "secondary" : "primary"} onClick={() => open("issue")}>
          {issued ? "Ganti PIN" : "Terbitkan PIN"}
        </Button>
        {issued ? <Button onClick={() => open("extend")}>Perpanjang PIN</Button> : null}
      </div>
      {shown ? (
        <div className="mt-3">
          <Alert tone="info" title="PIN sesi baru">
            <span className="block text-[28px] font-semibold tracking-[0.3em] tabular-nums">{shown.pin}</span>
            Berlaku sampai {fmtDateTime(shown.expiresAt)}. Tampilkan kepada peserta; PIN tidak dapat dilihat lagi setelah halaman ini ditutup.
          </Alert>
        </div>
      ) : null}
      <Dialog
        open={mode !== null}
        onOpenChange={(o) => !o && setMode(null)}
        title={mode === "extend" ? "Perpanjang PIN sesi" : issued ? "Ganti PIN sesi" : "Terbitkan PIN sesi"}
        description={mode === "extend" ? "Masa berlaku dihitung dari sekarang." : issued ? "PIN lama langsung tidak berlaku." : "PIN tampil sekali setelah diterbitkan."}
      >
        {err && !err.fieldErrors.minutes && !err.fieldErrors.reason ? <Alert tone="danger">{err.message}</Alert> : null}
        <div className="grid gap-3">
          <Field label="Masa berlaku (menit)" required hint="1 sampai 120." error={err?.fieldErrors.minutes}>
            {({ id, describedBy, invalid }) => <Input id={id} aria-describedby={describedBy} invalid={invalid} inputMode="numeric" value={minutes} onChange={(e) => setMinutes(e.target.value)} />}
          </Field>
          <Field label="Alasan" required={reasonRequired} error={err?.fieldErrors.reason}>
            {({ id, describedBy, invalid }) => <Textarea id={id} aria-describedby={describedBy} invalid={invalid} className="min-h-11" value={reason} onChange={(e) => setReason(e.target.value)} />}
          </Field>
        </div>
        <div className="mt-4 flex justify-end gap-2">
          <Button onClick={() => setMode(null)}>Batal</Button>
          <Button variant="primary" busy={busy} onClick={submit}>
            {mode === "extend" ? "Perpanjang" : "Terbitkan"}
          </Button>
        </div>
      </Dialog>
    </section>
  );
}

export function ScheduleMonitor() {
  const { id = "" } = useParams();
  const q = useQuery<{ schedule: MonitorSchedule; participants: Participant[]; serverTime: string; testKind: "" | "kraepelin" | "ketelitian" | "sikap" }>(`/exam-schedules/${id}/monitor`);
  const testLabel = q.data?.testKind === "kraepelin" ? "Kraepelin" : q.data?.testKind === "ketelitian" ? "Ketelitian" : q.data?.testKind === "sikap" ? "Sikap Kerja" : "";
  const apps = useQuery<{ items: Schemas["StaffApplication"][] }>("/applications?stageType=assessment&status=active&limit=100");
  const { can } = useSession();
  const toast = useToast();
  const [inviteOpen, setInviteOpen] = useState(false);
  const [selected, setSelected] = useState<Set<string>>(new Set());
  const [extra, setExtra] = useState("0");
  const [reason, setReason] = useState("");
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState<ApiError | null>(null);
  const [releaseOpen, setReleaseOpen] = useState(false);
  const [activityFor, setActivityFor] = useState<Participant | null>(null);
  const [shownPin, setShownPin] = useState<ShownPin | null>(null);

  const invited = new Set(q.data?.participants.map((p) => p.candidateName) ?? []);
  const invite = async () => {
    setBusy(true);
    setErr(null);
    try {
      const r = await post<{ results: { applicationId: string; outcome: string }[] }>(`/exam-schedules/${id}/invitations`, {
        applicationIds: [...selected],
        extraMinutes: Number(extra) || 0,
        reason,
      });
      const ok = r.results.filter((x) => x.outcome === "invited").length;
      const skipped = r.results.length - ok;
      toast(ok ? "success" : "warning", `${ok} peserta diundang${skipped ? `, ${skipped} dilewati (sudah diundang, di luar akses, atau bukan tahap ujian)` : ""}.`);
      setInviteOpen(false);
      setSelected(new Set());
      q.reload();
    } catch (e) {
      setErr(e as ApiError);
    } finally {
      setBusy(false);
    }
  };
  const release = async () => {
    setBusy(true);
    setErr(null);
    try {
      const r = await post<{ released: number }>(`/exam-schedules/${id}/release`);
      toast("success", `${r.released} hasil dirilis. Tahap lamaran diperbarui otomatis.`);
      setReleaseOpen(false);
      q.reload();
    } catch (e) {
      setErr(e as ApiError);
    } finally {
      setBusy(false);
    }
  };
  const serverNow = q.data ? Date.parse(q.data.serverTime) : 0;
  const onlineRecently = (p: Participant) => p.lastSeenAt && serverNow - Date.parse(p.lastSeenAt) < 90_000;

  return (
    <PageState loading={q.loading} error={q.error} onRetry={q.reload}>
      {q.data ? (
        <div className="max-w-6xl">
          <Link to="/staf/ujian" className="text-sm text-primary hover:underline">
            Kembali ke jadwal
          </Link>
          <PageHeader
            title={q.data.schedule.name}
            subtitle={`${q.data.schedule.packageName} · ${q.data.schedule.durationMinutes} menit · ambang lulus ${q.data.schedule.passScore} · ${scheduleRules(q.data.schedule)}`}
            actions={
              <>
                <Button onClick={q.reload}>Perbarui</Button>
                <Button onClick={() => { setErr(null); setInviteOpen(true); }}>Undang peserta</Button>
                {can("results.release") ? (
                  <Button variant="primary" onClick={() => { setErr(null); setReleaseOpen(true); }}>
                    Rilis nilai
                  </Button>
                ) : null}
              </>
            }
          />
          {can("exams.proctor") ? <AttendancePanel scheduleId={id} participants={q.data.participants} onChanged={q.reload} /> : null}
          {q.data.schedule.pinRequired && can("exams.proctor") ? <PinPanel schedule={q.data.schedule} serverNow={serverNow} onChanged={q.reload} shown={shownPin} setShown={setShownPin} /> : null}
          <p className="mb-3 text-sm text-ink-2">
            "Terakhir aktif" berasal dari sinyal perangkat (perkiraan). "Jawaban diterima" hanya menghitung jawaban yang sudah tersimpan di server.
          </p>
          {q.data.participants.length === 0 ? (
            <p className="rounded-md border border-dashed border-line px-4 py-8 text-center text-ink-2">Belum ada peserta pada jadwal ini.</p>
          ) : (
            <div className="overflow-x-auto">
              <table className="w-full border-collapse text-left text-[15px]">
                <caption className="sr-only">Monitoring peserta</caption>
                <thead>
                  <tr className="border-b border-line text-sm text-ink-2">
                    <th scope="col" className="py-2 pr-4 font-semibold">Peserta</th>
                    <th scope="col" className="py-2 pr-4 font-semibold">Status</th>
                    <th scope="col" className="py-2 pr-4 font-semibold">Kehadiran</th>
                    <th scope="col" className="py-2 pr-4 font-semibold">Jawaban diterima</th>
                    <th scope="col" className="py-2 pr-4 font-semibold">Terakhir aktif</th>
                    <th scope="col" className="py-2 pr-4 font-semibold">Catatan perilaku</th>
                    <th scope="col" className="py-2 pr-4 font-semibold">Nilai</th>
                    <th scope="col" className="py-2 font-semibold">Hasil</th>
                  </tr>
                </thead>
                <tbody>
                  {q.data.participants.map((p) => (
                    <tr key={p.participantId} className="border-b border-line">
                      <td className="py-3 pr-4">
                        {p.candidateName}
                        {p.extraMinutes ? <span className="block text-[13px] text-ink-2">+{p.extraMinutes} menit akomodasi</span> : null}
                      </td>
                      <td className="py-3 pr-4">{pStatus[p.participantStatus] ?? p.participantStatus}</td>
                      <td className="py-3 pr-4">{p.attendedAt ? `${fmtDateTime(p.attendedAt)}${p.attendanceMethod === "manual" ? " (manual)" : ""}` : "Belum hadir"}</td>
                      <td className="py-3 pr-4">{p.attemptId ? `${p.answered} / ${p.totalItems}` : "-"}</td>
                      <td className="py-3 pr-4">
                        {p.lastSeenAt ? fmtDateTime(p.lastSeenAt) : "-"}
                        {p.participantStatus === "started" ? <span className="block text-[13px] text-ink-2">{onlineRecently(p) ? "Terhubung" : "Tidak ada sinyal"}</span> : null}
                      </td>
                      <td className="py-3 pr-4 text-sm">
                        {p.attemptId ? (
                          <>
                            {activitySummary(p.activity)}
                            {Object.keys(p.activity).length ? (
                              <Button size="sm" variant="ghost" className="ml-1" aria-label={`Detail catatan perilaku ${p.candidateName}`} onClick={() => setActivityFor(p)}>
                                Detail
                              </Button>
                            ) : null}
                          </>
                        ) : (
                          "-"
                        )}
                      </td>
                      <td className="py-3 pr-4">
                        {p.reviewRequired
                          ? p.score !== null ? `${p.score} · perlu ditinjau` : "Perlu ditinjau"
                          : p.score ?? (p.essayPending ? `${p.essayPending} esai belum dinilai` : "-")}
                      </td>
                      <td className="py-3">
                        {p.resultStatus ? rStatus[p.resultStatus] : "-"}
                        {p.attemptId && p.resultStatus && testLabel && (can("exams.manage") || can("exams.grade")) ? (
                          <Link className="block text-sm text-primary underline" to={`/staf/hasil-tes/${p.attemptId}`}>
                            Hasil {testLabel}
                          </Link>
                        ) : p.attemptId && p.resultStatus && can("exams.grade") ? (
                          <Link className="block text-sm text-primary underline" to={`/staf/penilaian/${p.attemptId}`}>
                            Penilaian esai
                          </Link>
                        ) : null}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}

          {activityFor?.attemptId ? <ActivityDialog attemptId={activityFor.attemptId} name={activityFor.candidateName} onClose={() => setActivityFor(null)} /> : null}

          <Dialog open={inviteOpen} onOpenChange={setInviteOpen} title="Undang peserta" description="Hanya lamaran aktif di tahap Ujian dalam akses Anda yang dapat diundang.">
            {err ? <Alert tone="danger">{err.fieldErrors.extraMinutes ?? err.message}</Alert> : null}
            <PageState loading={apps.loading} error={apps.error} empty={apps.data?.items.length === 0} emptyText="Tidak ada lamaran di tahap Ujian.">
              <fieldset className="flex max-h-64 flex-col gap-1 overflow-y-auto">
                <legend className="mb-2 text-sm font-semibold">Pilih lamaran</legend>
                {apps.data?.items.map((a) => (
                  <label key={a.id} className="flex min-h-11 items-center gap-3">
                    <input
                      type="checkbox"
                      className="h-5 w-5"
                      checked={selected.has(a.id)}
                      onChange={(e) => {
                        const n = new Set(selected);
                        if (e.target.checked) n.add(a.id);
                        else n.delete(a.id);
                        setSelected(n);
                      }}
                    />
                    <span>
                      {a.candidateName} · {a.jobTitle}
                      {invited.has(a.candidateName) ? <span className="text-[13px] text-ink-2"> (mungkin sudah diundang)</span> : null}
                    </span>
                  </label>
                ))}
              </fieldset>
            </PageState>
            <div className="mt-3 grid gap-3 sm:grid-cols-2">
              <Field label="Akomodasi waktu (menit)" hint="0 bila tidak ada.">
                {({ id: fid, describedBy }) => <Input id={fid} aria-describedby={describedBy} inputMode="numeric" value={extra} onChange={(e) => setExtra(e.target.value)} />}
              </Field>
              <Field label="Alasan akomodasi" required={Number(extra) > 0}>
                {({ id: fid }) => <Textarea id={fid} className="min-h-11" value={reason} onChange={(e) => setReason(e.target.value)} />}
              </Field>
            </div>
            <div className="mt-4 flex justify-end gap-2">
              <Button onClick={() => setInviteOpen(false)}>Batal</Button>
              <Button variant="primary" busy={busy} disabled={selected.size === 0} onClick={invite}>
                Undang {selected.size || ""}
              </Button>
            </div>
          </Dialog>

          <Dialog
            open={releaseOpen}
            onOpenChange={setReleaseOpen}
            title="Rilis nilai?"
            description="Nilai yang dirilis memicu perpindahan tahap lamaran sesuai workflow. Peserta dengan esai belum dinilai diarahkan ke penilaian manual."
          >
            {err ? <Alert tone="danger">{err.message}</Alert> : null}
            <div className="mt-4 flex justify-end gap-2">
              <Button onClick={() => setReleaseOpen(false)}>Batal</Button>
              <Button variant="primary" busy={busy} onClick={release}>
                Rilis nilai
              </Button>
            </div>
          </Dialog>
        </div>
      ) : null}
    </PageState>
  );
}

type Review = {
  attemptId: string;
  participantCode: string;
  status: string;
  items: { itemId: string; number: number; stem: string; weight: number; rubric: string; answer: { text?: string } | null }[];
  gradeHistory: { id: number; itemId: string; points: number; assessorName: string; reason: string; createdAt: string }[];
  result: { score: number | null; essayPending: number; status: string } | null;
};

export function EssayGrading() {
  const { id = "" } = useParams();
  const q = useQuery<Review>(`/exam-attempts/${id}/review`);
  const toast = useToast();
  const [points, setPoints] = useState<Record<string, string>>({});
  const [reasons, setReasons] = useState<Record<string, string>>({});
  const [err, setErr] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState<string | null>(null);

  const grade = async (itemId: string) => {
    setBusy(itemId);
    setErr(null);
    try {
      await post(`/exam-attempts/${id}/essay-grades`, { itemId, points: Number(points[itemId]), reason: reasons[itemId] ?? "" });
      toast("success", "Nilai esai tersimpan.");
      q.reload();
    } catch (e) {
      setErr(e as ApiError);
    } finally {
      setBusy(null);
    }
  };

  return (
    <PageState loading={q.loading} error={q.error} onRetry={q.reload}>
      {q.data ? (
        <div className="max-w-3xl">
          <PageHeader
            title={`Penilaian esai ${q.data.participantCode}`}
            subtitle={`Identitas peserta disembunyikan. Nilai saat ini: ${q.data.result?.score ?? "belum lengkap"}${q.data.result?.status === "released" ? " (sudah dirilis, perubahan dicatat sebagai regrade)" : ""}`}
          />
          {err ? (
            <div className="mb-4">
              <Alert tone="danger">{err.fieldErrors.points ?? err.fieldErrors.reason ?? err.message}</Alert>
            </div>
          ) : null}
          {q.data.items.length === 0 ? <p className="text-ink-2">Ujian ini tidak memiliki soal esai.</p> : null}
          {q.data.items.map((it) => {
            const hist = q.data!.gradeHistory.filter((g) => g.itemId === it.itemId);
            return (
              <section key={it.itemId} className="mb-8 border-b border-line pb-6">
                <h2 className="text-[18px]">Soal {it.number}</h2>
                <p className="mt-1 whitespace-pre-line"><RichText text={it.stem} label={`Soal ${it.number}`} /></p>
                <p className="mt-2 text-sm text-ink-2">Rubrik: {it.rubric || "-"} · Bobot maksimal {it.weight}</p>
                <div className="mt-3 rounded-md bg-surface p-3 whitespace-pre-line">{it.answer?.text || "Tidak dijawab."}</div>
                {hist.length ? (
                  <ul className="mt-3 text-sm">
                    {hist.map((g) => (
                      <li key={g.id}>
                        {fmtDateTime(g.createdAt)} · {g.assessorName}: {g.points}
                        {g.reason ? ` (${g.reason})` : ""}
                      </li>
                    ))}
                  </ul>
                ) : null}
                <div className="mt-3 grid gap-3 sm:grid-cols-[140px_1fr_auto] sm:items-end">
                  <Field label="Nilai" required>
                    {({ id: fid }) => <Input id={fid} inputMode="decimal" value={points[it.itemId] ?? ""} onChange={(e) => setPoints({ ...points, [it.itemId]: e.target.value })} />}
                  </Field>
                  <Field label={hist.length ? "Alasan regrade" : "Catatan"} required={hist.length > 0}>
                    {({ id: fid }) => <Input id={fid} value={reasons[it.itemId] ?? ""} onChange={(e) => setReasons({ ...reasons, [it.itemId]: e.target.value })} />}
                  </Field>
                  <Button variant="primary" busy={busy === it.itemId} disabled={!points[it.itemId]} onClick={() => grade(it.itemId)}>
                    Simpan nilai
                  </Button>
                </div>
              </section>
            );
          })}
        </div>
      ) : null}
    </PageState>
  );
}
