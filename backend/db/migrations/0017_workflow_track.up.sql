-- Workflow dapat dikaitkan ke satu track. NULL = workflow umum, boleh dipakai lowongan OPERATOR dan STAFF.
-- Lowongan hanya boleh memakai workflow dengan track yang sama; lowongan MT_S1_D4 wajib memakai workflow track MT
-- (tes PC dan tiga interview, BRD 3.3 dan 8.3). Aturan diperiksa aplikasi saat lowongan dibuat dan diterbitkan.
ALTER TABLE workflows
    ADD COLUMN track text CHECK (track IS NULL OR track IN ('OPERATOR', 'STAFF', 'MT_S1_D4'));

-- Template track dari seed Paket 1 (0016). Database tanpa template ini tidak berubah.
UPDATE workflows SET track = CASE key
        WHEN 'track-operator' THEN 'OPERATOR'
        WHEN 'track-staff' THEN 'STAFF'
        WHEN 'track-mt-s1-d4' THEN 'MT_S1_D4'
    END
WHERE key IN ('track-operator', 'track-staff', 'track-mt-s1-d4');
