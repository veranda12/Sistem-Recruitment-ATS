import { useState } from "react";
import { Link } from "react-router";
import { ApiError, post, put, type Schemas } from "../../lib/api";
import { fmtDate, fmtDateTime } from "../../lib/format";
import { useTracks } from "../../lib/tracks";
import { useQuery } from "../../lib/useQuery";
import { Alert, Badge, Button, Dialog, Field, Input, PageHeader, PageState, Select, Textarea, useToast } from "../../ui";

// Pekerjaan 2-2 (BRD 4.2-4.5): histori Hijau/Kuning/Merah, Need Review yang menahan lamaran, no-show beralasan,
// data eks-karyawan, keberatan kandidat.

type Detail = Schemas["ApplicationDetail"];
type Reason = Schemas["HistoryReason"];

const categoryBadge: Record<"HIJAU" | "KUNING" | "MERAH", { status: string; text: string }> = {
  HIJAU: { status: "published", text: "Hijau" },
  KUNING: { status: "draft", text: "Kuning: perlu ditinjau" },
  MERAH: { status: "rejected", text: "Merah: Restricted Review" },
};
const rehireText: Record<string, string> = { eligible: "layak rehire", perlu_verifikasi: "rehire perlu verifikasi", tidak: "tidak direkomendasikan rehire" };
const endReasonText: Record<string, string> = { kontrak_habis: "kontrak habis", resign: "mengundurkan diri", phk_disiplin: "PHK disiplin", phk_lainnya: "PHK lainnya", lainnya: "lainnya" };
export const noShowReasonText: Record<Schemas["NoShowReason"], string> = {
  tanpa_konfirmasi: "Tanpa konfirmasi", sakit: "Sakit", bounce_email: "Email tidak terkirim (bounce)", jadwal_berubah: "Jadwal berubah",
  gangguan_sistem: "Gangguan sistem", darurat: "Kondisi darurat", lainnya: "Lainnya",
};

function ReasonItem({ r }: { r: Reason }) {
  const tracks = useTracks();
  const app = r.visible && r.applicationId ? (
    <>
      {" "}
      (
      <Link className="text-primary underline" to={`/staf/lamaran/${r.applicationId}`}>
        {r.jobTitle}
      </Link>
      {r.stage ? `, tahap ${r.stage}` : ""})
    </>
  ) : r.rule === "rejected_in_cooldown" || r.rule === "no_show_unconfirmed" ? (
    " (lamaran di luar akses Anda)"
  ) : null;
  const cooldown = r.cooldownUntil ? ` Masa cooldown ${r.cooldownMonths} bulan sampai ${fmtDate(r.cooldownUntil)}${r.settingVersion ? ` (pengaturan versi ${r.settingVersion})` : " (nilai bawaan)"}.` : "";
  return (
    <li>
      <span className="font-semibold">{r.brdRule}</span>{" "}
      {r.rule === "rejected_in_cooldown" ? (
        <>Ditolak di track {tracks.label(r.track)} pada {fmtDate(r.rejectedAt)}{app}.{cooldown}</>
      ) : r.rule === "no_show_unconfirmed" ? (
        <>Tidak hadir tanpa konfirmasi ({r.noShowKind === "exam" ? "ujian" : "interview"}) pada {fmtDate(r.noShowAt)}{app}.{cooldown}</>
      ) : r.rule === "former_employee_review" ? (
        <>Eks-karyawan, berakhir {fmtDate(r.endedOn)} ({endReasonText[r.endReason ?? ""] ?? r.endReason}), {rehireText[r.rehireStatus ?? ""]}. Perlu verifikasi riwayat kerja.</>
      ) : (
        <>
          Catatan disiplin eks-karyawan terverifikasi{r.affectedTrack ? ` untuk track ${tracks.label(r.affectedTrack)}` : " (semua track)"}
          {r.validUntil ? `, berlaku sampai ${fmtDate(r.validUntil)}` : ""}.{" "}
          {r.masked ? "Rincian hanya untuk peninjau berwenang." : `${r.disciplinaryNote} (bukti: ${r.evidenceRef}).`}
        </>
      )}
    </li>
  );
}

/** Kategori histori terkini (BRD 4.2): informasi untuk peninjau, tidak menolak otomatis. */
export function HistoryCategorySection({ h }: { h: Schemas["HistoryCategory"] }) {
  const b = categoryBadge[h.category];
  return (
    <div className="mt-6">
      <h3 className="mb-2 flex flex-wrap items-center gap-2 font-semibold">
        Kategori histori
        <Badge status={b.status}>{b.text}</Badge>
      </h3>
      <p className="text-sm text-ink-2">{h.note}</p>
      {h.reasons.length > 0 ? (
        <ul className="mt-2 list-disc pl-5 text-[15px]">
          {h.reasons.map((r, i) => (
            <ReasonItem key={`${r.rule}-${i}`} r={r} />
          ))}
        </ul>
      ) : null}
    </div>
  );
}

const reviewStatusText: Record<string, string> = { open: "Menunggu keputusan", cleared: "Dilanjutkan", rejected: "Ditolak", withdrawn: "Lamaran ditarik" };

/** Kasus Need Review: lamaran ditahan sampai peninjau memutus lanjut atau tolak (BRD 4.2, 4.4). */
export function NeedReviewSection({ d, onDone }: { d: Detail; onDone: () => void }) {
  const rv = d.historyReview;
  const toast = useToast();
  const [decision, setDecision] = useState<"clear" | "reject" | null>(null);
  const [note, setNote] = useState("");
  const [cap, setCap] = useState("");
  const [err, setErr] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  if (!rv) return null;
  const b = categoryBadge[rv.category];
  const open = (k: "clear" | "reject") => {
    setErr(null);
    setNote("");
    setCap(rv.capacities.some((c) => c.onBehalfOf === null) ? "" : (rv.capacities[0]?.onBehalfOf ?? ""));
    setDecision(k);
  };
  const save = async () => {
    setBusy(true);
    setErr(null);
    try {
      await post(`/history-reviews/${rv.id}/decide`, { decision, note, expectedVersion: rv.version, onBehalfOf: cap || null });
      toast("success", decision === "clear" ? "Penahanan dilepas, seleksi dilanjutkan." : "Lamaran ditolak setelah review histori.");
      setDecision(null);
      onDone();
    } catch (e) {
      setErr(e as ApiError);
    } finally {
      setBusy(false);
    }
  };
  return (
    <section aria-label="Need Review" className="mb-6 rounded-md border border-line px-4 py-3">
      <h2 className="flex flex-wrap items-center gap-2 text-[18px] font-semibold">
        {rv.category === "MERAH" ? "Restricted Review" : "Need Review"}
        <Badge status={b.status}>{b.text}</Badge>
        <Badge status={rv.status === "open" ? "active" : "closed"}>{reviewStatusText[rv.status]}</Badge>
      </h2>
      {rv.status === "open" ? (
        <p className="mt-1 text-[15px]">
          Lamaran <span className="font-semibold">ditahan</span> sampai diputus. Batas keputusan {fmtDateTime(rv.dueAt)} ({rv.slaHours} jam)
          {rv.breached ? " — lewat batas waktu, sudah dieskalasi." : "."} Sistem tidak meloloskan atau menolak otomatis.
        </p>
      ) : (
        <p className="mt-1 text-[15px]">
          Diputus {rv.decidedByName}
          {rv.decidedOnBehalfName ? ` (atas nama ${rv.decidedOnBehalfName})` : ""} pada {fmtDateTime(rv.decidedAt)}
          {rv.decisionNote ? `: ${rv.decisionNote}` : ""}
        </p>
      )}
      <ul className="mt-2 list-disc pl-5 text-[15px]">
        {rv.reasons.map((r, i) => (
          <ReasonItem key={`${r.rule}-${i}`} r={r} />
        ))}
      </ul>
      {rv.status === "open" && rv.capacities.length > 0 ? (
        <div className="mt-3 flex flex-wrap gap-2">
          <Button variant="primary" onClick={() => open("clear")}>
            Lanjutkan seleksi
          </Button>
          <Button onClick={() => open("reject")}>Tolak lamaran</Button>
        </div>
      ) : rv.status === "open" ? (
        <p className="mt-2 text-sm text-ink-2">
          {rv.category === "MERAH" ? "Hanya peninjau berwenang Restricted Review yang dapat memutus." : "Anda tidak berwenang memutus kasus ini."}
        </p>
      ) : null}
      <Dialog
        open={!!decision}
        onOpenChange={(o) => !o && setDecision(null)}
        title={decision === "clear" ? "Lanjutkan seleksi?" : "Tolak lamaran?"}
        description="Keputusan dan alasannya dicatat di audit. Kandidat tetap dapat mengajukan keberatan."
      >
        {err && !err.fieldErrors.note ? <Alert tone="danger">{err.message}</Alert> : null}
        {rv.capacities.length > 1 ? (
          <Field label="Memutus sebagai">
            {({ id }) => (
              <Select id={id} value={cap} onChange={(e) => setCap(e.target.value)}>
                {rv.capacities.map((c) => (
                  <option key={c.onBehalfOf ?? "self"} value={c.onBehalfOf ?? ""}>
                    {c.onBehalfOf ? `Atas nama ${c.name} (delegasi)` : `Diri sendiri (${c.name})`}
                  </option>
                ))}
              </Select>
            )}
          </Field>
        ) : null}
        <Field label="Alasan keputusan" required hint="Minimal 10 karakter: dasar, bukti, dan relevansi dengan jabatan." error={err?.fieldErrors.note}>
          {({ id, invalid }) => <Textarea id={id} invalid={invalid} maxLength={2000} value={note} onChange={(e) => setNote(e.target.value)} />}
        </Field>
        <div className="mt-4 flex justify-end gap-2">
          <Button onClick={() => setDecision(null)}>Batal</Button>
          <Button variant={decision === "reject" ? "danger" : "primary"} busy={busy} onClick={save}>
            Konfirmasi
          </Button>
        </div>
      </Dialog>
    </section>
  );
}

/** Ketidakhadiran beralasan (BRD 4.3, UAT-20): hanya "tanpa konfirmasi" yang memicu Kuning; tidak pernah gugur otomatis. */
export function NoShowSection({ d, onDone }: { d: Detail; onDone: () => void }) {
  const toast = useToast();
  const [open, setOpen] = useState(false);
  const [f, setF] = useState({ ref: "", reason: "", note: "" });
  const [err, setErr] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  if (d.noShows.length === 0 && d.noShowOptions.length === 0) return null;
  const save = async () => {
    const [kind, refId] = f.ref.split(":");
    setBusy(true);
    setErr(null);
    try {
      await post(`/applications/${d.id}/no-shows`, { kind, refId, reason: f.reason, note: f.note });
      toast("success", "Ketidakhadiran dicatat.");
      setOpen(false);
      onDone();
    } catch (e) {
      setErr(e as ApiError);
    } finally {
      setBusy(false);
    }
  };
  return (
    <div className="mt-6">
      <h3 className="mb-2 font-semibold">Ketidakhadiran</h3>
      {d.noShows.length > 0 ? (
        <ul className="list-disc pl-5 text-[15px]">
          {d.noShows.map((n) => (
            <li key={n.id}>
              {n.kind === "exam" ? "Ujian" : "Interview"}: {noShowReasonText[n.reason]}
              {n.note ? ` (${n.note})` : ""} · dicatat {n.recordedByName}, {fmtDateTime(n.createdAt)}
            </li>
          ))}
        </ul>
      ) : null}
      {d.noShowOptions.length > 0 ? (
        <Button
          className="mt-2"
          onClick={() => {
            setErr(null);
            setF({ ref: "", reason: "", note: "" });
            setOpen(true);
          }}
        >
          Catat tidak hadir
        </Button>
      ) : null}
      <Dialog open={open} onOpenChange={setOpen} title="Catat tidak hadir" description="Ketidakhadiran tidak menolak lamaran otomatis. Hanya alasan tanpa konfirmasi yang memicu Need Review pada lamaran berikutnya.">
        {err && Object.keys(err.fieldErrors).length === 0 ? <Alert tone="danger">{err.message}</Alert> : null}
        <div className="flex flex-col gap-3">
          <Field label="Jadwal" required error={err?.fieldErrors.refId}>
            {({ id, invalid }) => (
              <Select id={id} invalid={invalid} value={f.ref} onChange={(e) => setF({ ...f, ref: e.target.value })}>
                <option value="">Pilih jadwal yang terlewat</option>
                {d.noShowOptions.map((o) => (
                  <option key={o.refId} value={`${o.kind}:${o.refId}`}>
                    {o.kind === "exam" ? "Ujian" : "Interview"} · {fmtDateTime(o.at)}
                  </option>
                ))}
              </Select>
            )}
          </Field>
          <Field label="Alasan" required error={err?.fieldErrors.reason}>
            {({ id, invalid }) => (
              <Select id={id} invalid={invalid} value={f.reason} onChange={(e) => setF({ ...f, reason: e.target.value })}>
                <option value="">Pilih alasan</option>
                {Object.entries(noShowReasonText).map(([k, v]) => (
                  <option key={k} value={k}>
                    {v}
                  </option>
                ))}
              </Select>
            )}
          </Field>
          <Field label="Catatan" error={err?.fieldErrors.note}>
            {({ id }) => <Textarea id={id} maxLength={500} value={f.note} onChange={(e) => setF({ ...f, note: e.target.value })} />}
          </Field>
        </div>
        <div className="mt-4 flex justify-end gap-2">
          <Button onClick={() => setOpen(false)}>Batal</Button>
          <Button variant="primary" busy={busy} onClick={save}>
            Simpan
          </Button>
        </div>
      </Dialog>
    </div>
  );
}

// ---- Data eks-karyawan (history.manage)

type Former = Schemas["FormerEmployee"];
type FormerForm = {
  nik: string; fullName: string; employeeNo: string; lastPosition: string; lastUnit: string; endedOn: string; endReason: string;
  rehireStatus: string; disciplinaryVerified: boolean; disciplinaryNote: string; affectedTrack: string; validUntil: string; evidenceRef: string;
};
const emptyForm: FormerForm = {
  nik: "", fullName: "", employeeNo: "", lastPosition: "", lastUnit: "", endedOn: "", endReason: "", rehireStatus: "",
  disciplinaryVerified: false, disciplinaryNote: "", affectedTrack: "", validUntil: "", evidenceRef: "",
};
const dateOnly = (iso?: string | null) => (iso ? iso.slice(0, 10) : "");

export function FormerEmployeesPage() {
  const tracks = useTracks();
  const [search, setSearch] = useState("");
  const [applied, setApplied] = useState("");
  const [archived, setArchived] = useState(false);
  const qs = new URLSearchParams();
  if (/^[\d .-]{16,20}$/.test(applied)) qs.set("nik", applied);
  else if (applied) qs.set("q", applied);
  if (archived) qs.set("archived", "true");
  const q = useQuery<{ items: Former[] }>(`/history/former-employees${qs.size ? `?${qs}` : ""}`);
  const [edit, setEdit] = useState<Former | null | "new">(null);
  const [archiving, setArchiving] = useState<Former | null>(null);
  const [importing, setImporting] = useState(false);
  return (
    <div className="max-w-5xl">
      <PageHeader
        title="Data eks-karyawan"
        subtitle="Dasar rule histori R-H2 (rehire) dan R-H5 (disiplin terverifikasi). NIK disimpan sebagai sidik HMAC dan 4 digit terakhir saja. Tidak ada blacklist otomatis: kandidat yang cocok masuk Need Review."
        actions={
          <div className="flex flex-wrap gap-2">
            <Button onClick={() => setImporting(true)}>Impor CSV</Button>
            <Button variant="primary" onClick={() => setEdit("new")}>
              Tambah data
            </Button>
          </div>
        }
      />
      <form className="mb-4 flex flex-wrap items-end gap-2" onSubmit={(e) => { e.preventDefault(); setApplied(search.trim()); }}>
        <Field label="Cari" hint="NIK lengkap 16 digit, atau potongan nama/nomor karyawan.">
          {({ id, describedBy }) => <Input id={id} aria-describedby={describedBy} value={search} onChange={(e) => setSearch(e.target.value)} />}
        </Field>
        <Button type="submit">Cari</Button>
        <label className="flex min-h-11 items-center gap-2">
          <input type="checkbox" className="size-5" checked={archived} onChange={(e) => setArchived(e.target.checked)} />
          Tampilkan yang diarsipkan
        </label>
      </form>
      <PageState loading={q.loading} error={q.error} onRetry={q.reload} empty={q.data?.items.length === 0} emptyText="Belum ada data eks-karyawan yang cocok.">
        <ul className="divide-y divide-line border-y border-line">
          {q.data?.items.map((f) => (
            <li key={f.id} className="py-4">
              <div className="flex flex-wrap items-center gap-2">
                <span className="font-semibold">{f.fullName}</span>
                <span className="text-sm text-ink-2">NIK {f.nikMasked}</span>
                {f.disciplinaryVerified ? <Badge status="rejected">Disiplin terverifikasi</Badge> : null}
                <Badge status={f.rehireStatus === "eligible" ? "published" : "draft"}>{rehireText[f.rehireStatus]}</Badge>
                {f.archivedAt ? <Badge status="closed">Diarsipkan</Badge> : null}
              </div>
              <p className="text-sm text-ink-2">
                {[f.lastPosition, f.lastUnit].filter(Boolean).join(", ")} · berakhir {fmtDate(f.endedOn)} ({endReasonText[f.endReason] ?? f.endReason})
                {f.affectedTrack ? ` · track ${tracks.label(f.affectedTrack)}` : ""}
                {f.validUntil ? ` · berlaku sampai ${fmtDate(f.validUntil)}` : ""} · sumber {f.source === "import" ? "impor" : "manual"} · diubah {f.updatedByName},{" "}
                {fmtDateTime(f.updatedAt)}
              </p>
              {f.archivedAt ? (
                <p className="text-sm">Alasan arsip: {f.archiveReason}</p>
              ) : (
                <div className="mt-2 flex gap-2">
                  <Button size="sm" onClick={() => setEdit(f)}>
                    Ubah
                  </Button>
                  <Button size="sm" onClick={() => setArchiving(f)}>
                    Arsipkan
                  </Button>
                </div>
              )}
            </li>
          ))}
        </ul>
      </PageState>
      {edit ? <FormerDialog current={edit === "new" ? null : edit} onClose={() => setEdit(null)} onDone={q.reload} /> : null}
      {archiving ? <ArchiveFormerDialog f={archiving} onClose={() => setArchiving(null)} onDone={q.reload} /> : null}
      {importing ? <ImportFormerDialog onClose={() => setImporting(false)} onDone={q.reload} /> : null}
    </div>
  );
}

function FormerDialog({ current, onClose, onDone }: { current: Former | null; onClose: () => void; onDone: () => void }) {
  const tracks = useTracks();
  const toast = useToast();
  const [f, setF] = useState<FormerForm>(
    current
      ? {
          ...emptyForm, fullName: current.fullName, employeeNo: current.employeeNo, lastPosition: current.lastPosition, lastUnit: current.lastUnit,
          endedOn: dateOnly(current.endedOn), endReason: current.endReason, rehireStatus: current.rehireStatus, disciplinaryVerified: current.disciplinaryVerified,
          disciplinaryNote: current.disciplinaryNote, affectedTrack: current.affectedTrack ?? "", validUntil: dateOnly(current.validUntil), evidenceRef: current.evidenceRef,
        }
      : emptyForm,
  );
  const [err, setErr] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  const set = <K extends keyof FormerForm>(k: K, v: FormerForm[K]) => setF((x) => ({ ...x, [k]: v }));
  const save = async () => {
    setBusy(true);
    setErr(null);
    const body = { ...f, affectedTrack: f.affectedTrack || null, validUntil: f.validUntil || null };
    try {
      if (current) await put(`/history/former-employees/${current.id}`, { ...body, nik: undefined, expectedVersion: current.version });
      else await post("/history/former-employees", body);
      toast("success", "Data eks-karyawan disimpan dan tercatat di audit.");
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
    <Dialog open onOpenChange={(o) => !o && onClose()} title={current ? `Ubah data ${current.fullName}` : "Tambah data eks-karyawan"}>
      {err && Object.keys(fe).length === 0 ? <Alert tone="danger">{err.message}</Alert> : null}
      <div className="flex flex-col gap-3">
        {current ? (
          <p className="text-sm">NIK {current.nikMasked} (tidak dapat diubah)</p>
        ) : (
          <Field label="NIK" required hint="16 digit. Tidak disimpan utuh." error={fe.nik}>
            {({ id, invalid }) => <Input id={id} invalid={invalid} inputMode="numeric" autoComplete="off" value={f.nik} onChange={(e) => set("nik", e.target.value)} />}
          </Field>
        )}
        <Field label="Nama" required error={fe.fullName}>
          {({ id, invalid }) => <Input id={id} invalid={invalid} value={f.fullName} onChange={(e) => set("fullName", e.target.value)} />}
        </Field>
        <Field label="Nomor karyawan" error={fe.employeeNo}>
          {({ id }) => <Input id={id} value={f.employeeNo} onChange={(e) => set("employeeNo", e.target.value)} />}
        </Field>
        <Field label="Jabatan terakhir" error={fe.lastPosition}>
          {({ id }) => <Input id={id} value={f.lastPosition} onChange={(e) => set("lastPosition", e.target.value)} />}
        </Field>
        <Field label="Unit terakhir">{({ id }) => <Input id={id} value={f.lastUnit} onChange={(e) => set("lastUnit", e.target.value)} />}</Field>
        <Field label="Tanggal berakhir" required error={fe.endedOn}>
          {({ id, invalid }) => <Input id={id} invalid={invalid} type="date" value={f.endedOn} onChange={(e) => set("endedOn", e.target.value)} />}
        </Field>
        <Field label="Alasan berakhir" required error={fe.endReason}>
          {({ id, invalid }) => (
            <Select id={id} invalid={invalid} value={f.endReason} onChange={(e) => set("endReason", e.target.value)}>
              <option value="">Pilih alasan</option>
              {Object.entries(endReasonText).map(([k, v]) => (
                <option key={k} value={k}>
                  {v}
                </option>
              ))}
            </Select>
          )}
        </Field>
        <Field label="Status rehire" required error={fe.rehireStatus}>
          {({ id, invalid }) => (
            <Select id={id} invalid={invalid} value={f.rehireStatus} onChange={(e) => set("rehireStatus", e.target.value)}>
              <option value="">Pilih status</option>
              {Object.entries(rehireText).map(([k, v]) => (
                <option key={k} value={k}>
                  {v}
                </option>
              ))}
            </Select>
          )}
        </Field>
        <label className="flex min-h-11 items-center gap-2">
          <input type="checkbox" className="size-5" checked={f.disciplinaryVerified} onChange={(e) => set("disciplinaryVerified", e.target.checked)} />
          Catatan disiplin sudah diverifikasi (memicu Restricted Review Merah)
        </label>
        {f.disciplinaryVerified ? (
          <>
            <Field label="Catatan disiplin" required hint="Dasar dan relevansi dengan jabatan (BRD 4.2)." error={fe.disciplinaryNote}>
              {({ id, invalid }) => <Textarea id={id} invalid={invalid} maxLength={1000} value={f.disciplinaryNote} onChange={(e) => set("disciplinaryNote", e.target.value)} />}
            </Field>
            <Field label="Rujukan bukti" required hint="Nomor SK atau dokumen." error={fe.evidenceRef}>
              {({ id, invalid }) => <Input id={id} invalid={invalid} value={f.evidenceRef} onChange={(e) => set("evidenceRef", e.target.value)} />}
            </Field>
            <Field label="Track terdampak" error={fe.affectedTrack}>
              {({ id }) => (
                <Select id={id} value={f.affectedTrack} onChange={(e) => set("affectedTrack", e.target.value)}>
                  <option value="">Semua track</option>
                  {tracks.all.map((t) => (
                    <option key={t.code} value={t.code}>
                      {t.name}
                    </option>
                  ))}
                </Select>
              )}
            </Field>
            <Field label="Berlaku sampai" hint="Kosongkan bila tanpa batas." error={fe.validUntil}>
              {({ id, invalid }) => <Input id={id} invalid={invalid} type="date" value={f.validUntil} onChange={(e) => set("validUntil", e.target.value)} />}
            </Field>
          </>
        ) : null}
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

function ArchiveFormerDialog({ f, onClose, onDone }: { f: Former; onClose: () => void; onDone: () => void }) {
  const toast = useToast();
  const [reason, setReason] = useState("");
  const [err, setErr] = useState<ApiError | null>(null);
  const save = async () => {
    try {
      await post(`/history/former-employees/${f.id}/archive`, { reason, expectedVersion: f.version });
      toast("success", "Data diarsipkan dan tidak lagi memicu histori.");
      onDone();
      onClose();
    } catch (e) {
      setErr(e as ApiError);
    }
  };
  return (
    <Dialog open onOpenChange={(o) => !o && onClose()} title={`Arsipkan data ${f.fullName}?`} description="Data tidak dihapus, tetapi tidak lagi dipakai untuk rule histori.">
      {err && !err.fieldErrors.reason ? <Alert tone="danger">{err.message}</Alert> : null}
      <Field label="Alasan" required error={err?.fieldErrors.reason}>
        {({ id, invalid }) => <Textarea id={id} invalid={invalid} maxLength={500} value={reason} onChange={(e) => setReason(e.target.value)} />}
      </Field>
      <div className="mt-4 flex justify-end gap-2">
        <Button onClick={onClose}>Batal</Button>
        <Button variant="danger" onClick={save}>
          Arsipkan
        </Button>
      </div>
    </Dialog>
  );
}

const outcomeText: Record<string, string> = { created: "Baru", updated: "Diperbarui", unchanged: "Tidak berubah", error: "Galat" };

function ImportFormerDialog({ onClose, onDone }: { onClose: () => void; onDone: () => void }) {
  const toast = useToast();
  const [csv, setCsv] = useState("");
  const [res, setRes] = useState<Schemas["FormerEmployeeImportResult"] | null>(null);
  const [err, setErr] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  const run = async (commit: boolean) => {
    setBusy(true);
    setErr(null);
    try {
      const r = await post<Schemas["FormerEmployeeImportResult"]>("/history/former-employees/import", { csv, commit });
      setRes(r);
      if (commit) {
        toast("success", `Impor selesai: ${r.created} baru, ${r.updated} diperbarui, ${r.unchanged} tidak berubah, ${r.errors} galat.`);
        onDone();
      }
    } catch (e) {
      setErr(e as ApiError);
    } finally {
      setBusy(false);
    }
  };
  return (
    <Dialog open onOpenChange={(o) => !o && onClose()} title="Impor data eks-karyawan" description="Pratinjau dulu; baris bergalat dilewati. Impor ulang berkas yang sama aman (per NIK).">
      {err ? <Alert tone="danger">{Object.values(err.fieldErrors)[0] ?? err.message}</Alert> : null}
      <Field label="Berkas CSV" hint="Kolom wajib: nik, nama, tanggal_berakhir, alasan_berakhir, status_rehire. Opsional: no_karyawan, jabatan_terakhir, unit_terakhir, disiplin_terverifikasi (ya/tidak), catatan_disiplin, rujukan_bukti, track_terdampak, berlaku_sampai.">
        {({ id, describedBy }) => (
          <input
            id={id}
            aria-describedby={describedBy}
            type="file"
            accept=".csv,text/csv"
            className="min-h-11"
            onChange={async (e) => {
              const file = e.target.files?.[0];
              setRes(null);
              setCsv(file ? await file.text() : "");
            }}
          />
        )}
      </Field>
      {res ? (
        <div className="mt-3">
          <p className="text-[15px]">
            {res.committed ? "Hasil impor" : "Pratinjau"}: {res.created} baru, {res.updated} diperbarui, {res.unchanged} tidak berubah, {res.errors} galat.
          </p>
          <ul className="mt-2 max-h-60 overflow-y-auto text-sm">
            {res.rows.filter((r) => r.outcome !== "unchanged").map((r) => (
              <li key={r.row}>
                Baris {r.row} {r.nikMasked}: {outcomeText[r.outcome]}
                {r.message ? ` (${r.message})` : ""}
              </li>
            ))}
          </ul>
        </div>
      ) : null}
      <div className="mt-4 flex justify-end gap-2">
        <Button onClick={onClose}>Tutup</Button>
        <Button busy={busy} disabled={!csv} onClick={() => run(false)}>
          Pratinjau
        </Button>
        <Button variant="primary" busy={busy} disabled={!csv || !res || res.committed} onClick={() => run(true)}>
          Impor
        </Button>
      </div>
    </Dialog>
  );
}

// ---- Keberatan kandidat (objections.handle)

type Obj = Schemas["StaffObjection"];
const objStatus: Record<Obj["status"], { status: string; text: string }> = {
  open: { status: "draft", text: "Baru" },
  in_review: { status: "active", text: "Ditinjau" },
  resolved: { status: "closed", text: "Selesai" },
};

export function ObjectionsPage() {
  const [all, setAll] = useState(false);
  const q = useQuery<{ items: Obj[]; slaHours: number }>(all ? "/objections?all=true" : "/objections");
  const toast = useToast();
  const [resolving, setResolving] = useState<Obj | null>(null);
  const start = async (o: Obj) => {
    try {
      await post(`/objections/${o.id}/start`, { expectedVersion: o.version });
      toast("success", "Keberatan mulai ditinjau.");
      q.reload();
    } catch (e) {
      toast("danger", (e as ApiError).message);
    }
  };
  return (
    <div className="max-w-5xl">
      <PageHeader
        title="Keberatan kandidat"
        subtitle={`Koreksi dan keberatan atas keputusan (BRD 4.5). Tenggat penanganan ${q.data ? Math.round(q.data.slaHours / 24) : "-"} hari; lewat tenggat dieskalasi. Tanggapan terlihat oleh kandidat.`}
      />
      <label className="mb-4 flex min-h-11 items-center gap-2">
        <input type="checkbox" className="size-5" checked={all} onChange={(e) => setAll(e.target.checked)} />
        Tampilkan yang sudah selesai
      </label>
      <PageState loading={q.loading} error={q.error} onRetry={q.reload} empty={q.data?.items.length === 0} emptyText="Tidak ada keberatan.">
        <ul className="divide-y divide-line border-y border-line">
          {q.data?.items.map((o) => (
            <li key={o.id} className="py-4">
              <div className="flex flex-wrap items-center gap-2">
                <Badge status={objStatus[o.status].status}>{objStatus[o.status].text}</Badge>
                {o.breached && o.status !== "resolved" ? <Badge status="rejected">Lewat tenggat</Badge> : null}
                <Link className="font-semibold text-primary hover:underline" to={`/staf/lamaran/${o.applicationId}`}>
                  {o.candidateName} · {o.jobTitle}
                </Link>
              </div>
              <p className="text-sm text-ink-2">
                {o.unitName} · {o.subject === "rejection" ? "atas penolakan" : "atas verifikasi administrasi (histori)"} · diajukan {fmtDateTime(o.createdAt)}
                {o.documentName ? ` · lampiran ${o.documentName}` : ""}
                {o.handledByName ? ` · ditangani ${o.handledByName}` : ""}
              </p>
              <p className="mt-1 whitespace-pre-line text-[15px]">{o.body}</p>
              {o.status === "resolved" ? (
                <p className="mt-1 text-[15px]">
                  {o.outcome === "upheld" ? "Dikabulkan" : "Ditolak"}
                  {o.reopened ? " (lamaran dibuka kembali)" : ""}: {o.response}
                </p>
              ) : (
                <div className="mt-2 flex flex-wrap gap-2">
                  {o.status === "open" ? (
                    <Button size="sm" onClick={() => start(o)}>
                      Mulai tinjau
                    </Button>
                  ) : null}
                  <Button size="sm" variant="primary" onClick={() => setResolving(o)}>
                    Selesaikan
                  </Button>
                </div>
              )}
            </li>
          ))}
        </ul>
      </PageState>
      {resolving ? <ResolveDialog o={resolving} onClose={() => setResolving(null)} onDone={q.reload} /> : null}
    </div>
  );
}

function ResolveDialog({ o, onClose, onDone }: { o: Obj; onClose: () => void; onDone: () => void }) {
  const toast = useToast();
  const [outcome, setOutcome] = useState("");
  const [response, setResponse] = useState("");
  const [reopen, setReopen] = useState(false);
  const [err, setErr] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  const save = async () => {
    setBusy(true);
    setErr(null);
    try {
      await post(`/objections/${o.id}/resolve`, { outcome, response, reopen, expectedVersion: o.version });
      toast("success", reopen ? "Keberatan dikabulkan dan lamaran dibuka kembali." : "Keberatan diselesaikan; kandidat diberi tahu.");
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
    <Dialog open onOpenChange={(x) => !x && onClose()} title="Selesaikan keberatan" description="Tanggapan dikirim ke kandidat dan tercatat di audit.">
      {err && Object.keys(fe).length === 0 ? <Alert tone="danger">{err.message}</Alert> : null}
      <div className="flex flex-col gap-3">
        <Field label="Keputusan" required error={fe.outcome}>
          {({ id, invalid }) => (
            <Select id={id} invalid={invalid} value={outcome} onChange={(e) => { setOutcome(e.target.value); if (e.target.value !== "upheld") setReopen(false); }}>
              <option value="">Pilih keputusan</option>
              <option value="upheld">Dikabulkan</option>
              <option value="dismissed">Ditolak</option>
            </Select>
          )}
        </Field>
        <Field label="Tanggapan untuk kandidat" required hint="Minimal 10 karakter." error={fe.response}>
          {({ id, invalid }) => <Textarea id={id} invalid={invalid} maxLength={4000} value={response} onChange={(e) => setResponse(e.target.value)} />}
        </Field>
        {o.reopenEligible ? (
          <label className="flex min-h-11 items-center gap-2">
            <input type="checkbox" className="size-5" disabled={outcome !== "upheld"} checked={reopen} onChange={(e) => setReopen(e.target.checked)} />
            Buka kembali lamaran ke tahap tempat ia ditolak
          </label>
        ) : (
          <p className="text-sm text-ink-2">Lamaran tidak dapat dibuka kembali (hanya penolakan otomatis atau lewat review histori, maksimal 30 hari, lowongan masih terbit).</p>
        )}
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
