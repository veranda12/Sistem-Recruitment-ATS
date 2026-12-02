import { useState } from "react";
import { Link } from "react-router";
import { ApiError, post, type Schemas } from "../../lib/api";
import { fmtDateTime } from "../../lib/format";
import {
  consentPurposeLabel,
  consentSourceLabel,
  latestConsents,
  requestBadge,
  requestKindHint,
  requestKindLabel,
  requestOutcomeLabel,
  requestStatusLabel,
} from "../../lib/privacyLabels";
import { useQuery } from "../../lib/useQuery";
import { Alert, Badge, Button, Field, PageHeader, PageState, Select, Textarea, useToast } from "../../ui";

type Kind = Schemas["DataSubjectRequest"]["kind"];
type MyPrivacy = { requests: Schemas["DataSubjectRequest"][]; consents: Schemas["ConsentRecord"][] };

/** Privasi dan data saya (BRD 7.5, UAT-21): status persetujuan + riwayatnya, dan permintaan hak subjek data. */
export function PrivacyPage() {
  const q = useQuery<MyPrivacy>("/me/privacy");
  return (
    <div className="max-w-3xl">
      <PageHeader
        title="Privasi dan data saya"
        subtitle="Lihat persetujuan yang pernah Anda berikan, dan ajukan permintaan atas data pribadi Anda. Setiap permintaan dicatat dan ditanggapi petugas."
      />
      <PageState loading={q.loading} error={q.error} onRetry={q.reload}>
        {q.data ? (
          <>
            <Consents log={q.data.consents} />
            <NewRequest onDone={q.reload} />
            <MyRequests items={q.data.requests} onChange={q.reload} />
          </>
        ) : null}
      </PageState>
    </div>
  );
}

function Consents({ log }: { log: Schemas["ConsentRecord"][] }) {
  const latest = latestConsents(log);
  const status = (p: Schemas["ConsentRecord"]["purpose"]) => {
    const c = latest.get(p);
    if (!c) return "Belum pernah disetujui";
    return `${c.granted ? "Disetujui" : "Tidak disetujui / dicabut"} sejak ${fmtDateTime(c.createdAt)} (versi ${c.version})`;
  };
  return (
    <section aria-labelledby="persetujuan" className="mb-8">
      <h2 id="persetujuan" className="mb-2 text-[20px]">
        Persetujuan
      </h2>
      <ul className="divide-y divide-line border-y border-line">
        <li className="py-3">
          <p className="font-semibold">{consentPurposeLabel.privacy_notice}</p>
          <p className="text-sm text-ink-2">{status("privacy_notice")}. Disetujui saat mendaftar.</p>
        </li>
        <li className="py-3">
          <p className="font-semibold">{consentPurposeLabel.whatsapp}</p>
          <p className="text-sm text-ink-2">
            {status("whatsapp")}. Ubah di{" "}
            <Link className="text-primary underline" to="/akun/notifikasi">
              Kotak masuk
            </Link>
            .
          </p>
        </li>
        <li className="py-3">
          <p className="font-semibold">{consentPurposeLabel.talent_pool}</p>
          <p className="text-sm text-ink-2">
            {status("talent_pool")}. Ubah di{" "}
            <Link className="text-primary underline" to="/akun/profil">
              Profil
            </Link>
            .
          </p>
        </li>
      </ul>
      {log.length ? (
        <details className="mt-3">
          <summary className="inline-flex min-h-11 cursor-pointer items-center font-medium text-primary">Riwayat persetujuan ({log.length})</summary>
          <ul className="mt-2 text-sm">
            {log.map((c, i) => (
              <li key={i} className="py-1">
                {fmtDateTime(c.createdAt)}: {consentPurposeLabel[c.purpose]} {c.granted ? "disetujui" : "dicabut"} (versi {c.version}, {consentSourceLabel[c.source]})
              </li>
            ))}
          </ul>
        </details>
      ) : null}
    </section>
  );
}

function NewRequest({ onDone }: { onDone: () => void }) {
  const toast = useToast();
  const [kind, setKind] = useState<Kind | "">("");
  const [detail, setDetail] = useState("");
  const [err, setErr] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setErr(null);
    try {
      await post("/me/data-requests", { kind, detail });
      toast("success", "Permintaan terkirim. Anda akan menerima email saat permintaan selesai ditinjau.");
      setKind("");
      setDetail("");
      onDone();
    } catch (x) {
      setErr(x as ApiError);
    } finally {
      setBusy(false);
    }
  };
  return (
    <section aria-labelledby="ajukan" className="mb-8 rounded-md border border-line bg-surface p-4">
      <h2 id="ajukan" className="mb-1 text-[20px]">
        Ajukan permintaan
      </h2>
      <p className="mb-3 text-sm text-ink-2">Permintaan dari akun yang emailnya sudah terverifikasi dianggap berasal dari Anda. Satu permintaan per jenis dapat diproses dalam satu waktu.</p>
      {err && !Object.keys(err.fieldErrors).length ? (
        <div className="mb-3">
          <Alert tone="danger">{err.message}</Alert>
        </div>
      ) : null}
      <form onSubmit={submit} className="flex flex-col gap-3">
        <Field label="Jenis permintaan" required error={err?.fieldErrors.kind} hint={kind ? requestKindHint[kind] : undefined}>
          {({ id, describedBy, invalid }) => (
            <Select id={id} aria-describedby={describedBy} invalid={invalid} value={kind} onChange={(e) => setKind(e.target.value as Kind | "")}>
              <option value="">Pilih jenis</option>
              {(Object.keys(requestKindLabel) as Kind[]).map((k) => (
                <option key={k} value={k}>
                  {requestKindLabel[k]}
                </option>
              ))}
            </Select>
          )}
        </Field>
        <Field label="Uraian permintaan" required error={err?.fieldErrors.detail} hint="10 sampai 2000 karakter. Jangan menulis kata sandi atau nomor rekening.">
          {({ id, describedBy, invalid }) => (
            <Textarea id={id} aria-describedby={describedBy} invalid={invalid} value={detail} maxLength={2000} onChange={(e) => setDetail(e.target.value)} />
          )}
        </Field>
        <div>
          <Button type="submit" variant="primary" busy={busy}>
            Kirim permintaan
          </Button>
        </div>
      </form>
    </section>
  );
}

function MyRequests({ items, onChange }: { items: Schemas["DataSubjectRequest"][]; onChange: () => void }) {
  const toast = useToast();
  const [busy, setBusy] = useState<string | null>(null);
  const cancel = async (id: string) => {
    setBusy(id);
    try {
      await post(`/me/data-requests/${id}/cancel`);
      toast("success", "Permintaan dibatalkan.");
      onChange();
    } catch (x) {
      toast("danger", (x as ApiError).message);
    } finally {
      setBusy(null);
    }
  };
  return (
    <section aria-labelledby="permintaan-saya">
      <h2 id="permintaan-saya" className="mb-2 text-[20px]">
        Permintaan saya
      </h2>
      {items.length === 0 ? <p className="text-ink-2">Belum ada permintaan.</p> : null}
      <ul className="divide-y divide-line border-y border-line">
        {items.map((r) => (
          <li key={r.id} className="py-4">
            <div className="flex flex-wrap items-center gap-2">
              <span className="font-semibold">{requestKindLabel[r.kind]}</span>
              <Badge status={requestBadge[r.status]}>{requestStatusLabel[r.status]}</Badge>
              {r.outcome ? <span className="text-sm">{requestOutcomeLabel[r.outcome]}</span> : null}
            </div>
            <p className="text-sm text-ink-2">
              Diajukan {fmtDateTime(r.createdAt)}
              {r.status === "submitted" || r.status === "in_progress" ? ` · Ditanggapi paling lambat ${fmtDateTime(r.dueAt)}` : ""}
              {r.closedAt ? ` · Ditutup ${fmtDateTime(r.closedAt)}` : ""}
            </p>
            <p className="mt-2 whitespace-pre-line text-[15px]">{r.detail}</p>
            {r.response ? (
              <div className="mt-2 rounded-md border-l-4 border-primary bg-primary-soft px-3 py-2">
                <p className="text-sm font-semibold">Tanggapan petugas</p>
                <p className="whitespace-pre-line text-[15px]">{r.response}</p>
              </div>
            ) : null}
            <div className="mt-2 flex flex-wrap gap-2">
              {r.exportAvailable ? (
                <a
                  className="inline-flex min-h-11 items-center rounded-md border border-line px-4 font-medium text-primary hover:bg-surface"
                  href={`/api/v1/me/data-requests/${r.id}/export`}
                  download
                >
                  Unduh salinan data (berlaku sampai {fmtDateTime(r.exportUntil)})
                </a>
              ) : null}
              {r.status === "submitted" ? (
                <Button busy={busy === r.id} onClick={() => cancel(r.id)}>
                  Batalkan permintaan
                </Button>
              ) : null}
            </div>
          </li>
        ))}
      </ul>
    </section>
  );
}
