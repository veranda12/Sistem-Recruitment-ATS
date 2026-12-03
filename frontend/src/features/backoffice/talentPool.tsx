import { useState, type FormEvent } from "react";
import { ApiError, post, type Schemas } from "../../lib/api";
import { fmtDateTime, statusLabel } from "../../lib/format";
import { useTracks } from "../../lib/tracks";
import { useQuery } from "../../lib/useQuery";
import {
  Alert,
  Button,
  Dialog,
  Field,
  Input,
  PageHeader,
  PageState,
  Select,
  useToast,
} from "../../ui";

// Talent pool untuk staf (pekerjaan 2-10 bagian d, BRD 7.5, UAT-23): cari kandidat yang opt-in, undang melamar.

type Member = Schemas["TalentPoolMember"];

const educationLabel: Record<string, string> = {
  SMA_SMK: "SMA/SMK",
  D3: "D3",
  S1_D4: "S1/D4",
  S2: "S2",
  S3: "S3",
};

export function TalentPoolPage() {
  const tracks = useTracks();
  const [form, setForm] = useState({ q: "", track: "", minEducation: "" });
  const [query, setQuery] = useState("");
  const q = useQuery<{ items: Member[]; limit: number }>(
    `/staff/talent-pool${query}`,
  );
  const [invite, setInvite] = useState<Member | null>(null);

  const search = (e: FormEvent) => {
    e.preventDefault();
    const p = new URLSearchParams();
    if (form.q.trim()) p.set("q", form.q.trim());
    if (form.track) p.set("track", form.track);
    if (form.minEducation) p.set("minEducation", form.minEducation);
    setQuery(p.size ? `?${p}` : "");
  };

  return (
    <div className="max-w-5xl">
      <PageHeader
        title="Talent pool"
        subtitle="Kandidat yang menyetujui dihubungi untuk lowongan lain. Persetujuan dapat dicabut kandidat kapan saja; kandidat yang mencabut langsung hilang dari daftar. Pencarian dan undangan tercatat di audit."
      />
      <form
        onSubmit={search}
        className="mb-4 grid gap-3 sm:grid-cols-[1fr_180px_180px_auto] sm:items-end"
        aria-label="Cari talent pool"
      >
        <Field label="Nama atau kota">
          {({ id }) => (
            <Input
              id={id}
              value={form.q}
              maxLength={100}
              onChange={(e) => setForm({ ...form, q: e.target.value })}
            />
          )}
        </Field>
        <Field label="Pernah melamar track">
          {({ id }) => (
            <Select
              id={id}
              value={form.track}
              onChange={(e) => setForm({ ...form, track: e.target.value })}
            >
              <option value="">Semua</option>
              {tracks.all.map((t) => (
                <option key={t.code} value={t.code}>
                  {t.name}
                </option>
              ))}
            </Select>
          )}
        </Field>
        <Field label="Pendidikan minimal">
          {({ id }) => (
            <Select
              id={id}
              value={form.minEducation}
              onChange={(e) =>
                setForm({ ...form, minEducation: e.target.value })
              }
            >
              <option value="">Semua</option>
              {["SMA_SMK", "D3", "S1_D4", "S2"].map((k) => (
                <option key={k} value={k}>
                  {educationLabel[k]}
                </option>
              ))}
            </Select>
          )}
        </Field>
        <Button type="submit" variant="primary">
          Cari
        </Button>
      </form>
      <PageState
        loading={q.loading}
        error={q.error}
        onRetry={q.reload}
        empty={q.data?.items.length === 0}
        emptyText="Tidak ada kandidat talent pool yang cocok."
      >
        <div className="overflow-x-auto">
          <table className="w-full border-collapse text-left text-[15px]">
            <thead>
              <tr className="border-b border-line text-sm text-ink-2">
                <th scope="col" className="py-2 pr-3">
                  Kandidat
                </th>
                <th scope="col" className="py-2 pr-3">
                  Pendidikan
                </th>
                <th scope="col" className="py-2 pr-3">
                  Lamaran terakhir
                </th>
                <th scope="col" className="py-2 pr-3">
                  Bergabung
                </th>
                <th scope="col" className="py-2">
                  Aksi
                </th>
              </tr>
            </thead>
            <tbody>
              {q.data?.items.map((m) => (
                <tr key={m.userId} className="border-b border-line align-top">
                  <td className="py-2 pr-3">
                    <p className="font-semibold">{m.fullName || "-"}</p>
                    <p className="text-sm text-ink-2">
                      {m.city || "Kota belum diisi"}
                    </p>
                  </td>
                  <td className="py-2 pr-3">
                    {m.education ? educationLabel[m.education] : "-"}
                  </td>
                  <td className="py-2 pr-3">
                    {m.lastApplication ? (
                      <>
                        <p>{m.lastApplication.jobTitle}</p>
                        <p className="text-sm text-ink-2">
                          {statusLabel[m.lastApplication.status] ??
                            m.lastApplication.status}{" "}
                          · {fmtDateTime(m.lastApplication.appliedAt)} ·{" "}
                          {m.applications} lamaran
                        </p>
                      </>
                    ) : (
                      <span className="text-ink-2">Belum pernah melamar</span>
                    )}
                  </td>
                  <td className="py-2 pr-3 text-sm">{fmtDateTime(m.since)}</td>
                  <td className="py-2">
                    <Button
                      size="sm"
                      onClick={() => setInvite(m)}
                      aria-label={`Undang ${m.fullName} melamar`}
                    >
                      Undang melamar
                    </Button>
                    {m.invitedJobIds.length ? (
                      <p className="mt-1 text-[13px] text-ink-2">
                        Sudah diundang ke {m.invitedJobIds.length} lowongan
                      </p>
                    ) : null}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
          {q.data && q.data.items.length >= q.data.limit ? (
            <p className="mt-2 text-sm text-ink-2">
              Menampilkan {q.data.limit} kandidat terbaru. Persempit pencarian
              untuk melihat yang lain.
            </p>
          ) : null}
        </div>
      </PageState>
      {invite ? (
        <InviteDialog
          member={invite}
          onClose={() => setInvite(null)}
          onDone={() => {
            setInvite(null);
            q.reload();
          }}
        />
      ) : null}
    </div>
  );
}

function InviteDialog({
  member,
  onClose,
  onDone,
}: {
  member: Member;
  onClose: () => void;
  onDone: () => void;
}) {
  const jobs = useQuery<{ items: Schemas["StaffJob"][] }>("/staff/jobs");
  const toast = useToast();
  const [jobId, setJobId] = useState("");
  const [err, setErr] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  const open = (jobs.data?.items ?? []).filter(
    (j) => j.status === "published" && !member.invitedJobIds.includes(j.id),
  );
  const submit = async () => {
    setErr(null);
    setBusy(true);
    try {
      await post(`/staff/talent-pool/${member.userId}/invitations`, { jobId });
      toast("success", `Undangan dikirim ke ${member.fullName}.`);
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
      title={`Undang ${member.fullName} melamar`}
      description="Kandidat menerima email (dan WhatsApp bila menyetujui) berisi tautan lowongan. Undangan bukan jaminan diterima; lamaran tetap melalui tahapan seleksi biasa."
    >
      {err && !Object.keys(err.fieldErrors).length ? (
        <Alert tone="danger">{err.message}</Alert>
      ) : null}
      <Field label="Lowongan" required error={err?.fieldErrors.jobId}>
        {({ id, describedBy, invalid }) => (
          <Select
            id={id}
            aria-describedby={describedBy}
            invalid={invalid}
            value={jobId}
            onChange={(e) => setJobId(e.target.value)}
          >
            <option value="">Pilih lowongan tayang</option>
            {open.map((j) => (
              <option key={j.id} value={j.id}>
                {j.title} ({j.unitName})
              </option>
            ))}
          </Select>
        )}
      </Field>
      <div className="mt-4 flex justify-end gap-2">
        <Button onClick={onClose}>Batal</Button>
        <Button
          variant="primary"
          busy={busy}
          disabled={!jobId}
          onClick={submit}
        >
          Kirim undangan
        </Button>
      </div>
    </Dialog>
  );
}
