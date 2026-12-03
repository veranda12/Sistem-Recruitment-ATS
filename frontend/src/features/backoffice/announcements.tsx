import { useState } from "react";
import { ApiError, post, put, type Schemas } from "../../lib/api";
import { fmtDateTime } from "../../lib/format";
import { useTracks } from "../../lib/tracks";
import { useQuery } from "../../lib/useQuery";
import {
  Alert,
  Badge,
  Button,
  Dialog,
  Field,
  Input,
  PageHeader,
  PageState,
  Select,
  Textarea,
  useToast,
} from "../../ui";

type Ann = Schemas["Announcement"];

const statusText: Record<Ann["status"], string> = {
  draft: "Draft",
  published: "Terbit",
  withdrawn: "Ditarik",
};
const badgeStatus: Record<Ann["status"], string> = {
  draft: "draft",
  published: "published",
  withdrawn: "closed",
};

/** datetime-local (zona perangkat) <-> ISO. */
const toLocal = (iso: string | null | undefined) => {
  if (!iso) return "";
  const d = new Date(iso);
  return new Date(d.getTime() - d.getTimezoneOffset() * 60_000)
    .toISOString()
    .slice(0, 16);
};
const toIso = (v: string) => (v ? new Date(v).toISOString() : null);

function targetText(a: Ann, label: (c: string | null) => string): string {
  if (a.targetType === "track")
    return `Track ${label(a.targetTrack)}`;
  if (a.targetType === "job") return `Lowongan ${a.jobTitle ?? ""}`;
  return "Semua pengunjung portal";
}

/** Pengumuman resmi (BRD 2.1): draft, terbit, tarik. Isi teks polos; tidak ada hapus permanen. */
export function AnnouncementsPage() {
  const tracks = useTracks();
  const q = useQuery<{ items: Ann[] }>("/staff/announcements");
  const [edit, setEdit] = useState<Ann | "new" | null>(null);
  const [withdraw, setWithdraw] = useState<Ann | null>(null);
  const [pub, setPub] = useState<Ann | null>(null);
  const [notify, setNotify] = useState(false);
  const [err, setErr] = useState<ApiError | null>(null);
  const toast = useToast();

  const publish = async (a: Ann) => {
    setErr(null);
    try {
      const out = await post<Ann>(`/staff/announcements/${a.id}/publish`, {
        version: a.version,
        notify,
      });
      toast(
        "success",
        out.notifiedCount != null
          ? `Pengumuman diterbitkan dan diantre ke ${out.notifiedCount} pelamar.`
          : "Pengumuman diterbitkan.",
      );
      setPub(null);
      q.reload();
    } catch (e) {
      setErr(e as ApiError);
    }
  };

  return (
    <div className="max-w-5xl">
      <PageHeader
        title="Pengumuman"
        subtitle="Pengumuman resmi di portal karier dan halaman lowongan. Isi ditampilkan sebagai teks biasa. Pengumuman tidak dapat dihapus; tarik bila tidak berlaku lagi."
        actions={
          <Button variant="primary" onClick={() => setEdit("new")}>
            Buat pengumuman
          </Button>
        }
      />
      {err ? (
        <div className="mb-4">
          <Alert tone="danger">{err.message}</Alert>
        </div>
      ) : null}
      <PageState
        loading={q.loading}
        error={q.error}
        onRetry={q.reload}
        empty={q.data?.items.length === 0}
        emptyText="Belum ada pengumuman."
      >
        <ul className="divide-y divide-line border-y border-line">
          {q.data?.items.map((a) => (
            <li
              key={a.id}
              className="flex flex-wrap items-start justify-between gap-3 py-4"
            >
              <div className="min-w-0 max-w-2xl">
                <div className="flex flex-wrap items-center gap-2">
                  <p className="text-[17px] font-semibold">{a.title}</p>
                  <Badge status={badgeStatus[a.status]}>
                    {statusText[a.status]}
                  </Badge>
                </div>
                <p className="text-sm text-ink-2">
                  {targetText(a, tracks.label)} · Tampil {fmtDateTime(a.visibleFrom)}
                  {a.visibleUntil
                    ? ` sampai ${fmtDateTime(a.visibleUntil)}`
                    : ", tanpa batas akhir"}
                </p>
                <p className="text-[13px] text-ink-2">
                  Diubah {fmtDateTime(a.updatedAt)} oleh{" "}
                  {a.updatedByName ?? "-"} · versi {a.version}
                  {a.status === "withdrawn"
                    ? ` · Ditarik: ${a.withdrawReason}`
                    : ""}
                </p>
                {a.notifiedCount != null ? (
                  <p className="text-[13px] text-ink-2">
                    Dikirim lewat email ke {a.notifiedCount} pelamar aktif
                    {a.notifiedAt
                      ? ` (diantre ${fmtDateTime(a.notifiedAt)}, terkirim mulai waktu tampil)`
                      : ""}
                  </p>
                ) : null}
              </div>
              {a.status !== "withdrawn" ? (
                <div className="flex flex-wrap gap-2">
                  <Button
                    size="sm"
                    onClick={() => setEdit(a)}
                    aria-label={`Ubah ${a.title}`}
                  >
                    Ubah
                  </Button>
                  {a.status === "draft" ? (
                    <Button
                      size="sm"
                      variant="primary"
                      onClick={() => {
                        setErr(null);
                        setNotify(false);
                        setPub(a);
                      }}
                      aria-label={`Terbitkan ${a.title}`}
                    >
                      Terbitkan
                    </Button>
                  ) : null}
                  <Button
                    size="sm"
                    variant="ghost"
                    onClick={() => setWithdraw(a)}
                    aria-label={`Tarik ${a.title}`}
                  >
                    Tarik
                  </Button>
                </div>
              ) : null}
            </li>
          ))}
        </ul>
      </PageState>
      {edit ? (
        <AnnouncementDialog
          current={edit === "new" ? null : edit}
          onClose={() => setEdit(null)}
          onSaved={() => {
            setEdit(null);
            q.reload();
          }}
        />
      ) : null}
      {pub ? (
        <Dialog
          open
          onOpenChange={(o) => !o && setPub(null)}
          title={`Terbitkan ${pub.title}`}
          description={`Pengumuman tampil untuk sasaran: ${targetText(pub, tracks.label)}, mulai ${fmtDateTime(pub.visibleFrom)}.`}
        >
          {err ? <Alert tone="danger">{err.message}</Alert> : null}
          <label className="flex items-start gap-3">
            <input
              type="checkbox"
              className="mt-1 size-5"
              checked={notify}
              onChange={(e) => setNotify(e.target.checked)}
            />
            <span>
              Kirim juga lewat email ke kandidat yang lamarannya masih berjalan
              pada sasaran ini (dan WhatsApp bagi yang menyetujui).
              <span className="block text-sm text-ink-2">
                Hanya bisa dipilih sekali, saat terbit. Pesan terkirim mulai
                waktu tampil; menarik pengumuman menghentikan pesan yang belum
                terkirim.
              </span>
            </span>
          </label>
          <div className="mt-4 flex justify-end gap-2">
            <Button onClick={() => setPub(null)}>Batal</Button>
            <Button variant="primary" onClick={() => publish(pub)}>
              Terbitkan
            </Button>
          </div>
        </Dialog>
      ) : null}
      {withdraw ? (
        <WithdrawDialog
          a={withdraw}
          onClose={() => setWithdraw(null)}
          onDone={() => {
            setWithdraw(null);
            toast("success", "Pengumuman ditarik dan tidak tampil lagi.");
            q.reload();
          }}
        />
      ) : null}
    </div>
  );
}

function AnnouncementDialog({
  current,
  onClose,
  onSaved,
}: {
  current: Ann | null;
  onClose: () => void;
  onSaved: () => void;
}) {
  const tracks = useTracks();
  const jobs = useQuery<{ items: Schemas["StaffJob"][] }>("/staff/jobs");
  const toast = useToast();
  const [f, setF] = useState({
    title: current?.title ?? "",
    body: current?.body ?? "",
    targetType: current?.targetType ?? "all",
    targetTrack: current?.targetTrack ?? "",
    targetJobId: current?.targetJobId ?? "",
    visibleFrom: toLocal(current?.visibleFrom ?? new Date().toISOString()),
    visibleUntil: toLocal(current?.visibleUntil),
  });
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState<ApiError | null>(null);
  const set = (k: keyof typeof f, v: string) => setF({ ...f, [k]: v });
  const fe = err?.fieldErrors ?? {};

  const save = async () => {
    setBusy(true);
    setErr(null);
    const body = {
      title: f.title,
      body: f.body,
      targetType: f.targetType,
      targetTrack: f.targetType === "track" ? f.targetTrack || null : null,
      targetJobId: f.targetType === "job" ? f.targetJobId || null : null,
      visibleFrom: toIso(f.visibleFrom),
      visibleUntil: toIso(f.visibleUntil),
    };
    try {
      if (current)
        await put(`/staff/announcements/${current.id}`, {
          ...body,
          version: current.version,
        });
      else await post("/staff/announcements", body);
      toast(
        "success",
        current
          ? "Pengumuman disimpan."
          : "Draft pengumuman dibuat. Terbitkan agar tampil.",
      );
      onSaved();
    } catch (e) {
      setErr(e as ApiError);
    } finally {
      setBusy(false);
    }
  };

  return (
    <Dialog
      open
      onOpenChange={(o) => !o && onClose()}
      title={current ? "Ubah pengumuman" : "Buat pengumuman"}
      description={
        current?.status === "published"
          ? "Pengumuman ini sudah terbit; perubahan langsung tampil di portal dan dicatat di audit."
          : "Disimpan sebagai draft."
      }
    >
      {err && !Object.keys(fe).length ? (
        <Alert tone="danger">{err.message}</Alert>
      ) : null}
      <div className="grid gap-3">
        <Field
          label="Judul"
          required
          error={fe.title}
          hint="3 sampai 200 karakter."
        >
          {({ id, describedBy, invalid }) => (
            <Input
              id={id}
              aria-describedby={describedBy}
              invalid={invalid}
              maxLength={200}
              value={f.title}
              onChange={(e) => set("title", e.target.value)}
            />
          )}
        </Field>
        <Field
          label="Isi"
          required
          error={fe.body}
          hint="Teks biasa, maksimal 5000 karakter. Tag HTML tampil apa adanya."
        >
          {({ id, describedBy, invalid }) => (
            <Textarea
              id={id}
              aria-describedby={describedBy}
              invalid={invalid}
              maxLength={5000}
              value={f.body}
              onChange={(e) => set("body", e.target.value)}
            />
          )}
        </Field>
        <div className="grid gap-3 sm:grid-cols-2">
          <Field label="Sasaran" required error={fe.targetType}>
            {({ id, describedBy, invalid }) => (
              <Select
                id={id}
                aria-describedby={describedBy}
                invalid={invalid}
                value={f.targetType}
                onChange={(e) => set("targetType", e.target.value)}
              >
                <option value="all">Semua pengunjung portal</option>
                <option value="track">Satu track</option>
                <option value="job">Satu lowongan</option>
              </Select>
            )}
          </Field>
          {f.targetType === "track" ? (
            <Field label="Track" required error={fe.targetTrack}>
              {({ id, describedBy, invalid }) => (
                <Select
                  id={id}
                  aria-describedby={describedBy}
                  invalid={invalid}
                  value={f.targetTrack}
                  onChange={(e) => set("targetTrack", e.target.value)}
                >
                  <option value="">Pilih track</option>
                  {tracks.active.map((t) => (
                    <option key={t.code} value={t.code}>
                      {t.name}
                    </option>
                  ))}
                </Select>
              )}
            </Field>
          ) : null}
          {f.targetType === "job" ? (
            <Field
              label="Lowongan"
              required
              error={fe.targetJobId}
              hint="Tampil di halaman lowongan dan akun kandidat yang melamarnya."
            >
              {({ id, describedBy, invalid }) => (
                <Select
                  id={id}
                  aria-describedby={describedBy}
                  invalid={invalid}
                  value={f.targetJobId}
                  onChange={(e) => set("targetJobId", e.target.value)}
                >
                  <option value="">Pilih lowongan</option>
                  {(jobs.data?.items ?? []).map((j) => (
                    <option key={j.id} value={j.id}>
                      {j.title}
                    </option>
                  ))}
                </Select>
              )}
            </Field>
          ) : null}
          <Field label="Tampil mulai" required error={fe.visibleFrom}>
            {({ id, describedBy, invalid }) => (
              <Input
                id={id}
                aria-describedby={describedBy}
                invalid={invalid}
                type="datetime-local"
                value={f.visibleFrom}
                onChange={(e) => set("visibleFrom", e.target.value)}
              />
            )}
          </Field>
          <Field
            label="Tampil sampai"
            error={fe.visibleUntil}
            hint="Kosongkan bila tanpa batas akhir."
          >
            {({ id, describedBy, invalid }) => (
              <Input
                id={id}
                aria-describedby={describedBy}
                invalid={invalid}
                type="datetime-local"
                value={f.visibleUntil}
                onChange={(e) => set("visibleUntil", e.target.value)}
              />
            )}
          </Field>
        </div>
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

function WithdrawDialog({
  a,
  onClose,
  onDone,
}: {
  a: Ann;
  onClose: () => void;
  onDone: () => void;
}) {
  const [reason, setReason] = useState("");
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState<ApiError | null>(null);
  const submit = async () => {
    setBusy(true);
    setErr(null);
    try {
      await post(`/staff/announcements/${a.id}/withdraw`, {
        version: a.version,
        reason,
      });
      onDone();
    } catch (e) {
      setErr(e as ApiError);
    } finally {
      setBusy(false);
    }
  };
  return (
    <Dialog
      open
      onOpenChange={(o) => !o && onClose()}
      title={`Tarik "${a.title}"?`}
      description="Pengumuman tidak tampil lagi, tetapi tetap tersimpan beserta alasannya."
    >
      {err && !err.fieldErrors.reason ? (
        <Alert tone="danger">{err.message}</Alert>
      ) : null}
      <Field
        label="Alasan penarikan"
        required
        error={err?.fieldErrors.reason}
        hint="5 sampai 500 karakter."
      >
        {({ id, describedBy, invalid }) => (
          <Textarea
            id={id}
            aria-describedby={describedBy}
            invalid={invalid}
            className="min-h-11"
            maxLength={500}
            value={reason}
            onChange={(e) => setReason(e.target.value)}
          />
        )}
      </Field>
      <div className="mt-4 flex justify-end gap-2">
        <Button onClick={onClose}>Batal</Button>
        <Button variant="primary" busy={busy} onClick={submit}>
          Tarik pengumuman
        </Button>
      </div>
    </Dialog>
  );
}
