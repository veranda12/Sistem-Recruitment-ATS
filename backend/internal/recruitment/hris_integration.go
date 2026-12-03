package recruitment

// Pekerjaan 2-7: API tarik untuk HRIS (BRD 7.7 "REST API terdokumentasi"). HRIS mengambil item batch yang sudah
// disetujui lalu melaporkan hasil per referensi. Autentikasi token Bearer milik klien integrasi (bukan sesi staf);
// token hanya disimpan hash SHA-256-nya dan ditampilkan sekali saat dibuat (izin credentials.manage).

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"strings"

	"ats/db/sqlc"
	"ats/internal/auth"
	"ats/internal/platform"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const (
	integrationClientKey = "integration_client"
	integrationTokenPfx  = "atsh_"
)

func errIntegrationAuth() *platform.APIError {
	return &platform.APIError{Status: http.StatusUnauthorized, Code: "integration_unauthorized", Message: "Token integrasi tidak valid atau sudah dicabut."}
}

func hashIntegrationToken(token string) []byte {
	s := sha256.Sum256([]byte(token))
	return s[:]
}

// newIntegrationToken: atsh_ + 32 byte acak (base64url). hint = 4 karakter terakhir untuk mengenali token di daftar.
func newIntegrationToken() (token, hint string, err error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", "", err
	}
	s := base64.RawURLEncoding.EncodeToString(b)
	return integrationTokenPfx + s, s[len(s)-4:], nil
}

// IntegrationAuth memvalidasi header Authorization: Bearer <token> terhadap klien integrasi aktif.
func (h *Handler) IntegrationAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		raw, ok := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
		raw = strings.TrimSpace(raw)
		if !ok || !strings.HasPrefix(raw, integrationTokenPfx) || len(raw) > 100 {
			c.Header("WWW-Authenticate", "Bearer")
			platform.Fail(c, errIntegrationAuth())
			return
		}
		ctx := c.Request.Context()
		cl, err := h.Q.IntegrationClientByHash(ctx, hashIntegrationToken(raw))
		if platform.IsNoRows(err) || (err == nil && cl.OrgID != h.OrgID) {
			c.Header("WWW-Authenticate", "Bearer")
			platform.Fail(c, errIntegrationAuth())
			return
		}
		if err != nil {
			platform.Fail(c, err)
			return
		}
		if err := h.Q.TouchIntegrationClient(ctx, cl.ID); err != nil {
			platform.Fail(c, err)
			return
		}
		c.Set(integrationClientKey, cl)
		c.Next()
	}
}

// IntegrationClientKey untuk limiter per klien (dipakai setelah IntegrationAuth).
func IntegrationClientKey(c *gin.Context) string {
	if v, ok := c.Get(integrationClientKey); ok {
		return v.(sqlc.IntegrationClient).ID.String()
	}
	return c.ClientIP()
}

func currentClient(c *gin.Context) sqlc.IntegrationClient {
	v, _ := c.Get(integrationClientKey)
	return v.(sqlc.IntegrationClient)
}

// GET /integrations/hris/items: item antre dari batch yang sudah disetujui (maks 500), kolom sesuai mapping batch.
func (h *Handler) PullHRISItems(c *gin.Context) {
	cl := currentClient(c)
	ctx := c.Request.Context()
	rows, err := h.Q.ListPullableHRISItems(ctx, h.OrgID)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	type item struct {
		Ref         uuid.UUID         `json:"ref"`
		BatchNumber string            `json:"batchNumber"`
		Record      map[string]string `json:"record"`
	}
	out := make([]item, 0, len(rows))
	for _, r := range rows {
		cols, err := batchMapping(sqlc.HrisBatch{Mapping: r.Mapping})
		if err != nil {
			platform.Fail(c, err)
			return
		}
		vals, _, err := h.hrisValues(ctx, h.Q, r.ApplicationID, r.ID.String(), r.BatchNumber)
		if err != nil {
			platform.Fail(c, err)
			return
		}
		out = append(out, item{Ref: r.ID, BatchNumber: r.BatchNumber, Record: hrisRecord(cols, vals)})
	}
	if err := platform.WriteAudit(ctx, h.Q, platform.AuditEntry{OrgID: h.OrgID, ActorKind: "system", Action: "hris.pull",
		TargetType: "integration_client", TargetID: cl.ID.String(), RequestID: platform.RequestID(c),
		Detail: map[string]any{"integrationClient": cl.ID.String(), "items": len(out)}}); err != nil {
		platform.Fail(c, err)
		return
	}
	c.Header("Cache-Control", "private, no-store")
	c.JSON(http.StatusOK, gin.H{"items": out})
}

// POST /integrations/hris/items/:ref/result: hasil migrasi satu referensi. Idempoten: hasil yang sama = unchanged.
func (h *Handler) PushHRISResult(c *gin.Context) {
	cl := currentClient(c)
	var req hrisResultReq
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	req.Ref = c.Param("ref")
	if f := normalizeHRISResult(&req); len(f) > 0 {
		platform.Fail(c, platform.ErrValidation(f))
		return
	}
	id, err := uuid.Parse(req.Ref)
	if err != nil {
		platform.Fail(c, platform.ErrNotFound("Referensi migrasi tidak ditemukan."))
		return
	}
	ctx := c.Request.Context()
	var out sqlc.HrisItem
	var outcome string
	err = platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		it, err := q.LockHRISItem(ctx, id)
		if platform.IsNoRows(err) || (err == nil && it.OrgID != h.OrgID) {
			return platform.ErrNotFound("Referensi migrasi tidak ditemukan.")
		}
		if err != nil {
			return err
		}
		b, err := q.LockHRISBatch(ctx, it.BatchID)
		if err != nil {
			return err
		}
		out, outcome, err = h.applyHRISResult(ctx, q, it, b, req, hrisActor{Client: &cl.ID, Source: "api", RequestID: platform.RequestID(c)})
		return err
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ref": out.ID, "status": out.Status, "employeeId": out.EmployeeID, "outcome": outcome})
}

// ---- Pengelolaan klien integrasi (credentials.manage)

// GET /hris/clients
func (h *Handler) ListIntegrationClients(c *gin.Context) {
	if _, ok := h.requireAnyPerm(c, auth.PermCredentialsManage); !ok {
		return
	}
	rows, err := h.Q.ListIntegrationClients(c.Request.Context(), h.OrgID)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": rows})
}

// POST /hris/clients: token ditampilkan sekali di respons ini; setelahnya hanya hint 4 karakter.
func (h *Handler) CreateIntegrationClient(c *gin.Context) {
	p, ok := h.requireAnyPerm(c, auth.PermCredentialsManage)
	if !ok {
		return
	}
	var req struct {
		Name string `json:"name"`
	}
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if n := runeLen(req.Name); n < 3 || n > 100 {
		platform.Fail(c, platform.ErrValidation(map[string]string{"name": "Nama klien 3 sampai 100 karakter."}))
		return
	}
	token, hint, err := newIntegrationToken()
	if err != nil {
		platform.Fail(c, err)
		return
	}
	ctx := c.Request.Context()
	var out sqlc.IntegrationClient
	err = platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		var err error
		out, err = q.InsertIntegrationClient(ctx, sqlc.InsertIntegrationClientParams{OrgID: h.OrgID, Name: req.Name, TokenHash: hashIntegrationToken(token),
			TokenHint: hint, CreatedBy: p.UserID})
		if err != nil {
			return err
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "integration.client_create",
			TargetType: "integration_client", TargetID: out.ID.String(), RequestID: platform.RequestID(c), Detail: map[string]any{"name": out.Name}})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.Header("Cache-Control", "private, no-store")
	c.JSON(http.StatusCreated, gin.H{"id": out.ID, "name": out.Name, "tokenHint": out.TokenHint, "token": token})
}

// POST /hris/clients/:id/revoke: berlaku seketika (token dicek ke database setiap request).
func (h *Handler) RevokeIntegrationClient(c *gin.Context) {
	p, ok := h.requireAnyPerm(c, auth.PermCredentialsManage)
	if !ok {
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		platform.Fail(c, platform.ErrNotFound("Klien integrasi tidak ditemukan."))
		return
	}
	ctx := c.Request.Context()
	err = platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		out, err := q.RevokeIntegrationClient(ctx, sqlc.RevokeIntegrationClientParams{ID: id, OrgID: h.OrgID, RevokedBy: &p.UserID})
		if platform.IsNoRows(err) {
			return platform.ErrNotFound("Klien integrasi tidak ditemukan atau sudah dicabut.")
		}
		if err != nil {
			return err
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "integration.client_revoke",
			TargetType: "integration_client", TargetID: out.ID.String(), RequestID: platform.RequestID(c), Detail: map[string]any{"name": out.Name}})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
