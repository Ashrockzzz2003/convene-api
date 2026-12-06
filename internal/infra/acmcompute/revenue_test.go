package acmcompute

import "testing"

func TestSummarizeRevenue(t *testing.T) {
	got := SummarizeRevenue([]revenueRow{
		{Purpose: "accommodation", TxnStatus: "succeeded", Currency: "INR", Payments: 7, Amount: 21075, GST: 0, AmountWithGST: 21075},
		{Purpose: "registration", TxnStatus: "failed", Currency: "INR", Payments: 7, Amount: 43000, GST: 7740, AmountWithGST: 50740},
		{Purpose: "registration", TxnStatus: "succeeded", Currency: "INR", Payments: 19, Amount: 125500, GST: 22590, AmountWithGST: 148090},
	}, []categoryRevenueRow{
		{Category: "Working Group", Payments: 7, Amount: 31500, GST: 5670, AmountWithGST: 37170},
	})
	if got.Currency != "INR" {
		t.Fatalf("currency %s", got.Currency)
	}
	if got.Earned.Payments != 26 || got.Earned.AmountWithGST != 169165 {
		t.Fatalf("earned %+v", got.Earned)
	}
	if got.Failed.Payments != 7 || got.Failed.AmountWithGST != 50740 {
		t.Fatalf("failed %+v", got.Failed)
	}
	if len(got.ByPurpose) != 2 || got.ByPurpose[0].Purpose != "accommodation" || got.ByPurpose[1].Purpose != "registration" {
		t.Fatalf("purpose %+v", got.ByPurpose)
	}
	if len(got.RegistrationByCategory) != 1 || got.RegistrationByCategory[0].Category != "Working Group" {
		t.Fatalf("category %+v", got.RegistrationByCategory)
	}
	if len(got.Receipts) != 0 {
		t.Fatalf("receipts %+v", got.Receipts)
	}
}

func TestMapReceipts(t *testing.T) {
	blank := "  "
	phone := " +91 999 "
	got := MapReceipts([]receiptRow{
		{
			Purpose: "accommodation", Category: "Working Group", Name: "Ada", Email: "ada@example.com",
			Phone: &blank, TxnID: "STAY-1", Amount: 3000, GST: 0, AmountWithGST: 3000,
		},
		{
			Purpose: "registration", Category: "Paper Authors – International", Name: "Grace", Email: "grace@example.com",
			Phone: &phone, TxnID: "REG-1", Amount: 17500, GST: 3150, AmountWithGST: 20650,
		},
	})
	if len(got) != 2 {
		t.Fatalf("len %d", len(got))
	}
	if got[0].Phone != nil {
		t.Fatalf("blank phone %+v", got[0].Phone)
	}
	if got[1].Phone == nil || *got[1].Phone != "+91 999" {
		t.Fatalf("phone %+v", got[1].Phone)
	}
	if got[1].Category != "Paper Authors – International" || got[1].TransactionID != "REG-1" {
		t.Fatalf("receipt %+v", got[1])
	}
}
