package recruitment

import (
	"net/http"
	"testing"
	"time"

	"ats/db/sqlc"
	"ats/internal/auth"
	"ats/internal/platform"

	"github.com/google/uuid"
)

func TestValidateDelegation(t *testing.T) {
	now := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	me, other := uuid.New(), uuid.New()
	ok := delegationReq{DelegateUserID: other, ScopeKind: "application", StartsAt: now, EndsAt: now.Add(72 * time.Hour), Reason: "Cuti tahunan"}
	if f := validateDelegation(ok, me, now); len(f) != 0 {
		t.Fatalf("delegasi sah ditolak: %v", f)
	}
	cases := []struct {
		name  string
		edit  func(r *delegationReq)
		field string
	}{
		{"penerima kosong", func(r *delegationReq) { r.DelegateUserID = uuid.Nil }, "delegateUserId"},
		{"ke diri sendiri", func(r *delegationReq) { r.DelegateUserID = me }, "delegateUserId"},
		{"lingkup tidak dikenal", func(r *delegationReq) { r.ScopeKind = "exam" }, "scopeKind"},
		{"alasan pendek", func(r *delegationReq) { r.Reason = " cuti " }, "reason"},
		{"mulai kosong", func(r *delegationReq) { r.StartsAt = time.Time{} }, "startsAt"},
		{"mulai di masa lalu", func(r *delegationReq) { r.StartsAt = now.Add(-2 * time.Hour) }, "startsAt"},
		{"berakhir sebelum mulai", func(r *delegationReq) { r.EndsAt = r.StartsAt }, "endsAt"},
		{"lebih dari 90 hari", func(r *delegationReq) { r.EndsAt = r.StartsAt.Add(91 * 24 * time.Hour) }, "endsAt"},
	}
	for _, c := range cases {
		r := ok
		c.edit(&r)
		if f := validateDelegation(r, me, now); f[c.field] == "" {
			t.Fatalf("%s: field %s harus ditolak, dapat %v", c.name, c.field, f)
		}
	}
	// Mundur sampai satu jam masih diterima (selisih jam formulir dan server).
	r := ok
	r.StartsAt = now.Add(-30 * time.Minute)
	if f := validateDelegation(r, me, now); len(f) != 0 {
		t.Fatalf("mulai 30 menit lalu harus diterima: %v", f)
	}
	// Tepat 90 hari diterima.
	r = ok
	r.EndsAt = r.StartsAt.Add(90 * 24 * time.Hour)
	if f := validateDelegation(r, me, now); len(f) != 0 {
		t.Fatalf("90 hari harus diterima: %v", f)
	}
}

func TestApprovalCapacitiesAndPick(t *testing.T) {
	unit, otherUnit, job := uuid.New(), uuid.New(), uuid.New()
	me, hm, hr := uuid.New(), uuid.New(), uuid.New()
	p := &auth.Principal{UserID: me, Name: "Saya", Grants: []auth.Grant{
		{Perm: auth.PermApprovalsDecide, Unit: &otherUnit, Role: "hiring_manager"}, // grant sendiri di unit lain
		{Perm: auth.PermApprovalsDecide, Job: &job, Role: "hiring_manager", OnBehalfOf: &hm, OnBehalfName: "HM"},
		{Perm: auth.PermApprovalsDecide, Unit: &unit, Role: "hr_admin", OnBehalfOf: &hr, OnBehalfName: "HR"},
	}}
	res := auth.Resource{Unit: unit, Job: &job}
	none := func(uuid.UUID) bool { return false }

	caps := approvalCapacities(p, auth.PermApprovalsDecide, res, []string{"hiring_manager"}, none)
	if len(caps) != 1 || caps[0].OnBehalfOf == nil || *caps[0].OnBehalfOf != hm {
		t.Fatalf("hanya delegasi HM yang perannya cocok: %+v", caps)
	}
	if c, err := pickCapacity(caps, nil); err != nil || *c.OnBehalfOf != hm {
		t.Fatalf("satu-satunya delegasi dipilih otomatis: %+v %v", c, err)
	}

	both := approvalCapacities(p, auth.PermApprovalsDecide, res, []string{"hiring_manager", "hr_admin"}, none)
	if len(both) != 2 {
		t.Fatalf("dua pemberi delegasi: %+v", both)
	}
	if _, err := pickCapacity(both, nil); apiStatus(err) != http.StatusUnprocessableEntity {
		t.Fatalf("dua delegasi tanpa pilihan harus 422: %v", err)
	}
	if c, err := pickCapacity(both, &hr); err != nil || *c.OnBehalfOf != hr {
		t.Fatalf("pilihan eksplisit: %+v %v", c, err)
	}
	stranger := uuid.New()
	if _, err := pickCapacity(both, &stranger); apiStatus(err) != http.StatusForbidden {
		t.Fatalf("atas nama orang tanpa delegasi harus 403: %v", err)
	}

	// Orang yang dikecualikan (mis. pemohon PTK atau yang sudah memutus) tidak boleh diwakili.
	ex := approvalCapacities(p, auth.PermApprovalsDecide, res, []string{"hiring_manager", "hr_admin"}, func(u uuid.UUID) bool { return u == hm })
	if len(ex) != 1 || *ex[0].OnBehalfOf != hr {
		t.Fatalf("HM dikecualikan: %+v", ex)
	}

	// Grant sendiri yang cocok selalu menjadi pilihan bawaan.
	p.Grants = append(p.Grants, auth.Grant{Perm: auth.PermApprovalsDecide, Unit: &unit, Role: "hiring_manager"})
	own := approvalCapacities(p, auth.PermApprovalsDecide, res, []string{"hiring_manager"}, none)
	if c, err := pickCapacity(own, nil); err != nil || c.OnBehalfOf != nil || c.Name != "Saya" {
		t.Fatalf("diri sendiri harus menjadi bawaan: %+v %v", c, err)
	}

	// PTK: tanpa syarat peran.
	if caps := approvalCapacities(p, auth.PermRequisitionsApprove, auth.Resource{Unit: unit}, nil, none); len(caps) != 0 {
		t.Fatalf("tanpa grant PTK tidak ada kapasitas: %+v", caps)
	}
	if _, err := pickCapacity(nil, nil); apiStatus(err) != http.StatusForbidden {
		t.Fatalf("tanpa kapasitas harus 403: %v", err)
	}
}

func TestDelegationStatus(t *testing.T) {
	now := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	row := func(start, end time.Duration, revoked bool) sqlc.ListDelegationsRow {
		r := sqlc.ListDelegationsRow{StartsAt: now.Add(start), EndsAt: now.Add(end), DbNow: now}
		if revoked {
			r.RevokedAt = &now
		}
		return r
	}
	cases := map[string]sqlc.ListDelegationsRow{
		"scheduled": row(time.Hour, 2*time.Hour, false),
		"active":    row(0, time.Hour, false),
		"expired":   row(-2*time.Hour, 0, false),
		"revoked":   row(-time.Hour, time.Hour, true),
	}
	for want, r := range cases {
		if got := delegationStatus(r); got != want {
			t.Fatalf("status %s, dapat %s", want, got)
		}
	}
}

func apiStatus(err error) int {
	if e, ok := err.(*platform.APIError); ok {
		return e.Status
	}
	return 0
}
