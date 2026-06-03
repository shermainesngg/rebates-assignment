package rebate

import (
	"testing"
	"time"
)

func newTestService() *Service {
	staff := []Staff{
		{
			StaffPassID:  "STAFF_1",
			TeamName:     "BASS",
			RebateAmount: 850, // 8.50 in cents
			CreatedAt:    time.UnixMilli(0),
		},
	}
	return NewService(NewStore(staff))
}

// a fixed reference day so tests don't depend on the real clock.
var (
	day1     = time.Date(2026, 6, 1, 9, 0, 0, 0, time.UTC)
	day1Late = time.Date(2026, 6, 1, 23, 59, 0, 0, time.UTC)
	day2     = time.Date(2026, 6, 2, 0, 1, 0, 0, time.UTC)
)

func TestLookup(t *testing.T) {
	svc := newTestService()

	t.Run("found", func(t *testing.T) {
		st, ok := svc.Lookup("STAFF_1")
		if !ok {
			t.Fatal("expected to find STAFF_1")
		}
		if st.TeamName != "BASS" || st.RebateAmount != 850 {
			t.Errorf("unexpected record: %+v", st)
		}
	})

	t.Run("not found", func(t *testing.T) {
		if _, ok := svc.Lookup("NOPE"); ok {
			t.Error("expected NOPE to be missing")
		}
	})
}

func TestClaim_UnknownStaff(t *testing.T) {
	svc := newTestService()
	got := svc.Claim("NOPE", 500, day1)
	if got.Status != ClaimUnknownStaff {
		t.Errorf("got %v, want ClaimUnknownStaff", got.Status)
	}
}

func TestClaim_WithinRebate_Succeeds(t *testing.T) {
	svc := newTestService()
	got := svc.Claim("STAFF_1", 500, day1) // 5.00 <= 8.50
	if got.Status != ClaimSuccess {
		t.Errorf("got %v, want ClaimSuccess", got.Status)
	}
}

func TestClaim_AtExactRebate_Succeeds(t *testing.T) {
	svc := newTestService()
	got := svc.Claim("STAFF_1", 850, day1) // 8.50 == 8.50, boundary
	if got.Status != ClaimSuccess {
		t.Errorf("got %v, want ClaimSuccess (price equal to rebate)", got.Status)
	}
}

// a rejected over-rebate claim shouldn't use up the daily slot
func TestClaim_ExceedsRebate_RejectsAndRecordsNothing(t *testing.T) {
	svc := newTestService()

	over := svc.Claim("STAFF_1", 900, day1) // 9.00 > 8.50
	if over.Status != ClaimExceedsRebate {
		t.Fatalf("got %v, want ClaimExceedsRebate", over.Status)
	}

	// same day, cheaper drink should still go through
	retry := svc.Claim("STAFF_1", 700, day1)
	if retry.Status != ClaimSuccess {
		t.Errorf("retry got %v, want ClaimSuccess (rejected claim should not record)", retry.Status)
	}
}

func TestClaim_TwiceSameDay_SecondRejected(t *testing.T) {
	svc := newTestService()

	if got := svc.Claim("STAFF_1", 500, day1); got.Status != ClaimSuccess {
		t.Fatalf("first claim got %v, want ClaimSuccess", got.Status)
	}
	// Later the same calendar day.
	if got := svc.Claim("STAFF_1", 500, day1Late); got.Status != ClaimAlreadyClaimedToday {
		t.Errorf("second claim got %v, want ClaimAlreadyClaimedToday", got.Status)
	}
}

// The rebate resets each calendar day: a claim the next day is allowed again.
func TestClaim_NextDay_AllowedAgain(t *testing.T) {
	svc := newTestService()

	if got := svc.Claim("STAFF_1", 500, day1Late); got.Status != ClaimSuccess {
		t.Fatalf("day 1 claim got %v, want ClaimSuccess", got.Status)
	}
	if got := svc.Claim("STAFF_1", 500, day2); got.Status != ClaimSuccess {
		t.Errorf("day 2 claim got %v, want ClaimSuccess (rebate should reset daily)", got.Status)
	}
}

func TestMoneyString(t *testing.T) {
	cases := map[Money]string{
		850:  "8.50",
		1250: "12.50",
		800:  "8.00",
		5:    "0.05",
	}
	for m, want := range cases {
		if got := m.String(); got != want {
			t.Errorf("Money(%d).String() = %q, want %q", int64(m), got, want)
		}
	}
}
