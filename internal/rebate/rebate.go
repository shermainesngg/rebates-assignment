package rebate

import (
	"fmt"
	"time"
)

// Staff is one row from the mapping CSV.
type Staff struct {
	StaffPassID  string
	TeamName     string
	RebateAmount Money
	CreatedAt    time.Time
}

// Money is a currency amount in cents. Using an int avoids the rounding
// problems you get from holding money in a float.
type Money int64

func (m Money) String() string {
	return fmt.Sprintf("%d.%02d", m/100, m%100)
}

// Store holds the staff records (loaded from the CSV) plus the claim history
// we build up at runtime.
type Store struct {
	staff     map[string]Staff
	lastClaim map[string]time.Time // pass ID -> when they last claimed
}

func NewStore(records []Staff) *Store {
	staff := make(map[string]Staff, len(records))
	for _, r := range records {
		staff[r.StaffPassID] = r
	}
	return &Store{
		staff:     staff,
		lastClaim: make(map[string]time.Time),
	}
}

// Service is where the lookup and claim rules live.
type Service struct {
	store *Store
}

func NewService(s *Store) *Service {
	return &Service{store: s}
}

// Lookup returns the record for a pass ID. ok is false if there's no such pass.
func (s *Service) Lookup(passID string) (Staff, bool) {
	st, ok := s.store.staff[passID]
	return st, ok
}

type ClaimStatus int

const (
	ClaimSuccess ClaimStatus = iota
	ClaimUnknownStaff
	ClaimAlreadyClaimedToday
	ClaimExceedsRebate
)

type ClaimResult struct {
	Status ClaimStatus
	Staff  Staff
	Price  Money
}

// Claim runs the claim rules for passID at the given price. now is passed in
// rather than read from time.Now() so the once-per-day rule can be tested
// across day boundaries.
func (s *Service) Claim(passID string, price Money, now time.Time) ClaimResult {
	st, ok := s.store.staff[passID]
	if !ok {
		return ClaimResult{Status: ClaimUnknownStaff}
	}

	if last, claimed := s.store.lastClaim[passID]; claimed && sameDay(last, now) {
		return ClaimResult{Status: ClaimAlreadyClaimedToday, Staff: st, Price: price}
	}

	// The rebate caps a single claim. If the drink costs more we reject it and
	// don't record anything, so they can still claim something cheaper today.
	if price > st.RebateAmount {
		return ClaimResult{Status: ClaimExceedsRebate, Staff: st, Price: price}
	}

	s.store.lastClaim[passID] = now
	return ClaimResult{Status: ClaimSuccess, Staff: st, Price: price}
}

func sameDay(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}
