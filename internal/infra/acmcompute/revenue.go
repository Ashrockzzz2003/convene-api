package acmcompute

import "time"

type revenueRow struct {
	Purpose       string `db:"purpose"`
	TxnStatus     string `db:"txn_status"`
	Currency      string `db:"currency"`
	Payments      int64  `db:"payments"`
	Amount        int64  `db:"amount"`
	GST           int64  `db:"gst"`
	AmountWithGST int64  `db:"amount_with_gst"`
}

type categoryRevenueRow struct {
	Category      string `db:"category"`
	Payments      int64  `db:"payments"`
	Amount        int64  `db:"amount"`
	GST           int64  `db:"gst"`
	AmountWithGST int64  `db:"amount_with_gst"`
}

// Money is integer minor-or-major units as stored: ACM Compute payment
// amounts are whole INR rupees (GST is 18% of amount).
type Money struct {
	Payments      int64
	Amount        int64
	GST           int64
	AmountWithGST int64
}

type PurposeRevenue struct {
	Purpose string
	Money
}

type CategoryRevenue struct {
	Category string
	Money
}

type receiptRow struct {
	Purpose       string    `db:"purpose"`
	Category      string    `db:"category"`
	Name          string    `db:"name"`
	Email         string    `db:"email"`
	Phone         *string   `db:"phone"`
	TxnID         string    `db:"txn_id"`
	Amount        int64     `db:"amount"`
	GST           int64     `db:"gst"`
	AmountWithGST int64     `db:"amount_with_gst"`
	PaidAt        time.Time `db:"paid_at"`
}

// Receipt is one succeeded payment and the person it came from.
// Category is the user type the UI filters on.
type Receipt struct {
	Purpose       string
	Category      string
	Name          string
	Email         string
	Phone         *string
	TransactionID string
	Amount        int64
	GST           int64
	AmountWithGST int64
	PaidAt        time.Time
}

type Revenue struct {
	Currency               string
	Earned                 Money
	ByPurpose              []PurposeRevenue
	RegistrationByCategory []CategoryRevenue
	Receipts               []Receipt
	Failed                 Money
}

func SummarizeRevenue(rows []revenueRow, categories []categoryRevenueRow) Revenue {
	out := Revenue{
		Currency:               "INR",
		ByPurpose:              []PurposeRevenue{},
		RegistrationByCategory: []CategoryRevenue{},
		Receipts:               []Receipt{},
	}
	byPurpose := map[string]*PurposeRevenue{}
	order := []string{}
	for _, row := range rows {
		if row.Currency != "" {
			out.Currency = row.Currency
		}
		bucket := Money{
			Payments:      row.Payments,
			Amount:        row.Amount,
			GST:           row.GST,
			AmountWithGST: row.AmountWithGST,
		}
		switch row.TxnStatus {
		case "succeeded":
			out.Earned = addMoney(out.Earned, bucket)
			item, ok := byPurpose[row.Purpose]
			if !ok {
				item = &PurposeRevenue{Purpose: row.Purpose}
				byPurpose[row.Purpose] = item
				order = append(order, row.Purpose)
			}
			item.Money = addMoney(item.Money, bucket)
		case "failed":
			out.Failed = addMoney(out.Failed, bucket)
		}
	}
	for _, purpose := range order {
		out.ByPurpose = append(out.ByPurpose, *byPurpose[purpose])
	}
	for _, row := range categories {
		out.RegistrationByCategory = append(out.RegistrationByCategory, CategoryRevenue{
			Category: row.Category,
			Money: Money{
				Payments:      row.Payments,
				Amount:        row.Amount,
				GST:           row.GST,
				AmountWithGST: row.AmountWithGST,
			},
		})
	}
	return out
}

func MapReceipts(rows []receiptRow) []Receipt {
	out := make([]Receipt, 0, len(rows))
	for _, row := range rows {
		out = append(out, Receipt{
			Purpose:       row.Purpose,
			Category:      row.Category,
			Name:          row.Name,
			Email:         row.Email,
			Phone:         trimPtr(row.Phone),
			TransactionID: row.TxnID,
			Amount:        row.Amount,
			GST:           row.GST,
			AmountWithGST: row.AmountWithGST,
			PaidAt:        row.PaidAt,
		})
	}
	return out
}

func addMoney(a, b Money) Money {
	return Money{
		Payments:      a.Payments + b.Payments,
		Amount:        a.Amount + b.Amount,
		GST:           a.GST + b.GST,
		AmountWithGST: a.AmountWithGST + b.AmountWithGST,
	}
}
