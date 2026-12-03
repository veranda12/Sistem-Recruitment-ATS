import { Link } from "react-router";
import { fmtDate } from "../../lib/format";
import { useTracks } from "../../lib/tracks";

type Item = {
  id: string;
  title: string;
  body: string;
  visibleFrom: string;
  targetTrack?: string | null;
  jobTitle?: string;
  jobSlug?: string;
};

/** Daftar pengumuman resmi. Isi selalu dirender sebagai teks (bukan HTML); baris baru dipertahankan. */
export function AnnouncementList({ items, title = "Pengumuman", headingLevel = 2 }: { items: Item[]; title?: string; headingLevel?: 2 | 3 }) {
  const tracks = useTracks();
  if (items.length === 0) return null;
  const H = headingLevel === 2 ? "h2" : "h3";
  return (
    <section aria-labelledby="pengumuman" className="mb-8">
      <H id="pengumuman" className={headingLevel === 2 ? "mb-3 text-[22px]" : "mb-2 text-[18px]"}>
        {title}
      </H>
      <ul className="flex flex-col gap-3">
        {items.map((a) => (
          <li key={a.id} className="rounded-md border border-line border-l-4 border-l-primary bg-white px-4 py-3">
            <p className="font-semibold">{a.title}</p>
            <p className="mt-0.5 text-[13px] text-ink-2">
              {fmtDate(a.visibleFrom)}
              {a.targetTrack ? ` · Track ${tracks.label(a.targetTrack)}` : ""}
              {a.jobTitle && a.jobSlug ? (
                <>
                  {" · "}
                  <Link className="text-primary underline" to={`/lowongan/${a.jobSlug}`}>
                    {a.jobTitle}
                  </Link>
                </>
              ) : null}
            </p>
            <p className="mt-2 whitespace-pre-line break-words text-[15px]">{a.body}</p>
          </li>
        ))}
      </ul>
    </section>
  );
}
