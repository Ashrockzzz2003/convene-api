package procurement

import (
	"testing"

	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/procurement"
)

func cents(n int64) *int64 { return &n }

func TestClassifyBillCoverageAndSettlement(t *testing.T) {
	approved := func(amount int64, dispatched *int64, receipt int64, heads int) SpendSnapshot {
		return SpendSnapshot{
			Status:            models.StatusApproved,
			AmountCents:       cents(amount),
			DispatchedCents:   dispatched,
			ReceiptTotalCents: receipt,
			BillHeadCount:     heads,
		}
	}

	cases := []struct {
		name       string
		in         SpendSnapshot
		settlement string
		coverage   string
		pending    int64
		dispatched int64
	}{
		{
			name:       "draft is outside the pool",
			in:         SpendSnapshot{Status: models.StatusDraft, AmountCents: cents(1000), BillHeadCount: 1, ReceiptTotalCents: 1000},
			settlement: models.SettlementNone,
			coverage:   models.BillCoverageFull,
		},
		{
			name:       "no bills",
			in:         approved(1250000, nil, 0, 0),
			settlement: models.SettlementPendingDispatch,
			coverage:   models.BillCoverageNone,
			pending:    1250000,
		},
		{
			name:       "short receipts",
			in:         approved(1250000, nil, 400000, 1),
			settlement: models.SettlementPendingDispatch,
			coverage:   models.BillCoveragePartial,
			pending:    1250000,
		},
		{
			name:       "empty bill amount is partial",
			in:         approved(1250000, nil, 0, 1),
			settlement: models.SettlementPendingDispatch,
			coverage:   models.BillCoveragePartial,
			pending:    1250000,
		},
		{
			name:       "surplus receipts stay pending dispatch",
			in:         approved(1250000, nil, 1300000, 2),
			settlement: models.SettlementPendingDispatch,
			coverage:   models.BillCoverageOver,
			pending:    1250000,
		},
		{
			name:       "exact receipts dispatch the spend",
			in:         approved(1250000, nil, 1250000, 1),
			settlement: models.SettlementDispatched,
			coverage:   models.BillCoverageFull,
			dispatched: 1250000,
		},
		{
			name:       "manual dispatch with partial bills",
			in:         approved(1250000, cents(1250000), 400000, 1),
			settlement: models.SettlementDispatched,
			coverage:   models.BillCoveragePartial,
			dispatched: 1250000,
		},
		{
			name:       "raised amount keeps the stored dispatch",
			in:         approved(1500000, cents(1250000), 0, 0),
			settlement: models.SettlementPartiallyDispatched,
			coverage:   models.BillCoverageNone,
			pending:    250000,
			dispatched: 1250000,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Classify(tc.in)
			if got.Settlement != tc.settlement || got.BillCoverage != tc.coverage {
				t.Fatalf("labels %s/%s, want %s/%s", got.Settlement, got.BillCoverage, tc.settlement, tc.coverage)
			}
			if got.PoolPendingCents != tc.pending || got.PoolDispatchedCents != tc.dispatched {
				t.Fatalf("pool pending %d dispatched %d, want %d %d", got.PoolPendingCents, got.PoolDispatchedCents, tc.pending, tc.dispatched)
			}
		})
	}
}

func TestUndispatchAndMismatch(t *testing.T) {
	short := Classify(SpendSnapshot{
		Status:            models.StatusApproved,
		AmountCents:       cents(1000),
		ReceiptTotalCents: 400,
		BillHeadCount:     1,
	})
	if short.Settlement != models.SettlementPendingDispatch || short.BillCoverage != models.BillCoveragePartial {
		t.Fatalf("short undispatch: %+v", short)
	}

	mismatched := Classify(SpendSnapshot{
		Status:            models.StatusApproved,
		AmountCents:       cents(1000),
		ReceiptTotalCents: 700,
		BillHeadCount:     1,
	})
	if mismatched.Settlement != models.SettlementPendingDispatch {
		t.Fatalf("mismatch returned %s", mismatched.Settlement)
	}
}

func TestCommitCap(t *testing.T) {
	income := int64(100) // ₹100 = 10000 paise
	if CommitExceedsIncome(0, 0, 0, income) {
		t.Fatal("zero amount must not commit")
	}
	if CommitExceedsIncome(10000, 0, 0, income) {
		t.Fatal("exact income must fit")
	}
	if !CommitExceedsIncome(10001, 0, 0, income) {
		t.Fatal("one extra paise must block")
	}
	if !CommitExceedsIncome(5000, 3000, 3000, income) {
		t.Fatal("pending plus dispatched plus this must block")
	}
	if CommitExceedsIncomeReplacing(12000, 10000, 0, 10000, 200) {
		t.Fatal("raising within income must fit when the old total is replaced")
	}
	if !CommitExceedsIncomeReplacing(15000, 10000, 0, 10000, income) {
		t.Fatal("raising past income must block")
	}
}

func TestPoolRupeesFloor(t *testing.T) {
	pending, dispatched, available := PoolRupees([]SpendSnapshot{
		{
			Status:          models.StatusApproved,
			AmountCents:     cents(150),
			DispatchedCents: cents(100),
		},
		{
			Status:      models.StatusApproved,
			AmountCents: cents(50),
		},
	}, 10)
	if pending != 1 || dispatched != 1 || available != 9 {
		t.Fatalf("rupees pending %d dispatched %d available %d", pending, dispatched, available)
	}
}

func TestDecideEdit(t *testing.T) {
	stored := SpendSnapshot{
		Status:          models.StatusApproved,
		AmountCents:     cents(1250000),
		DispatchedCents: cents(1250000),
	}
	raised := DecideEdit(stored, cents(1500000), true)
	if !raised.KeepApproved || raised.FlagBelowFloor || raised.PersistFloor {
		t.Fatalf("raise: %+v", raised)
	}

	below := DecideEdit(stored, cents(800000), true)
	if !below.FlagBelowFloor || below.KeepApproved {
		t.Fatalf("below floor: %+v", below)
	}
	if !DecideEdit(stored, nil, true).FlagBelowFloor {
		t.Fatal("clearing the amount must flag")
	}

	titleOnly := DecideEdit(stored, nil, false)
	if !titleOnly.KeepApproved || titleOnly.FlagBelowFloor {
		t.Fatalf("title only: %+v", titleOnly)
	}

	matched := SpendSnapshot{
		Status:            models.StatusApproved,
		AmountCents:       cents(1250000),
		ReceiptTotalCents: 1250000,
		BillHeadCount:     1,
	}
	grown := DecideEdit(matched, cents(1500000), true)
	if !grown.KeepApproved || !grown.PersistFloor || grown.FloorCents != 1250000 {
		t.Fatalf("receipt match grow: %+v", grown)
	}
	if !DecideEdit(matched, cents(1200000), true).FlagBelowFloor {
		t.Fatal("shrinking a receipt-matched spend must flag")
	}

	pending := SpendSnapshot{Status: models.StatusApproved, AmountCents: cents(1250000)}
	if DecideEdit(pending, cents(1500000), true).KeepApproved {
		t.Fatal("pending dispatch edit must return to draft")
	}
}

func TestApplyDispatchAmount(t *testing.T) {
	full := ApplyDispatchAmount(0, 1250000, 1250000)
	if full.NewTotal != 1250000 || full.Already || full.Exceeds {
		t.Fatalf("full: %+v", full)
	}
	part := ApplyDispatchAmount(0, 1250000, 500000)
	if part.NewTotal != 500000 || part.Remaining != 1250000 {
		t.Fatalf("part: %+v", part)
	}
	more := ApplyDispatchAmount(500000, 1250000, 250000)
	if more.NewTotal != 750000 {
		t.Fatalf("second slice: %+v", more)
	}
	over := ApplyDispatchAmount(500000, 1250000, 800000)
	if !over.Exceeds || over.Remaining != 750000 {
		t.Fatalf("over: %+v", over)
	}
	done := ApplyDispatchAmount(1250000, 1250000, 1)
	if !done.Already {
		t.Fatalf("done: %+v", done)
	}
}

func TestApplyClearAmount(t *testing.T) {
	part := ApplyClearAmount(800000, 300000)
	if part.NewTotal != 500000 || part.Nothing || part.Exceeds {
		t.Fatalf("part: %+v", part)
	}
	all := ApplyClearAmount(500000, 500000)
	if all.NewTotal != 0 || all.Exceeds {
		t.Fatalf("all: %+v", all)
	}
	over := ApplyClearAmount(500000, 500001)
	if !over.Exceeds {
		t.Fatalf("over: %+v", over)
	}
	none := ApplyClearAmount(0, 1)
	if !none.Nothing {
		t.Fatalf("none: %+v", none)
	}
}

func TestActorSentence(t *testing.T) {
	who := actorPhrase("Priya Sharma", "priya@example.com")
	if who != "Priya Sharma (priya@example.com)" {
		t.Fatalf("actor %q", who)
	}
	if formatRupees(1250000) != "₹12500" {
		t.Fatalf("rupees %s", formatRupees(1250000))
	}
	if formatRupees(1250050) != "₹12500.50" {
		t.Fatalf("paise %s", formatRupees(1250050))
	}
}
