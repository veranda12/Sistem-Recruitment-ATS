// Package app adalah composition root: merangkai modul menjadi router HTTP. Tidak berisi aturan bisnis.
package app

import (
	"context"
	"net/http"
	"time"

	"ats/db/sqlc"
	"ats/internal/auth"
	"ats/internal/cvparse"
	"ats/internal/cvreview"
	"ats/internal/documents"
	"ats/internal/exam"
	"ats/internal/identity"
	"ats/internal/notify"
	"ats/internal/platform"
	"ats/internal/privacy"
	"ats/internal/recruitment"
	"ats/internal/reporting"
	"ats/internal/settings"
	"ats/internal/workflow"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Deps struct {
	Cfg     platform.Config
	Pool    *pgxpool.Pool
	OrgID   uuid.UUID
	Limiter *platform.Limiter
	CVQueue *cvreview.Enqueuer // sinyal Asynq; nil/kosong = dispatcher worker CV mengambil dari PostgreSQL
}

// ResolveOrg memuat organisasi instalasi (satu org per instalasi).
func ResolveOrg(ctx context.Context, pool *pgxpool.Pool, slug string) (uuid.UUID, error) {
	o, err := sqlc.New(pool).GetOrganizationBySlug(ctx, slug)
	return o.ID, err
}

func NewRouter(d Deps) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	_ = r.SetTrustedProxies(d.Cfg.TrustedProxies)
	r.Use(platform.RequestIDMiddleware(), platform.RecoverMiddleware(), platform.MetricsMiddleware(), platform.AccessLog(), platform.SecurityHeaders(d.Cfg.IsProduction()))

	q := sqlc.New(d.Pool)
	sessions := auth.NewSessions(d.Pool, d.Cfg)
	keys := identity.Keys{EncKey: d.Cfg.NIKEncKey, EncVersion: d.Cfg.NIKEncKeyVer, IndexKey: d.Cfg.NIKIndexKey, IndexVersion: d.Cfg.NIKIndexKeyVer}
	authH := &auth.Handler{S: sessions, OrgID: d.OrgID}
	rec := &recruitment.Handler{Pool: d.Pool, Q: q, OrgID: d.OrgID, Keys: keys,
		Cache: recruitment.NewPublicCache(d.Cfg.RedisURL, d.Limiter.Global)}
	wf := &workflow.Handler{Pool: d.Pool, Q: q, OrgID: d.OrgID}
	inbox := &notify.InboxHandler{Q: q}
	priv := &privacy.Handler{Pool: d.Pool, Q: q, OrgID: d.OrgID, ObjectDir: d.Cfg.ObjectDir}
	prefs := &notify.PreferencesHandler{Pool: d.Pool, Q: q, OrgID: d.OrgID, WhatsAppEnabled: d.Cfg.WhatsAppMode != "off"}
	ex := &exam.Handler{Pool: d.Pool, Q: q, OrgID: d.OrgID, PinKey: d.Cfg.SessionKey, Limiter: d.Limiter, RateLimitScale: d.Cfg.RateLimitScale, ObjectDir: d.Cfg.ObjectDir,
		AIConfigured: d.Cfg.AIOllamaURL != "", AIModel: d.Cfg.AIOllamaModel}
	docs := &documents.Handler{Pool: d.Pool, Q: q, OrgID: d.OrgID, ObjectDir: d.Cfg.ObjectDir, SigningKey: d.Cfg.SessionKey}
	rec.Docs = docs.ListForCandidate
	cv := &cvreview.Handler{Pool: d.Pool, Q: q, OrgID: d.OrgID, ObjectDir: d.Cfg.ObjectDir, Limits: cvparse.DefaultLimits(), Enq: d.CVQueue}
	adm := &settings.Handler{Pool: d.Pool, Q: q, OrgID: d.OrgID, InvalidatePublic: rec.Cache.Invalidate}
	rep := &reporting.Handler{Pool: d.Pool, Q: q, OrgID: d.OrgID, ObjectDir: d.Cfg.ObjectDir, SigningKey: d.Cfg.SessionKey,
		Limiter: d.Limiter, Strict: d.Cfg.StrictSensitiveLimits}

	health := func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) }
	ready := func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		deps := gin.H{"redis": d.Limiter.RedisStatus()}
		if err := d.Pool.Ping(ctx); err != nil {
			deps["database"] = "down"
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unavailable", "dependencies": deps})
			return
		}
		deps["database"] = "ok"
		status := "ok"
		if deps["redis"] == "degraded" {
			status = "degraded"
		}
		c.JSON(http.StatusOK, gin.H{"status": status, "dependencies": deps})
	}
	r.GET("/healthz", health)
	r.GET("/readyz", ready)

	ip := func(c *gin.Context) string { return c.ClientIP() }
	// Kunci per akun untuk aksi yang diajukan dari belakang NAT bersama (kantor, pabrik, lokasi ujian).
	account := func(c *gin.Context) string { return auth.Current(c).UserID.String() }
	scale := max(d.Cfg.RateLimitScale, 1)
	rl := func(name string, perMin int, key func(*gin.Context) string) gin.HandlerFunc {
		return d.Limiter.RateLimit(name, perMin*scale, time.Minute, key)
	}
	api := r.Group("/api/v1", platform.BodyLimitByRoute(1<<20, map[string]int64{"/api/v1/me/documents": documents.MaxBytes + 64<<10}), sessions.Load(), sessions.CSRF(),
		rl("api", 600, ip))
	interactive := platform.Deadline(10 * time.Second)
	critical := platform.Deadline(5 * time.Second)

	api.GET("/healthz", health)
	api.GET("/readyz", ready)
	api.GET("/org", interactive, rec.PublicOrg)
	api.GET("/jobs", interactive, rec.ListPublicJobs)
	api.GET("/jobs/:slug", interactive, rec.GetPublicJob)
	api.GET("/announcements", interactive, rec.ListPublicAnnouncements)
	api.GET("/tracks", interactive, adm.PublicTracks)

	a := api.Group("/auth", interactive)
	a.GET("/session", authH.Session)
	a.POST("/login", rl("login", 20, ip), authH.Login)
	a.POST("/logout", authH.Logout)
	a.POST("/register", rl("register", 10, ip), rec.Register)
	a.POST("/verify-email", rl("verify", 20, ip), authH.VerifyEmail)
	a.POST("/resend-verification", auth.RequireAuth(), rl("resend", 3, ip), authH.ResendVerification)
	a.POST("/forgot-password", rl("forgot", 5, ip), authH.ForgotPassword)
	a.POST("/reset-password", rl("reset", 10, ip), authH.ResetPassword)
	a.GET("/mfa", auth.RequireKind("staff"), authH.MFAStatus)
	a.POST("/mfa/setup", auth.RequireKind("staff"), authH.MFASetup)
	a.POST("/mfa/enable", auth.RequireKind("staff"), rl("mfa", 10, ip), authH.MFAEnable)

	me := api.Group("/me", auth.RequireKind("candidate"), interactive)
	me.GET("/profile", rec.GetProfile)
	me.PUT("/profile", rec.UpdateProfile)
	me.GET("/applications", rec.MyApplications)
	me.GET("/applications/:id/timeline", rec.MyApplicationTimeline)
	me.POST("/applications/:id/withdraw", rec.Withdraw)
	me.POST("/applications/:id/objections", rec.SubmitObjection)
	me.POST("/offers/:id/respond", critical, rec.RespondOffer)
	me.PUT("/applications/:id/onboarding", rec.SaveMyOnboarding)
	me.GET("/notifications", inbox.List)
	me.POST("/notifications/:id/read", inbox.MarkRead)
	me.GET("/notification-preferences", prefs.Get)
	me.PUT("/notification-preferences", prefs.Put)
	me.GET("/announcements", rec.MyAnnouncements)
	me.GET("/talent-pool", rec.GetTalentPool)
	me.PUT("/talent-pool", rec.PutTalentPool)
	me.GET("/privacy", priv.MyPrivacy)
	me.POST("/data-requests", rl("data_request", 10, account), priv.SubmitMyRequest)
	me.POST("/data-requests/:id/cancel", priv.CancelMyRequest)
	me.GET("/data-requests/:id/export", rl("data_export", 10, account), priv.MyExport)
	me.GET("/documents", docs.Mine)
	me.POST("/documents", d.Limiter.RateLimit("upload", 20*max(d.Cfg.RateLimitScale, 1), time.Minute, ip), docs.Upload)
	me.DELETE("/documents/:id", docs.Delete)
	me.POST("/documents/:id/parse", d.Limiter.RateLimit("cv_parse", 20*max(d.Cfg.RateLimitScale, 1), time.Minute, ip), cv.RequestParse)
	me.GET("/cv-parses", cv.MyRuns)
	me.GET("/cv-parses/:id", cv.GetRun)
	me.GET("/cv-parses/:id/pages/:n/image", cv.PageImage)
	me.PATCH("/cv-parses/:id/review", cv.Review)
	me.POST("/cv-parses/:id/apply", cv.Apply)
	me.DELETE("/cv-parses/:id", cv.Dismiss)
	api.POST("/documents/:id/link", auth.RequireAuth(), interactive, docs.Link)
	api.GET("/documents/download", auth.RequireAuth(), docs.Download)
	api.POST("/jobs/:slug/apply", auth.RequireKind("candidate"), critical, rec.Apply)

	// Ujian: start/save/submit diprioritaskan (deadline critical, batch dibatasi); heartbeat best-effort.
	cand := api.Group("", auth.RequireKind("candidate"))
	cand.GET("/me/exam-invitations", interactive, ex.MyInvitations)
	cand.POST("/exam-invitations/:id/start", critical, ex.Start)
	cand.GET("/exam-invitations/:id/card", interactive, ex.MyCard)
	cand.GET("/exam-attempts/:id", interactive, ex.Resume)
	cand.GET("/exam-attempts/:id/images/:imageId", interactive, ex.AttemptImage)
	cand.PUT("/exam-attempts/:id/answers", platform.BodyLimit(256<<10), critical, ex.Save)
	cand.POST("/exam-attempts/:id/submit", platform.BodyLimit(256<<10), critical, ex.Submit)
	cand.POST("/exam-attempts/:id/heartbeat", rl("heartbeat", 10, func(c *gin.Context) string { return c.Param("id") }), ex.Heartbeat)
	cand.POST("/exam-attempts/:id/activity", platform.BodyLimit(32<<10), rl("exam_activity", 20, func(c *gin.Context) string { return c.Param("id") }), ex.RecordActivity)

	staff := api.Group("", auth.RequireKind("staff"), sessions.RequireMFAEnrollment(), interactive)
	staff.GET("/staff/jobs", auth.RequireAnyPerm(auth.PermJobsRead), rec.ListStaffJobs)
	staff.GET("/cv-parses/:id", auth.RequireAnyPerm(auth.PermApplicationsRead), cv.StaffGetRun)
	staff.GET("/cv-parses/:id/pages/:n/image", auth.RequireAnyPerm(auth.PermApplicationsRead), cv.StaffPageImage)
	staff.POST("/admin/cv-parses/:id/replay", auth.RequireAnyPerm(auth.PermCVReplay), cv.Replay)
	staff.GET("/admin/cv-parses/stats", auth.RequireAnyPerm(auth.PermCVReplay), cv.Stats)
	staff.POST("/staff/jobs", auth.RequireAnyPerm(auth.PermJobsManage), rec.CreateJob)
	staff.POST("/staff/jobs/:id/publish", auth.RequireAnyPerm(auth.PermJobsPublish), rec.SetJobStatus("published"))
	staff.POST("/staff/jobs/:id/close", auth.RequireAnyPerm(auth.PermJobsPublish), rec.SetJobStatus("closed"))
	staff.PATCH("/staff/jobs/:id", auth.RequireAnyPerm(auth.PermJobsManage), rec.UpdateJobQuota)
	staff.PUT("/staff/jobs/:id/content", auth.RequireAnyPerm(auth.PermJobsManage), rec.UpdateJobContent)
	staff.GET("/staff/jobs/:id/content", auth.RequireAnyPerm(auth.PermJobsRead), rec.GetJobContent)
	staff.GET("/staff/announcements", auth.RequireAnyPerm(auth.PermAnnouncementsManage), rec.ListStaffAnnouncements)
	staff.POST("/staff/announcements", auth.RequireAnyPerm(auth.PermAnnouncementsManage), rec.CreateAnnouncement)
	staff.PUT("/staff/announcements/:id", auth.RequireAnyPerm(auth.PermAnnouncementsManage), rec.UpdateAnnouncement)
	staff.POST("/staff/announcements/:id/publish", auth.RequireAnyPerm(auth.PermAnnouncementsManage), rec.AnnouncementStatus("publish"))
	staff.POST("/staff/announcements/:id/withdraw", auth.RequireAnyPerm(auth.PermAnnouncementsManage), rec.AnnouncementStatus("withdraw"))
	staff.GET("/staff/talent-pool", auth.RequireAnyPerm(auth.PermTalentPoolUse), rec.SearchTalentPool)
	staff.POST("/staff/talent-pool/:userId/invitations", auth.RequireAnyPerm(auth.PermTalentPoolUse), rec.InviteFromTalentPool)
	staff.GET("/applications", auth.RequireAnyPerm(auth.PermApplicationsRead), rec.ListApplications)
	staff.GET("/applications/:id", auth.RequireAnyPerm(auth.PermApplicationsRead), rec.GetApplication)
	staff.POST("/applications/:id/transitions", auth.RequireAnyPerm(auth.PermApplicationsMove), rec.Transition)
	staff.POST("/applications/:id/approvals", auth.RequireAnyPerm(auth.PermApprovalsDecide), rec.Approve)
	staff.POST("/applications/:id/reveal-identity", auth.RequireAnyPerm(auth.PermIdentityReveal), rec.RevealIdentity)
	staff.GET("/applications/:id/nik-corrections", rec.ListNikCorrections)
	staff.POST("/applications/:id/nik-corrections", auth.RequireAnyPerm(auth.PermIdentityCorrect), rec.RequestNikCorrection)
	staff.GET("/candidates/:id/nik-corrections", rec.ListCandidateNikCorrections)
	staff.POST("/candidates/:id/nik-corrections", auth.RequireAnyPerm(auth.PermIdentityCorrect), rec.RequestCandidateNikCorrection)
	staff.POST("/nik-corrections/:id/approve", auth.RequireAnyPerm(auth.PermIdentityApprove), rec.ApproveNikCorrection)
	staff.POST("/nik-corrections/:id/reject", auth.RequireAnyPerm(auth.PermIdentityApprove), rec.RejectNikCorrection)
	staff.POST("/nik-corrections/:id/cancel", auth.RequireAnyPerm(auth.PermIdentityCorrect), rec.CancelNikCorrection)
	staff.POST("/applications/:id/interviews", auth.RequireAnyPerm(auth.PermApplicationsMove), rec.ScheduleInterview)
	staff.POST("/applications/:id/decision-notice", auth.RequireAnyPerm(auth.PermApplicationsMove), rec.DecisionNotice)
	staff.GET("/staff/jobs/:id/board", auth.RequireAnyPerm(auth.PermApplicationsRead), rec.JobBoard)
	staff.GET("/interviews", rec.InterviewCalendar)
	staff.POST("/applications/:id/shortlist", auth.RequireAnyPerm(auth.PermApplicationsMove), rec.Shortlist)
	staff.GET("/applications/:id/assignable-recruiters", auth.RequireAnyPerm(auth.PermApplicationsAssign), rec.AssignableRecruiters)
	staff.POST("/applications/:id/recruiter", auth.RequireAnyPerm(auth.PermApplicationsAssign), rec.AssignApplicationRecruiter)
	staff.POST("/interviews/:id/reschedule", auth.RequireAnyPerm(auth.PermApplicationsMove), rec.RescheduleInterview)
	staff.POST("/interviews/:id/cancel", auth.RequireAnyPerm(auth.PermApplicationsMove), rec.CancelInterview)
	staff.POST("/interviews/:id/evaluations", rec.Evaluate)
	staff.GET("/staff/interviews", rec.MyInterviews)
	staff.GET("/staff/interviewers", auth.RequireAnyPerm(auth.PermApplicationsMove), rec.Interviewers)
	staff.GET("/requisitions", rec.ListRequisitions)
	staff.POST("/requisitions", auth.RequireAnyPerm(auth.PermRequisitionsManage), rec.CreateRequisition)
	staff.GET("/requisitions/:id", rec.GetRequisition)
	staff.POST("/requisitions/:id/amendments", rec.CreateAmendment)
	staff.POST("/requisition-amendments/:id/approve", rec.AmendmentAction("approve"))
	staff.POST("/requisition-amendments/:id/reject", rec.AmendmentAction("reject"))
	staff.POST("/requisition-amendments/:id/cancel", rec.AmendmentAction("cancel"))
	staff.POST("/requisitions/:id/submit", rec.RequisitionAction("submit"))
	staff.POST("/requisitions/:id/cancel", rec.RequisitionAction("cancel"))
	staff.POST("/requisitions/:id/approve", rec.RequisitionAction("approve"))
	staff.POST("/requisitions/:id/reject", rec.RequisitionAction("reject"))
	// Pekerjaan 2-3: antrean persetujuan dan delegasi. Tanpa RequireAnyPerm karena penerima delegasi boleh tidak
	// memegang izin approval sendiri; handler menyaring per scope.
	staff.GET("/approvals/queue", rec.ApprovalQueue)
	staff.GET("/approvals/delegations", rec.ListDelegations)
	staff.POST("/approvals/delegations", rec.CreateDelegation)
	staff.POST("/approvals/delegations/:id/revoke", rec.RevokeDelegation)
	staff.GET("/approvals/delegate-candidates", rec.DelegateCandidates)
	// Pekerjaan 2-2: Need Review, no-show, data eks-karyawan, keberatan. Izin diperiksa di handler (per kategori/scope).
	staff.POST("/history-reviews/:id/decide", rec.DecideHistoryReview)
	staff.POST("/applications/:id/no-shows", auth.RequireAnyPerm(auth.PermApplicationsMove), rec.RecordNoShow)
	// Pekerjaan 2-5: MCU. Rincian hasil diaudit setiap dibaca; handler memeriksa scope lamaran (404) dan izin (403).
	staff.GET("/mcu/clinics", auth.RequireAnyPerm(auth.PermMcuManage), rec.ListMcuClinics)
	staff.POST("/mcu/clinics", auth.RequireAnyPerm(auth.PermMcuManage), rec.CreateMcuClinic)
	staff.PUT("/mcu/clinics/:id", auth.RequireAnyPerm(auth.PermMcuManage), rec.UpdateMcuClinic)
	staff.GET("/applications/:id/mcu", rec.ListMcu)
	staff.POST("/applications/:id/mcu", rec.CreateMcuReferral)
	staff.POST("/mcu/:id/result", rec.RecordMcuResult)
	staff.POST("/mcu/:id/cancel", rec.CancelMcuReferral)
	// Pekerjaan 2-6: template kontrak, offer, onboarding. Scope lamaran (404) dan izin (403) diperiksa di handler.
	staff.GET("/offer-templates", rec.ListContractTemplates)
	staff.PUT("/offer-templates/draft", auth.RequireAnyPerm(auth.PermOffersTemplates), rec.SaveContractDraft)
	staff.POST("/offer-templates/publish", auth.RequireAnyPerm(auth.PermOffersPublish), rec.PublishContractTemplate)
	staff.POST("/offer-templates/preview", rec.PreviewContractTemplate)
	staff.GET("/applications/:id/offers", rec.ListOffers)
	staff.POST("/applications/:id/offers", rec.CreateOffer)
	staff.POST("/offers/:id/decision", rec.DecideOffer)
	staff.POST("/offers/:id/withdraw", rec.WithdrawOffer)
	staff.POST("/offers/:id/signature", rec.SignOffer)
	staff.POST("/offers/:id/reveal", rec.RevealOfferDocuments)
	staff.GET("/applications/:id/onboarding", rec.GetOnboarding)
	staff.POST("/applications/:id/onboarding/reveal", rec.RevealOnboarding)
	staff.POST("/onboarding/tasks/:id", rec.SetOnboardingTask)
	staff.GET("/onboarding/task-templates", rec.ListTaskTemplates)
	staff.POST("/onboarding/task-templates", auth.RequireAnyPerm(auth.PermOffersTemplates), rec.CreateTaskTemplate)
	staff.PUT("/onboarding/task-templates/:id", auth.RequireAnyPerm(auth.PermOffersTemplates), rec.UpdateTaskTemplate)
	staff.GET("/history/former-employees", rec.ListFormerEmployees)
	staff.POST("/history/former-employees", rec.CreateFormerEmployee)
	staff.PUT("/history/former-employees/:id", rec.UpdateFormerEmployee)
	staff.POST("/history/former-employees/:id/archive", rec.ArchiveFormerEmployee)
	staff.POST("/history/former-employees/import", rec.ImportFormerEmployees)
	staff.GET("/objections", rec.ListObjections)
	staff.POST("/objections/:id/start", rec.StartObjection)
	staff.POST("/objections/:id/resolve", rec.ResolveObjection)
	// Migrasi HRIS (pekerjaan 2-7). Berkas CSV memuat data pribadi lengkap: limiter global + batas per pengguna.
	staffKey := func(c *gin.Context) string {
		if p := auth.Current(c); p != nil {
			return p.UserID.String()
		}
		return c.ClientIP()
	}
	staff.GET("/hris/ready", rec.ListHRISReady)
	staff.GET("/hris/batches", rec.ListHRISBatches)
	staff.POST("/hris/batches", rec.CreateHRISBatch)
	staff.GET("/hris/batches/:id", rec.GetHRISBatch)
	staff.POST("/hris/batches/:id/decision", rec.DecideHRISBatch)
	staff.GET("/hris/batches/:id/csv", d.Limiter.RequireGlobalLimiter(d.Cfg.StrictSensitiveLimits), rl("hris_csv", 30, staffKey), rec.DownloadHRISBatch)
	staff.POST("/hris/batches/:id/results/import", rec.ImportHRISResults)
	staff.POST("/hris/items/:id/result", rec.RecordHRISResult)
	staff.POST("/hris/items/:id/cancel", rec.CancelHRISItem)
	staff.GET("/hris/mapping", rec.GetHRISMapping)
	staff.PUT("/hris/mapping", rec.PutHRISMapping)
	staff.GET("/hris/clients", rec.ListIntegrationClients)
	staff.POST("/hris/clients", rec.CreateIntegrationClient)
	staff.POST("/hris/clients/:id/revoke", rec.RevokeIntegrationClient)
	// API tarik HRIS: token Bearer klien integrasi, tanpa sesi; limiter global + per klien.
	integ := api.Group("/integrations/hris", rec.IntegrationAuth(), d.Limiter.RequireGlobalLimiter(d.Cfg.StrictSensitiveLimits),
		rl("hris_api", 120, recruitment.IntegrationClientKey), interactive)
	integ.GET("/items", rec.PullHRISItems)
	integ.POST("/items/:ref/result", rec.PushHRISResult)
	// Webhook status penyedia email (2-10c): token atse_ terpisah dari HRIS, tanpa PII, limiter per klien.
	api.POST("/integrations/email-events", rec.EmailEventsAuth(), rl("email_events", 600, recruitment.IntegrationClientKey), interactive, rec.ReceiveEmailEvents)
	staff.GET("/applications/:id/deliveries", rec.ListApplicationDeliveries)
	staff.POST("/applications/:id/deliveries/:deliveryId/resend", auth.RequireAnyPerm(auth.PermDeliveriesResend), rec.ResendApplicationDelivery)

	staff.GET("/workflows", auth.RequireAnyPerm(auth.PermWorkflowsRead), wf.List)
	staff.GET("/workflows/:id", auth.RequireAnyPerm(auth.PermWorkflowsRead), wf.Get)
	staff.PUT("/workflows/:id/draft", auth.RequireAnyPerm(auth.PermWorkflowsManage), wf.SaveDraft)
	staff.POST("/workflows/:id/validate", auth.RequireAnyPerm(auth.PermWorkflowsRead), wf.ValidateDraft)
	staff.POST("/workflows/:id/simulate", auth.RequireAnyPerm(auth.PermWorkflowsRead), wf.SimulateDraft)
	staff.POST("/workflows/:id/publish", auth.RequireAnyPerm(auth.PermWorkflowsPublish), wf.PublishDraft)
	staff.GET("/workflows/:id/versions", auth.RequireAnyPerm(auth.PermWorkflowsRead), wf.Versions)
	staff.POST("/workflows/:id/rollback", auth.RequireAnyPerm(auth.PermWorkflowsPublish), wf.RollbackTo)
	staff.GET("/workflows/:id/migrations", auth.RequireAnyPerm(auth.PermWorkflowsRead), wf.MigrationOverview)
	staff.POST("/workflows/:id/migrations/preview", auth.RequireAnyPerm(auth.PermWorkflowsRead), wf.MigrationPreview)
	staff.POST("/workflows/:id/migrations", auth.RequireAnyPerm(auth.PermWorkflowsPublish), wf.MigrationRun)

	staff.GET("/exam-banks", auth.RequireAnyPerm(auth.PermExamsManage), ex.ListBanks)
	staff.POST("/exam-banks", auth.RequireAnyPerm(auth.PermExamsManage), ex.CreateBank)
	staff.GET("/exam-banks/:id/questions", auth.RequireAnyPerm(auth.PermExamsManage), ex.BankQuestions)
	staff.POST("/exam-banks/:id/import/preview", auth.RequireAnyPerm(auth.PermExamsManage), ex.ImportPreview)
	staff.POST("/exam-banks/:id/import", auth.RequireAnyPerm(auth.PermExamsManage), ex.Import)
	staff.POST("/exam-banks/:id/kraepelin", auth.RequireAnyPerm(auth.PermExamsManage), ex.CreateKraepelin)
	staff.POST("/questions/:id/versions", auth.RequireAnyPerm(auth.PermExamsManage), ex.NewQuestionVersion)
	staff.POST("/exam-packages/:key/versions", auth.RequireAnyPerm(auth.PermExamsManage), ex.PublishPackageVersion)
	staff.GET("/exam-schedules", auth.RequireAnyPerm(auth.PermExamsManage), ex.ListSchedules)
	staff.POST("/exam-schedules", auth.RequireAnyPerm(auth.PermExamsManage), ex.CreateSchedule)
	staff.POST("/exam-schedules/:id/invitations", ex.Invite)
	staff.GET("/exam-schedules/:id/monitor", auth.RequireAnyPerm(auth.PermExamsManage), ex.Monitor)
	staff.POST("/exam-schedules/:id/attendance", auth.RequireAnyPerm(auth.PermExamsProctor), ex.CheckIn)
	staff.POST("/exam-schedules/:id/pin", auth.RequireAnyPerm(auth.PermExamsProctor), ex.IssuePin)
	staff.POST("/exam-schedules/:id/pin/extend", auth.RequireAnyPerm(auth.PermExamsProctor), ex.ExtendPin)
	staff.POST("/exam-schedules/:id/release", auth.RequireAnyPerm(auth.PermResultsRelease), ex.Release)
	staff.GET("/exam-attempts/:id/review", auth.RequireAnyPerm(auth.PermExamsGrade), ex.Review)
	staff.GET("/exam-attempts/:id/activity", auth.RequireAnyPerm(auth.PermExamsManage), ex.AttemptActivity)
	staff.GET("/exam-attempts/:id/kraepelin", ex.KraepelinResult)
	staff.GET("/exam-attempts/:id/psikotes", ex.PsikotesResult)
	staff.POST("/exam-attempts/:id/interpretation", auth.RequireAnyPerm(auth.PermAIInterpretation), ex.RequestInterpretation)
	staff.GET("/exam-attempts/:id/interpretation", auth.RequireAnyPerm(auth.PermAIInterpretation), ex.ListInterpretations)
	staff.POST("/ai-interpretations/:id/review", auth.RequireAnyPerm(auth.PermAIInterpretation), ex.ReviewInterpretation)
	staff.POST("/exam-banks/:id/ketelitian", auth.RequireAnyPerm(auth.PermExamsManage), ex.CreateKetelitian)
	staff.POST("/exam-banks/:id/images", platform.BodyLimit(exam.MaxImageBytes+(64<<10)), auth.RequireAnyPerm(auth.PermExamsManage), ex.UploadImage)
	staff.GET("/exam-banks/:id/images", auth.RequireAnyPerm(auth.PermExamsManage), ex.ListImages)
	staff.GET("/exam-images/:id", ex.StaffImage)
	staff.GET("/batteries", auth.RequireAnyPerm(auth.PermExamsManage), ex.ListBatteries)
	staff.POST("/batteries/:key/versions", auth.RequireAnyPerm(auth.PermExamsManage), ex.PublishBatteryVersion)
	staff.GET("/batteries/:key/results", auth.RequireAnyPerm(auth.PermExamsManage), ex.BatteryResults)
	staff.POST("/exam-attempts/:id/review-score", ex.ReviewScore)
	staff.POST("/exam-attempts/:id/essay-grades", auth.RequireAnyPerm(auth.PermExamsGrade), ex.Grade)

	// Pelaporan: deadline lebih panjang (background-read).
	reports := api.Group("/reports", auth.RequireKind("staff"), sessions.RequireMFAEnrollment(), platform.Deadline(30*time.Second))
	reports.GET("/recruitment", auth.RequireAnyPerm(auth.PermReportsRead), rep.Recruitment)
	reports.GET("/mpp", auth.RequireAnyPerm(auth.PermReportsRead), rep.MPP)
	reports.GET("/tests", auth.RequireAnyPerm(auth.PermReportsRead), rep.Tests)
	reports.POST("/exports", rep.CreateExport)
	reports.GET("/exports", rep.MyExports)
	reports.POST("/exports/:id/link", rep.Link)
	reports.GET("/download", rep.Download)

	// Administrasi akses, audit, pengaturan.
	admin := api.Group("/admin", auth.RequireKind("staff"), sessions.RequireMFAEnrollment(), interactive)
	admin.GET("/users", auth.RequireAnyPerm(auth.PermUsersManage), adm.ListUsers)
	admin.POST("/users", auth.RequireAnyPerm(auth.PermUsersManage), adm.CreateUser)
	admin.POST("/users/:id/assignments", auth.RequireAnyPerm(auth.PermUsersManage), adm.Assign)
	admin.POST("/users/:id/status", auth.RequireAnyPerm(auth.PermUsersManage), adm.SetStatus)
	admin.POST("/users/:id/mfa-reset", auth.RequireAnyPerm(auth.PermUsersManage), authH.MFAReset)
	admin.POST("/assignments/:id/revoke", auth.RequireAnyPerm(auth.PermUsersManage), adm.Revoke)
	admin.GET("/roles", auth.RequireAnyPerm(auth.PermUsersManage), adm.ListRoles)
	admin.POST("/roles", auth.RequireAnyPerm(auth.PermRolesManage), adm.CreateRole)
	admin.PUT("/roles/:key", auth.RequireAnyPerm(auth.PermRolesManage), adm.UpdateRole)
	admin.POST("/roles/:key/archive", auth.RequireAnyPerm(auth.PermRolesManage), adm.ArchiveRole)
	admin.GET("/audit", auth.RequireAnyPerm(auth.PermAuditRead), adm.Audit)
	admin.GET("/settings", auth.RequireAnyPerm(auth.PermSettingsManage), adm.ListSettings)
	admin.PUT("/settings/:key", auth.RequireAnyPerm(auth.PermSettingsManage), adm.PutSetting)
	admin.GET("/settings/:key/history", auth.RequireAnyPerm(auth.PermSettingsManage), adm.SettingHistory)
	admin.GET("/organization", auth.RequireAnyPerm(auth.PermSettingsManage), adm.GetOrganization)
	admin.PUT("/organization", auth.RequireAnyPerm(auth.PermSettingsManage), adm.PutOrganization)
	admin.GET("/tracks", auth.RequireAnyPerm(auth.PermSettingsManage), adm.ListTracks)
	admin.POST("/tracks", auth.RequireAnyPerm(auth.PermSettingsManage), adm.CreateTrack)
	admin.PUT("/tracks/:code", auth.RequireAnyPerm(auth.PermSettingsManage), adm.UpdateTrack)
	admin.POST("/units/:id/active", auth.RequireAnyPerm(auth.PermSettingsManage), adm.SetMasterActive("unit"))
	admin.POST("/locations/:id/active", auth.RequireAnyPerm(auth.PermSettingsManage), adm.SetMasterActive("location"))
	admin.GET("/privacy/candidates", auth.RequireAnyPerm(auth.PermPrivacyManage), priv.Find)
	admin.GET("/privacy/candidates/:id/export", auth.RequireAnyPerm(auth.PermPrivacyManage), priv.Export)
	admin.POST("/privacy/candidates/:id/anonymize", auth.RequireAnyPerm(auth.PermPrivacyManage), priv.Anonymize)
	admin.POST("/privacy/candidates/:id/legal-hold", auth.RequireAnyPerm(auth.PermPrivacyManage), priv.LegalHold)
	admin.GET("/privacy/retention", auth.RequireAnyPerm(auth.PermPrivacyManage), priv.Retention)
	admin.GET("/privacy/candidates/:id", auth.RequireAnyPerm(auth.PermPrivacyManage), priv.CandidateDetail)
	admin.POST("/privacy/candidates/:id/requests", auth.RequireAnyPerm(auth.PermPrivacyManage), priv.RecordRequest)
	admin.POST("/privacy/candidates/:id/freeze", auth.RequireAnyPerm(auth.PermPrivacyManage), priv.Freeze)
	admin.GET("/privacy/requests", auth.RequireAnyPerm(auth.PermPrivacyManage), priv.ListRequests)
	admin.POST("/privacy/requests/:id/start", auth.RequireAnyPerm(auth.PermPrivacyManage), priv.StartRequest)
	admin.POST("/privacy/requests/:id/complete", auth.RequireAnyPerm(auth.PermPrivacyManage), priv.CompleteRequest)
	admin.POST("/privacy/requests/:id/reject", auth.RequireAnyPerm(auth.PermPrivacyManage), priv.RejectRequest)
	admin.GET("/message-templates", auth.RequireAnyPerm(auth.PermSettingsManage), adm.ListTemplates)
	admin.GET("/message-templates/:key/:channel/versions", auth.RequireAnyPerm(auth.PermSettingsManage), adm.TemplateVersions)
	admin.PUT("/message-templates/:key/:channel", auth.RequireAnyPerm(auth.PermSettingsManage), adm.SaveTemplate)
	admin.POST("/message-templates/:key/:channel/preview", auth.RequireAnyPerm(auth.PermSettingsManage), adm.PreviewTemplate)
	admin.GET("/deliveries", auth.RequireAnyPerm(auth.PermSettingsManage), adm.Deliveries)
	admin.GET("/deliveries/summary", auth.RequireAnyPerm(auth.PermSettingsManage), adm.DeliverySummary)
	admin.GET("/deliveries/:id/events", auth.RequireAnyPerm(auth.PermSettingsManage), adm.DeliveryEvents)
	admin.POST("/deliveries/:id/events", auth.RequireAnyPerm(auth.PermSettingsManage), adm.RecordDeliveryEvent)
	admin.POST("/deliveries/:id/resend", auth.RequireAnyPerm(auth.PermSettingsManage), adm.ResendDelivery)
	admin.GET("/email-event-clients", rec.ListEmailEventClients)
	admin.POST("/email-event-clients", rec.CreateEmailEventClient)
	admin.POST("/email-event-clients/:id/revoke", rec.RevokeIntegrationClient)
	admin.POST("/outbox/:id/replay", auth.RequireAnyPerm(auth.PermSettingsManage), adm.Replay)

	r.NoRoute(func(c *gin.Context) { platform.Fail(c, platform.ErrNotFound("Alamat tidak ditemukan.")) })
	return r
}
