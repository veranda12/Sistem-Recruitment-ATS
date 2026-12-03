import { type Schemas } from "../../lib/api";
import { fmtDate, fmtDateTime } from "../../lib/format";
import { Button } from "../../ui";

// Surat rujukan MCU untuk kandidat (pekerjaan 2-5, BRD 8.5 "Surat MCU"): klinik, alamat, jadwal, instruksi, masa
// berlaku. Dicetak dari browser; hasil MCU tidak pernah ditampilkan ke kandidat.

type Ref = Schemas["CandidateMcuReferral"];

const printLetter = (id: string) => {
  const el = document.querySelector(`[data-mcu-letter="${id}"]`);
  el?.classList.add("print-target");
  document.body.dataset.printMcu = id;
  const done = () => {
    delete document.body.dataset.printMcu;
    el?.classList.remove("print-target");
    window.removeEventListener("afterprint", done);
  };
  window.addEventListener("afterprint", done);
  window.print();
};

export function McuLetters({ items, jobTitle, candidateName }: { items: Ref[]; jobTitle: string; candidateName: string }) {
  if (items.length === 0) return null;
  return (
    <section aria-label="Surat rujukan MCU" className="mb-6 flex flex-col gap-3">
      {items.map((r) => (
        <article key={r.id} data-mcu-letter={r.id} className="mcu-letter rounded-lg border border-line bg-white p-4">
          <h2 className="text-[20px]">Surat rujukan pemeriksaan kesehatan (MCU)</h2>
          <p className="text-sm text-ink-2">{r.status === "completed" ? "Pemeriksaan sudah dilakukan; hasil diterima tim rekrutmen." : "Bawa surat ini dan KTP saat datang ke klinik."}</p>
          <dl className="mt-3 grid grid-cols-1 gap-x-4 gap-y-2 text-[15px] sm:grid-cols-[180px_1fr]">
            <dt className="text-ink-2">Nama</dt>
            <dd>{candidateName}</dd>
            <dt className="text-ink-2">Lamaran</dt>
            <dd>{jobTitle}</dd>
            <dt className="text-ink-2">Jenis</dt>
            <dd>{r.kind === "ulang" ? "MCU ulang" : "MCU awal"}</dd>
            <dt className="text-ink-2">Klinik</dt>
            <dd>{r.clinicName}</dd>
            <dt className="text-ink-2">Alamat</dt>
            <dd>
              {r.clinicAddress}, {r.clinicCity}
              {r.clinicPhone ? ` · telepon ${r.clinicPhone}` : ""}
            </dd>
            <dt className="text-ink-2">Jadwal</dt>
            <dd>
              {fmtDateTime(r.scheduledAt)} ({r.timezone})
            </dd>
            <dt className="text-ink-2">Berlaku sampai</dt>
            <dd>{fmtDate(r.referralValidUntil)}</dd>
            {r.instructions ? (
              <>
                <dt className="text-ink-2">Instruksi</dt>
                <dd className="whitespace-pre-line">{r.instructions}</dd>
              </>
            ) : null}
          </dl>
          {r.status === "scheduled" ? (
            <div className="mt-3 print:hidden">
              <Button variant="secondary" onClick={() => printLetter(r.id)}>
                Cetak surat rujukan
              </Button>
            </div>
          ) : null}
        </article>
      ))}
    </section>
  );
}
