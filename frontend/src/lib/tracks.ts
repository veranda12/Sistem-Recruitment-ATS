import { useEffect, useState } from "react";
import { get, type Schemas } from "./api";
import { trackLabel } from "./format";

/** Track rekrutmen dari master data organisasi (GET /tracks, Pekerjaan 2-9). */
export type TrackItem = Schemas["TrackPublic"];

let cache: Promise<TrackItem[]> | null = null;
const listeners = new Set<() => void>();

function load(): Promise<TrackItem[]> {
  if (!cache) {
    cache = get<{ items: TrackItem[] }>("/tracks")
      .then((r) => r.items)
      .catch((e: unknown) => {
        cache = null;
        throw e;
      });
  }
  return cache;
}

/** Dipanggil halaman admin sesudah menambah/mengubah track agar semua pemakai memuat ulang. */
export function invalidateTracks() {
  cache = null;
  listeners.forEach((f) => f());
}

export type Tracks = {
  /** Semua track (termasuk nonaktif) urut master; untuk filter dan label data lama. */
  all: TrackItem[];
  /** Track aktif; satu-satunya pilihan untuk data baru (PTK, lowongan, pengumuman, template). */
  active: TrackItem[];
  label: (code: string | null | undefined) => string;
  loading: boolean;
};

export function useTracks(): Tracks {
  const [items, setItems] = useState<TrackItem[] | null>(null);
  const [tick, setTick] = useState(0);
  useEffect(() => {
    const f = () => setTick((t) => t + 1);
    listeners.add(f);
    return () => {
      listeners.delete(f);
    };
  }, []);
  useEffect(() => {
    let alive = true;
    load()
      .then((x) => alive && setItems(x))
      .catch(() => alive && setItems(null));
    return () => {
      alive = false;
    };
  }, [tick]);
  const all = items ?? [];
  const names = new Map(all.map((t) => [t.code, t.name]));
  return {
    all,
    active: all.filter((t) => t.active),
    // Sebelum termuat (atau bila gagal) pakai label bawaan, lalu kode mentah.
    label: (code) => (code ? (names.get(code) ?? trackLabel[code] ?? code) : ""),
    loading: items === null,
  };
}
