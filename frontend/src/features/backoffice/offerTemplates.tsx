import { useState } from "react";
import { ApiError, post, put, type Schemas } from "../../lib/api";
import { fmtDateTime } from "../../lib/format";
import { useTracks } from "../../lib/tracks";
import { useQuery } from "../../lib/useQuery";
import { Alert, Badge, Button, Dialog, Field, Input, PageHeader, PageState, Select, Textarea, useToast } from "../../ui";

// Template kontrak (pekerjaan 2-6, BRD 8.5 Offering/PKWT): draf disunting, setiap terbit menjadi versi immutable,
// penerbit wajib berbeda dari penyunting draf terakhir. Juga master checklist onboarding per track.

type Draft = Schemas["ContractTemplateDraft"];
type Version = Schemas["ContractTemplateVersion"];
type Listing = {
  drafts: Draft[];
  versions: Version[];
  placeholders: { key: string; label: string }[];
  required: Record<string, string[]>;
  tracks: string[];
  canEdit: boolean;
  canPublish: boolean;
  me: string;
};
type TaskTpl = Schemas["OnboardingTaskTemplate"];
type DraftForm = { kind: string; track: string; title: string; body: string; note: string; expectedVersion: number };

const kindLabel: Record<string, string> = { offering_letter: "Offering Letter", pkwt: "PKWT", pkwtt: "PKWTT" };
function useTrackName() {
  const { label } = useTracks();
  return (t: string) => (t ? label(t) : "Semua track");
}
const keyOf = (kind: string, track: string) => `${kind}|${track}`;

export function ContractTemplatesPage() {
  const trackName = useTrackName();
  const q = useQuery<Listing>("/offer-templates");
  const [edit, setEdit] = useState<DraftForm | null>(null);
  const [history, setHistory] = useState<string | null>(null);
  const toast = useToast();
  const [err, setErr] = useState<ApiError | null>(null);
  const publish = async (d: Draft) => {
    setErr(null);
    try {
      const v = await post<Version>("/offer-templates/publish", { kind: d.kind, track: d.track, draftVersion: d.version });
      toast("success", `${kindLabel[d.kind]} (${trackName(d.track)}) versi ${v.version} terbit.`);
      q.reload();
    } catch (e) {
      setErr(e as ApiError);
    }
  };
  const data = q.data;
  const latest = (kind: string, track: string) => data?.versions.filter((v) => v.kind === kind && v.track === track).sort((a, b) => b.version - a.version)[0];
  return (
    <div className="max-w-4xl">
      <PageHeader
        title="Template kontrak"
        subtitle="Offering Letter, PKWT, dan PKWTT. Template khusus track menggantikan template umum. Isi template wajib ditinjau Legal; setiap terbit menjadi versi baru dan offer lama tetap memakai teks saat dibuat."
        actions={
          data?.canEdit ? (
            <Button variant="primary" onClick={() => setEdit({ kind: "offering_letter", track: "", title: "", body: "", note: "", expectedVersion: 0 })}>
              Template baru
            </Button>
          ) : null
        }
      />
      {err ? <Alert tone="danger">{err.message}</Alert> : null}
      <PageState loading={q.loading} error={q.error} onRetry={q.reload} empty={data?.drafts.length === 0} emptyText="Belum ada template kontrak. Offer tidak dapat dibuat sebelum template terbit.">
        <ul className="divide-y divide-line border-y border-line">
          {data?.drafts.map((d) => {
            const v = latest(d.kind, d.track);
            const pending = !v || v.title !== d.title || v.body !== d.body;
            const self = d.updatedBy === data.me;
            return (
              <li key={keyOf(d.kind, d.track)} className="py-4">
                <div className="flex flex-wrap items-center gap-2">
                  <p className="font-semibold">
                    {kindLabel[d.kind]} · {trackName(d.track)}
                  </p>
                  <Badge status={v ? "published" : "draft"}>{v ? `Terbit versi ${v.version}` : "Belum terbit"}</Badge>
                  {pending ? <Badge status="draft">Draf berubah, belum terbit</Badge> : null}
                </div>
                <p className="text-sm text-ink-2">
                  {d.title} · draf disunting {d.updatedByName}, {fmtDateTime(d.updatedAt)}
                  {v ? ` · versi ${v.version} diterbitkan ${v.publishedByName}, ${fmtDateTime(v.publishedAt)}` : ""}
                </p>
                <div className="mt-2 flex flex-wrap gap-2">
                  {data.canEdit ? (
                    <Button size="sm" onClick={() => setEdit({ kind: d.kind, track: d.track, title: d.title, body: d.body, note: "", expectedVersion: d.version })}>
                      Ubah draf {kindLabel[d.kind]} {trackName(d.track)}
                    </Button>
                  ) : null}
                  {data.canPublish && pending ? (
                    <Button size="sm" variant="primary" disabled={self} onClick={() => publish(d)}>
                      Terbitkan
                    </Button>
                  ) : null}
                  <Button size="sm" onClick={() => setHistory(history === keyOf(d.kind, d.track) ? null : keyOf(d.kind, d.track))}>
                    Riwayat versi
                  </Button>
                </div>
                {data.canPublish && pending && self ? <p className="mt-1 text-sm text-ink-2">Anda penyunting terakhir; penerbitan harus oleh orang lain.</p> : null}
                {history === keyOf(d.kind, d.track) ? (
                  <ul className="mt-2 list-disc pl-5 text-sm">
                    {data.versions
                      .filter((x) => x.kind === d.kind && x.track === d.track)
                      .map((x) => (
                        <li key={x.id}>
                          Versi {x.version}: {x.title} · disusun {x.draftedByName}, diterbitkan {x.publishedByName} {fmtDateTime(x.publishedAt)}
                          {x.note ? ` · ${x.note}` : ""}
                        </li>
                      ))}
                  </ul>
                ) : null}
              </li>
            );
          })}
        </ul>
      </PageState>
      {edit && data ? (
        <DraftDialog
          init={edit}
          listing={data}
          onClose={() => setEdit(null)}
          onSaved={() => {
            setEdit(null);
            q.reload();
          }}
        />
      ) : null}
      <TaskTemplates />
    </div>
  );
}

function DraftDialog({ init, listing, onClose, onSaved }: { init: DraftForm; listing: Listing; onClose: () => void; onSaved: () => void }) {
  const trackName = useTrackName();
  const toast = useToast();
  const [f, setF] = useState(init);
  const [err, setErr] = useState<ApiError | null>(null);
  const [preview, setPreview] = useState<{ rendered: string; fieldErrors: Record<string, string> } | null>(null);
  const [busy, setBusy] = useState(false);
  const isNew = init.expectedVersion === 0;
  const existing = isNew ? listing.drafts.find((d) => d.kind === f.kind && d.track === f.track) : undefined;
  const save = async () => {
    setBusy(true);
    setErr(null);
    try {
      await put("/offer-templates/draft", { ...f, expectedVersion: existing ? existing.version : f.expectedVersion });
      toast("success", "Draf template disimpan. Penerbitan dilakukan orang lain.");
      onSaved();
    } catch (e) {
      setErr(e as ApiError);
    } finally {
      setBusy(false);
    }
  };
  const runPreview = async () => {
    setErr(null);
    try {
      setPreview(await post("/offer-templates/preview", f));
    } catch (e) {
      setErr(e as ApiError);
    }
  };
  const fe = err?.fieldErrors ?? {};
  return (
    <Dialog open onOpenChange={(o) => (o ? null : onClose())} title={isNew ? "Template baru" : `Ubah draf ${kindLabel[f.kind]} (${trackName(f.track)})`}>
      {err && Object.keys(fe).length === 0 ? <Alert tone="danger">{err.message}</Alert> : null}
      <div className="flex flex-col gap-3">
        {isNew ? (
          <>
            <Field label="Jenis" required error={fe.kind}>
              {({ id }) => (
                <Select id={id} value={f.kind} onChange={(e) => setF({ ...f, kind: e.target.value })}>
                  {Object.entries(kindLabel).map(([k, v]) => (
                    <option key={k} value={k}>
                      {v}
                    </option>
                  ))}
                </Select>
              )}
            </Field>
            <Field label="Berlaku untuk track" error={fe.track}>
              {({ id }) => (
                <Select id={id} value={f.track} onChange={(e) => setF({ ...f, track: e.target.value })}>
                  <option value="">Semua track</option>
                  {listing.tracks.map((t) => (
                    <option key={t} value={t}>
                      {trackName(t)}
                    </option>
                  ))}
                </Select>
              )}
            </Field>
            {existing ? <Alert tone="info">Draf untuk jenis dan track ini sudah ada; menyimpan akan menggantikan isinya.</Alert> : null}
          </>
        ) : null}
        <Field label="Judul" required error={fe.title}>
          {({ id, invalid }) => <Input id={id} invalid={invalid} maxLength={200} value={f.title} onChange={(e) => setF({ ...f, title: e.target.value })} />}
        </Field>
        <Field label="Isi template" required hint={`Placeholder wajib: ${(listing.required[f.kind] ?? []).map((p) => `{{${p}}}`).join(", ")}.`} error={fe.body}>
          {({ id, invalid }) => <Textarea id={id} invalid={invalid} rows={14} maxLength={20000} value={f.body} onChange={(e) => setF({ ...f, body: e.target.value })} />}
        </Field>
        <details className="text-sm">
          <summary className="cursor-pointer text-primary">Daftar placeholder</summary>
          <ul className="mt-1 list-disc pl-5">
            {listing.placeholders.map((p) => (
              <li key={p.key}>
                <code>{`{{${p.key}}}`}</code>: {p.label}
              </li>
            ))}
          </ul>
        </details>
        <Field label="Catatan perubahan" hint="Contoh: revisi pasal upah sesuai tinjauan Legal." error={fe.note}>
          {({ id, invalid }) => <Input id={id} invalid={invalid} maxLength={500} value={f.note} onChange={(e) => setF({ ...f, note: e.target.value })} />}
        </Field>
        {preview ? (
          <section aria-label="Pratinjau template">
            {Object.values(preview.fieldErrors).length > 0 ? <Alert tone="danger">{Object.values(preview.fieldErrors)[0]}</Alert> : null}
            <p className="mb-1 text-sm text-ink-2">Pratinjau dengan data fiktif:</p>
            <pre className="max-h-72 overflow-auto whitespace-pre-wrap rounded-md border border-line bg-surface p-3 font-sans text-[15px]">{preview.rendered}</pre>
          </section>
        ) : null}
      </div>
      <div className="mt-4 flex justify-end gap-2">
        <Button onClick={onClose}>Batal</Button>
        <Button onClick={runPreview}>Pratinjau</Button>
        <Button variant="primary" busy={busy} onClick={save}>
          Simpan draf
        </Button>
      </div>
    </Dialog>
  );
}

const emptyTask = { track: "", label: "", description: "", required: true, active: true, sortOrder: 100, expectedVersion: 0 };

function TaskTemplates() {
  const trackName = useTrackName();
  const q = useQuery<{ items: TaskTpl[]; tracks: string[]; canEdit: boolean }>("/onboarding/task-templates");
  const toast = useToast();
  const [edit, setEdit] = useState<{ id: string | null; f: typeof emptyTask } | null>(null);
  const [err, setErr] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  const save = async () => {
    if (!edit) return;
    setBusy(true);
    setErr(null);
    try {
      if (edit.id) await put(`/onboarding/task-templates/${edit.id}`, edit.f);
      else await post("/onboarding/task-templates", edit.f);
      toast("success", "Tugas onboarding disimpan.");
      setEdit(null);
      q.reload();
    } catch (e) {
      setErr(e as ApiError);
    } finally {
      setBusy(false);
    }
  };
  const fe = err?.fieldErrors ?? {};
  const set = (k: keyof typeof emptyTask, v: string | boolean | number) => edit && setEdit({ ...edit, f: { ...edit.f, [k]: v } });
  return (
    <section aria-label="Checklist onboarding" className="mt-10">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h2 className="text-[20px]">Checklist onboarding</h2>
          <p className="text-sm text-ink-2">Disalin ke lamaran saat kandidat menerima offer. Tugas wajib harus selesai sebelum lamaran dapat dinyatakan diterima. Tugas dinonaktifkan, bukan dihapus.</p>
        </div>
        {q.data?.canEdit ? (
          <Button onClick={() => { setErr(null); setEdit({ id: null, f: emptyTask }); }}>
            Tambah tugas
          </Button>
        ) : null}
      </div>
      <PageState loading={q.loading} error={q.error} onRetry={q.reload} empty={q.data?.items.length === 0} emptyText="Belum ada tugas onboarding.">
        <ul className="mt-3 divide-y divide-line border-y border-line">
          {q.data?.items.map((t) => (
            <li key={t.id} className="flex flex-wrap items-center justify-between gap-3 py-3">
              <div>
                <p className="font-semibold">{t.label}</p>
                <p className="text-sm text-ink-2">
                  {trackName(t.track)} · {t.required ? "wajib" : "opsional"}
                  {t.description ? ` · ${t.description}` : ""}
                </p>
              </div>
              <div className="flex items-center gap-2">
                <Badge status={t.active ? "success" : "draft"}>{t.active ? "Aktif" : "Nonaktif"}</Badge>
                {q.data?.canEdit ? (
                  <Button
                    size="sm"
                    onClick={() => {
                      setErr(null);
                      setEdit({ id: t.id, f: { track: t.track, label: t.label, description: t.description, required: t.required, active: t.active, sortOrder: t.sortOrder, expectedVersion: t.version } });
                    }}
                  >
                    Ubah {t.label}
                  </Button>
                ) : null}
              </div>
            </li>
          ))}
        </ul>
      </PageState>
      {edit ? (
        <Dialog open onOpenChange={(o) => (o ? null : setEdit(null))} title={edit.id ? "Ubah tugas onboarding" : "Tambah tugas onboarding"}>
          {err && Object.keys(fe).length === 0 ? <Alert tone="danger">{err.message}</Alert> : null}
          <div className="flex flex-col gap-3">
            {!edit.id ? (
              <Field label="Track" error={fe.track}>
                {({ id }) => (
                  <Select id={id} value={edit.f.track} onChange={(e) => set("track", e.target.value)}>
                    <option value="">Semua track</option>
                    {q.data?.tracks.map((t) => (
                      <option key={t} value={t}>
                        {trackName(t)}
                      </option>
                    ))}
                  </Select>
                )}
              </Field>
            ) : null}
            <Field label="Nama tugas" required error={fe.label}>{({ id, invalid }) => <Input id={id} invalid={invalid} maxLength={200} value={edit.f.label} onChange={(e) => set("label", e.target.value)} />}</Field>
            <Field label="Keterangan" error={fe.description}>{({ id, invalid }) => <Textarea id={id} invalid={invalid} maxLength={500} value={edit.f.description} onChange={(e) => set("description", e.target.value)} />}</Field>
            <Field label="Urutan" error={fe.sortOrder}>{({ id, invalid }) => <Input id={id} invalid={invalid} type="number" min={0} max={1000} value={edit.f.sortOrder} onChange={(e) => set("sortOrder", Number(e.target.value))} />}</Field>
            <label className="flex items-center gap-2 text-[15px]">
              <input type="checkbox" className="h-5 w-5" checked={edit.f.required} onChange={(e) => set("required", e.target.checked)} />
              Wajib selesai sebelum diterima
            </label>
            {edit.id ? (
              <label className="flex items-center gap-2 text-[15px]">
                <input type="checkbox" className="h-5 w-5" checked={edit.f.active} onChange={(e) => set("active", e.target.checked)} />
                Aktif (disalin untuk offer berikutnya)
              </label>
            ) : null}
          </div>
          <div className="mt-4 flex justify-end gap-2">
            <Button onClick={() => setEdit(null)}>Batal</Button>
            <Button variant="primary" busy={busy} onClick={save}>
              Simpan
            </Button>
          </div>
        </Dialog>
      ) : null}
    </section>
  );
}
