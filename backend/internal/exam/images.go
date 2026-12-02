package exam

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg" // dekoder JPEG untuk image.Decode
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"ats/db/sqlc"
	"ats/internal/auth"
	"ats/internal/platform"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	_ "golang.org/x/image/webp" // dekoder WebP untuk image.Decode
)

// Gambar soal (CFIT/figural, BRD 5.2). Examiner mengunggah PNG/JPEG/WebP ke bank soal; server mendekode lalu menyimpan
// ulang sebagai PNG (metadata, profil warna, dan muatan tersembunyi terbuang). Teks soal/opsi merujuk gambar dengan token
// [gambar:<id>]. Peserta hanya dapat mengambil gambar yang dirujuk butir percobaannya sendiri.

const (
	MaxImageBytes    = 2 << 20
	MaxImageSide     = 2000
	examImagesDir    = "exam-images"
	imageCacheMaxAge = 300
)

var imageTokenRe = regexp.MustCompile(`\[gambar:([0-9a-fA-F-]{36})\]`)

// imageRefs: ID gambar unik yang dirujuk teks (urutan kemunculan).
func imageRefs(texts ...string) []uuid.UUID {
	seen := map[uuid.UUID]bool{}
	var out []uuid.UUID
	for _, t := range texts {
		for _, m := range imageTokenRe.FindAllStringSubmatch(t, -1) {
			if id, err := uuid.Parse(m[1]); err == nil && !seen[id] {
				seen[id] = true
				out = append(out, id)
			}
		}
	}
	return out
}

var errImageFormat = errors.New("format gambar")

// reencodePNG mendekode gambar (dimensi diperiksa dari header sebelum dekode penuh) dan menyimpan ulang sebagai PNG.
func reencodePNG(data []byte) ([]byte, int, int, error) {
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || (format != "png" && format != "jpeg" && format != "webp") {
		return nil, 0, 0, errImageFormat
	}
	if cfg.Width < 1 || cfg.Height < 1 || cfg.Width > MaxImageSide || cfg.Height > MaxImageSide {
		return nil, cfg.Width, cfg.Height, fmt.Errorf("dimensi %dx%d", cfg.Width, cfg.Height)
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, 0, 0, errImageFormat
	}
	var buf bytes.Buffer
	if err := (&png.Encoder{CompressionLevel: png.BestCompression}).Encode(&buf, img); err != nil {
		return nil, 0, 0, err
	}
	return buf.Bytes(), cfg.Width, cfg.Height, nil
}

type imageDTO struct {
	ID        uuid.UUID `json:"id"`
	FileName  string    `json:"fileName"`
	Width     int32     `json:"width"`
	Height    int32     `json:"height"`
	SizeBytes int32     `json:"sizeBytes"`
	Token     string    `json:"token"`
	CreatedAt time.Time `json:"createdAt"`
}

func toImageDTO(i sqlc.ExamImage) imageDTO {
	return imageDTO{ID: i.ID, FileName: i.FileName, Width: i.Width, Height: i.Height, SizeBytes: i.SizeBytes, Token: "[gambar:" + i.ID.String() + "]", CreatedAt: i.CreatedAt}
}

func safeImageName(n string) string {
	n = filepath.Base(strings.ReplaceAll(n, "\\", "/"))
	n = strings.Map(func(r rune) rune {
		if r < 32 || strings.ContainsRune(`<>:"/\|?*`, r) {
			return '_'
		}
		return r
	}, n)
	if n == "" || n == "." {
		n = "gambar"
	}
	if len(n) > 150 {
		n = n[len(n)-150:]
	}
	return n
}

// POST /exam-banks/:id/images (multipart: file): gambar soal baru (exams.manage).
func (h *Handler) UploadImage(c *gin.Context) {
	b, ok := h.bank(c)
	if !ok {
		return
	}
	p := auth.Current(c)
	tooLarge := &platform.APIError{Status: http.StatusRequestEntityTooLarge, Code: "payload_too_large", Message: fmt.Sprintf("Ukuran gambar maksimal %d MB.", MaxImageBytes>>20)}
	fh, err := c.FormFile("file")
	if err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			platform.Fail(c, tooLarge)
			return
		}
		platform.Fail(c, platform.ErrValidation(map[string]string{"file": "Pilih berkas gambar."}))
		return
	}
	if fh.Size <= 0 || fh.Size > MaxImageBytes {
		platform.Fail(c, tooLarge)
		return
	}
	f, err := fh.Open()
	if err != nil {
		platform.Fail(c, err)
		return
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, MaxImageBytes+1))
	if err != nil || len(data) > MaxImageBytes {
		platform.Fail(c, tooLarge)
		return
	}
	out, w, hgt, err := reencodePNG(data)
	if errors.Is(err, errImageFormat) {
		platform.Fail(c, platform.ErrValidation(map[string]string{"file": "Gunakan gambar PNG, JPEG, atau WebP yang valid."}))
		return
	}
	if err != nil {
		platform.Fail(c, platform.ErrValidation(map[string]string{"file": fmt.Sprintf("Sisi gambar maksimal %d piksel.", MaxImageSide)}))
		return
	}
	rnd := make([]byte, 16)
	_, _ = rand.Read(rnd)
	key := filepath.ToSlash(filepath.Join(examImagesDir, hex.EncodeToString(rnd)+".png"))
	path := filepath.Join(h.ObjectDir, key)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		platform.Fail(c, err)
		return
	}
	if err := os.WriteFile(path, out, 0o600); err != nil {
		platform.Fail(c, err)
		return
	}
	sum := sha256.Sum256(out)
	ctx := c.Request.Context()
	img, err := h.Q.InsertExamImage(ctx, sqlc.InsertExamImageParams{OrgID: h.OrgID, BankID: b.ID, FileName: safeImageName(fh.Filename), Width: int32(w), Height: int32(hgt),
		SizeBytes: int32(len(out)), Sha256: sum[:], ObjectKey: key, CreatedBy: &p.UserID})
	if err == nil {
		err = platform.WriteAudit(ctx, h.Q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "exam.image_upload",
			TargetType: "exam_image", TargetID: img.ID.String(), RequestID: platform.RequestID(c), Detail: map[string]any{"bank_id": b.ID, "size": len(out), "width": w, "height": hgt}})
	}
	if err != nil {
		_ = os.Remove(path)
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, toImageDTO(img))
}

// GET /exam-banks/:id/images (exams.manage)
func (h *Handler) ListImages(c *gin.Context) {
	b, ok := h.bank(c)
	if !ok {
		return
	}
	rows, err := h.Q.ListBankImages(c.Request.Context(), b.ID)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	out := []imageDTO{}
	for _, r := range rows {
		out = append(out, toImageDTO(r))
	}
	c.JSON(http.StatusOK, gin.H{"items": out})
}

func (h *Handler) serveImage(c *gin.Context, img sqlc.ExamImage) {
	data, err := os.ReadFile(filepath.Join(h.ObjectDir, filepath.FromSlash(img.ObjectKey)))
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.Header("Cache-Control", fmt.Sprintf("private, max-age=%d", imageCacheMaxAge))
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Content-Security-Policy", "default-src 'none'")
	c.Data(http.StatusOK, "image/png", data)
}

func (h *Handler) imageParam(c *gin.Context, name string) (sqlc.ExamImage, bool) {
	id, err := uuid.Parse(c.Param(name))
	if err != nil {
		platform.Fail(c, platform.ErrNotFound("Gambar tidak ditemukan."))
		return sqlc.ExamImage{}, false
	}
	img, err := h.Q.GetExamImage(c.Request.Context(), id)
	if platform.IsNoRows(err) || (err == nil && img.OrgID != h.OrgID) {
		platform.Fail(c, platform.ErrNotFound("Gambar tidak ditemukan."))
		return img, false
	}
	if err != nil {
		platform.Fail(c, err)
		return img, false
	}
	return img, true
}

// GET /exam-images/:id: pratinjau staf (exams.manage atau exams.grade).
func (h *Handler) StaffImage(c *gin.Context) {
	if p := auth.Current(c); !p.CanAny(auth.PermExamsManage) && !p.CanAny(auth.PermExamsGrade) {
		platform.Fail(c, platform.ErrForbidden())
		return
	}
	if img, ok := h.imageParam(c, "id"); ok {
		h.serveImage(c, img)
	}
}

// GET /exam-attempts/:id/images/:imageId: peserta pemilik percobaan, hanya gambar yang dirujuk butir percobaan itu.
// Selain itu 404, sehingga gambar soal lain tidak dapat ditebak dari ID.
func (h *Handler) AttemptImage(c *gin.Context) {
	a, ok := h.ownAttempt(c)
	if !ok {
		return
	}
	img, ok := h.imageParam(c, "imageId")
	if !ok {
		return
	}
	items, err := h.Q.ListAttemptItems(c.Request.Context(), a.ID)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	for _, it := range items {
		for _, ref := range imageRefs(it.Stem, string(it.Options)) {
			if ref == img.ID {
				h.serveImage(c, img)
				return
			}
		}
	}
	platform.Fail(c, platform.ErrNotFound("Gambar tidak ditemukan."))
}

// missingImages: rujukan gambar pada baris impor yang tidak ada di bank. Dipakai pratinjau, impor, dan versi soal baru.
func missingImages(ctx context.Context, q *sqlc.Queries, bankID uuid.UUID, rows []ImportRow) ([]ImportRow, error) {
	for i, r := range rows {
		refs := imageRefs(append([]string{r.Stem}, r.Options...)...)
		if len(refs) == 0 {
			continue
		}
		n, err := q.CountImagesInBank(ctx, sqlc.CountImagesInBankParams{BankID: bankID, Ids: refs})
		if err != nil {
			return rows, err
		}
		if int(n) != len(refs) {
			rows[i].Errors = append(rows[i].Errors, "Ada token [gambar:...] yang tidak menunjuk gambar di bank ini.")
		}
	}
	return rows, nil
}
