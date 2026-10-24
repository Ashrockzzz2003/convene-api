package procurement

import (
	"fmt"
	"strings"

	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/procurement"
)

// SpendSnapshot is one procurement plus the latest non-cancelled bill heads.
type SpendSnapshot struct {
	Status            string
	AmountCents       *int64
	DispatchedCents   *int64
	ReceiptTotalCents int64
	BillHeadCount     int
}

// Classification is the money label, the bill label, and this spend's share of the pool.
type Classification struct {
	Settlement           string
	BillCoverage         string
	DispatchedCents      *int64
	PendingDispatchCents int64
	ReceiptTotalCents    int64
	PoolDispatchedCents  int64
	PoolPendingCents     int64
}

// EditDecision says whether an edit of an approved spend may keep its dispatch.
type EditDecision struct {
	FlagBelowFloor bool
	FloorCents     int64
	KeepApproved   bool
	// PersistFloor is set when a receipt-matched spend grows and the old amount
	// must be stored so that portion stays dispatched.
	PersistFloor bool
}

func Classify(s SpendSnapshot) Classification {
	out := Classification{
		Settlement:        models.SettlementNone,
		BillCoverage:      billCoverage(s),
		ReceiptTotalCents: s.ReceiptTotalCents,
	}
	if s.DispatchedCents != nil {
		stored := *s.DispatchedCents
		out.DispatchedCents = &stored
	}
	amount, ok := positiveAmount(s.AmountCents)
	if s.Status != models.StatusApproved || !ok {
		return out
	}

	receiptsMatch := s.ReceiptTotalCents == amount
	stored := int64(0)
	if s.DispatchedCents != nil && *s.DispatchedCents > 0 {
		stored = *s.DispatchedCents
	}

	switch {
	case receiptsMatch || stored >= amount:
		out.Settlement = models.SettlementDispatched
		out.PendingDispatchCents = 0
		out.PoolDispatchedCents = amount
		if stored > amount {
			out.PoolDispatchedCents = stored
		}
	case stored > 0:
		out.Settlement = models.SettlementPartiallyDispatched
		out.PendingDispatchCents = amount - stored
		out.PoolDispatchedCents = stored
		out.PoolPendingCents = amount - stored
	default:
		out.Settlement = models.SettlementPendingDispatch
		out.PendingDispatchCents = amount
		out.PoolPendingCents = amount
	}
	return out
}

func billCoverage(s SpendSnapshot) string {
	amount, ok := positiveAmount(s.AmountCents)
	if !ok || s.BillHeadCount == 0 {
		return models.BillCoverageNone
	}
	switch {
	case s.ReceiptTotalCents < amount:
		return models.BillCoveragePartial
	case s.ReceiptTotalCents == amount:
		return models.BillCoverageFull
	default:
		return models.BillCoverageOver
	}
}

// DispatchFloor is the paise that must remain covered by the spend amount.
// A stored dispatch wins. Otherwise a receipt total that equals the amount is the floor.
func DispatchFloor(s SpendSnapshot) int64 {
	if s.DispatchedCents != nil && *s.DispatchedCents > 0 {
		return *s.DispatchedCents
	}
	amount, ok := positiveAmount(s.AmountCents)
	if ok && s.ReceiptTotalCents == amount {
		return amount
	}
	return 0
}

// DecideEdit applies to a spend that is still APPROVED. Other statuses keep today's edit rules.
func DecideEdit(s SpendSnapshot, nextAmount *int64, amountInRequest bool) EditDecision {
	floor := DispatchFloor(s)
	decision := EditDecision{FloorCents: floor}
	if s.Status != models.StatusApproved || floor == 0 {
		return decision
	}

	next := s.AmountCents
	changed := false
	if amountInRequest {
		changed = !sameCents(s.AmountCents, nextAmount)
		next = nextAmount
	}
	if changed && !coversFloor(next, floor) {
		decision.FlagBelowFloor = true
		return decision
	}

	decision.KeepApproved = true
	stored := int64(0)
	if s.DispatchedCents != nil {
		stored = *s.DispatchedCents
	}
	if changed && stored == 0 && floor > 0 {
		decision.PersistFloor = true
	}
	return decision
}

// CommitExceedsIncome reports whether adding this paise to the pool passes registration income.
// A nil or zero spend does not commit.
func CommitExceedsIncome(thisPaise, pendingPaise, dispatchedPaise, incomeRupees int64) bool {
	if thisPaise <= 0 {
		return false
	}
	return thisPaise+pendingPaise+dispatchedPaise > incomeRupees*100
}

// CommitExceedsIncomeReplacing checks a new total for a spend already inside the pool.
func CommitExceedsIncomeReplacing(newPaise, previousPaise, pendingPaise, dispatchedPaise, incomeRupees int64) bool {
	if newPaise <= 0 {
		return false
	}
	others := pendingPaise + dispatchedPaise - previousPaise
	if others < 0 {
		others = 0
	}
	return newPaise+others > incomeRupees*100
}

func PoolRupees(rows []SpendSnapshot, incomeRupees int64) (pendingRupees, dispatchedRupees, availableRupees int64) {
	var pendingPaise, dispatchedPaise int64
	for _, row := range rows {
		class := Classify(row)
		pendingPaise += class.PoolPendingCents
		dispatchedPaise += class.PoolDispatchedCents
	}
	pendingRupees = pendingPaise / 100
	dispatchedRupees = dispatchedPaise / 100
	availableRupees = incomeRupees - dispatchedRupees
	return pendingRupees, dispatchedRupees, availableRupees
}

func formatRupees(cents int64) string {
	sign := ""
	if cents < 0 {
		sign = "-"
		cents = -cents
	}
	rupees := cents / 100
	paise := cents % 100
	if paise == 0 {
		return fmt.Sprintf("%s₹%d", sign, rupees)
	}
	return fmt.Sprintf("%s₹%d.%02d", sign, rupees, paise)
}

func actorPhrase(name, email string) string {
	name = strings.TrimSpace(name)
	email = strings.TrimSpace(email)
	switch {
	case name != "" && email != "":
		return name + " (" + email + ")"
	case name != "":
		return name
	case email != "":
		return email
	default:
		return "Unknown user"
	}
}

// DispatchApply is the result of adding a requested dispatch to the stored figure.
type DispatchApply struct {
	NewTotal  int64
	Remaining int64
	Already   bool
	Exceeds   bool
}

// ApplyDispatchAmount adds requested paise to the stored dispatch, capped by the spend.
func ApplyDispatchAmount(stored, spend, requested int64) DispatchApply {
	remaining := spend - stored
	if remaining < 0 {
		remaining = 0
	}
	if stored >= spend {
		return DispatchApply{Already: true}
	}
	if requested > remaining {
		return DispatchApply{Exceeds: true, Remaining: remaining}
	}
	return DispatchApply{NewTotal: stored + requested, Remaining: remaining}
}

// ClearApply is the result of subtracting a requested clear from the stored dispatch.
type ClearApply struct {
	NewTotal int64
	Nothing  bool
	Exceeds  bool
}

// ApplyClearAmount subtracts requested paise from the stored dispatch.
// A new total of zero means the stored dispatch is fully cleared.
func ApplyClearAmount(stored, requested int64) ClearApply {
	if stored <= 0 {
		return ClearApply{Nothing: true}
	}
	if requested > stored {
		return ClearApply{Exceeds: true}
	}
	return ClearApply{NewTotal: stored - requested}
}

func positiveAmount(amount *int64) (int64, bool) {
	if amount == nil || *amount <= 0 {
		return 0, false
	}
	return *amount, true
}

func sameCents(a, b *int64) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func coversFloor(amount *int64, floor int64) bool {
	if floor <= 0 {
		return true
	}
	if amount == nil {
		return false
	}
	return *amount >= floor
}
