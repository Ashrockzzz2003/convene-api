package acmcompute

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/jackc/pgx/v5"
)

const detailSQL = `
SELECT
  lower(trim(u.email)) AS email,
  u.name,
  trim(u.category) AS profile_category,
  trim(r.category) AS reg_category,
  r.status AS reg_status,
  r.updated_at AS reg_updated_at
FROM registration r
JOIN "user" u ON u.id = r.user_id
WHERE nullif(trim(u.email), '') IS NOT NULL
ORDER BY email ASC, r.updated_at ASC, r.id ASC
`

type detailRow struct {
	Email           string    `db:"email"`
	Name            string    `db:"name"`
	ProfileCategory string    `db:"profile_category"`
	RegCategory     string    `db:"reg_category"`
	RegStatus       string    `db:"reg_status"`
	RegUpdatedAt    time.Time `db:"reg_updated_at"`
}

type liveReg struct {
	Email    string `json:"email"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Status   string `json:"status"`
}

// Manual: LIVE_CHECK=1 ACM_COMPUTE_DATABASE_URL=... CONVENE_BASE_URL=... CONVENE_LOGIN_EMAIL=... CONVENE_LOGIN_PASSWORD=... go test ./internal/infra/acmcompute -run TestLiveGroupAttendeesSync -v -count=1
func TestLiveGroupAttendeesSync(t *testing.T) {
	if os.Getenv("LIVE_CHECK") != "1" {
		t.Skip("set LIVE_CHECK=1 to run against ACM + prod API")
	}
	acmURL := os.Getenv("ACM_COMPUTE_DATABASE_URL")
	if acmURL == "" {
		t.Skip("ACM_COMPUTE_DATABASE_URL not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	log, err := logger.New("live-group-check", "dev", "error", false)
	if err != nil {
		t.Fatal(err)
	}
	client, err := New(ctx, acmURL, log)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	fixed, err := client.ListAttendees(ctx)
	if err != nil {
		t.Fatal(err)
	}
	fixedByEmail := map[string]Attendee{}
	for _, a := range fixed {
		fixedByEmail[a.Email] = a
	}

	conn, err := pgx.Connect(ctx, acmURL)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)
	qrows, err := conn.Query(ctx, detailSQL)
	if err != nil {
		t.Fatal(err)
	}
	details, err := pgx.CollectRows(qrows, pgx.RowToStructByName[detailRow])
	qrows.Close()
	if err != nil {
		t.Fatal(err)
	}

	profile := map[string]string{}
	regsByEmail := map[string][]detailRow{}
	for _, d := range details {
		email := strings.ToLower(strings.TrimSpace(d.Email))
		regsByEmail[email] = append(regsByEmail[email], d)
		if _, ok := profile[email]; !ok {
			profile[email] = strings.TrimSpace(d.ProfileCategory)
		}
	}

	t.Logf("fixed_grouped_attendees=%d registration_rows=%d unique_emails=%d",
		len(fixed), len(details), len(regsByEmail))

	multi := 0
	for email, regs := range regsByEmail {
		uniq := map[string]struct{}{}
		var hist []string
		for _, r := range regs {
			key := r.RegStatus + "|" + r.RegCategory
			if _, ok := uniq[key]; ok {
				continue
			}
			uniq[key] = struct{}{}
			hist = append(hist, fmt.Sprintf("%s/%s", r.RegStatus, r.RegCategory))
		}
		if len(uniq) <= 1 {
			continue
		}
		multi++
		att := fixedByEmail[email]
		t.Logf("MULTI %s | %s | history=%v | fixed_category=%q fixed_status=%s profile=%q",
			email, att.Name, hist, att.Category, att.Status, profile[email])
	}
	t.Logf("multi_distinct_reg_states=%d", multi)

	truthMismatches := 0
	for email, regs := range regsByEmail {
		wantCat, wantStatus := truthCategoryStatus(regs)
		att, ok := fixedByEmail[email]
		if !ok {
			truthMismatches++
			t.Errorf("MISSING_IN_FIXED %s", email)
			continue
		}
		if att.Category != wantCat || att.Status != wantStatus {
			truthMismatches++
			t.Errorf("TRUTH_DIFF %s fixed=(%q,%s) want=(%q,%s) profile=%q",
				email, att.Category, att.Status, wantCat, wantStatus, profile[email])
		}
	}
	t.Logf("truth_mismatches=%d", truthMismatches)

	profileMismatches := 0
	for email, att := range fixedByEmail {
		pc := profile[email]
		if pc == "" || pc == att.Category {
			continue
		}
		profileMismatches++
		t.Logf("PROFILE_DIFF %s fixed=%q profile=%q status=%s", email, att.Category, pc, att.Status)
	}
	t.Logf("profile_mismatches=%d", profileMismatches)

	// What prod still returns until this fix is deployed (old first-category wins).
	oldByEmail := oldGroupCategories(details)
	oldCatDiff := 0
	t.Logf("=== old (undeployed live) grouper vs fixed ===")
	for email, att := range fixedByEmail {
		oldCat := oldByEmail[email]
		if oldCat != att.Category {
			oldCatDiff++
			t.Logf("WOULD_FIX %s old_live=%q fixed=%q", email, oldCat, att.Category)
		}
	}
	t.Logf("old_vs_fixed_category_diffs=%d", oldCatDiff)

	base := strings.TrimRight(strings.TrimSpace(os.Getenv("CONVENE_BASE_URL")), "/")
	email := strings.TrimSpace(os.Getenv("CONVENE_LOGIN_EMAIL"))
	pass := os.Getenv("CONVENE_LOGIN_PASSWORD")
	if base == "" || email == "" || pass == "" {
		t.Log("live API skipped (set CONVENE_BASE_URL, CONVENE_LOGIN_EMAIL, CONVENE_LOGIN_PASSWORD)")
	} else if cookie, err := loginAPI(base, email, pass); err != nil {
		t.Logf("live API skipped (login failed: %v)", err)
	} else {
		live, err := fetchLiveRegistrations(base, cookie)
		if err != nil {
			t.Fatalf("live fetch: %v", err)
		}
		liveBy := map[string]liveReg{}
		for _, r := range live {
			liveBy[strings.ToLower(strings.TrimSpace(r.Email))] = r
		}
		t.Logf("live_count=%d fixed_count=%d", len(liveBy), len(fixedByEmail))
		onlyFixed, onlyLive, catDiff, statusDiff := 0, 0, 0, 0
		for em, att := range fixedByEmail {
			l, ok := liveBy[em]
			if !ok {
				onlyFixed++
				t.Logf("ONLY_FIXED %s cat=%q status=%s", em, att.Category, att.Status)
				continue
			}
			if l.Category != att.Category {
				catDiff++
				t.Logf("CAT_DIFF %s live=%q fixed=%q", em, l.Category, att.Category)
			}
			if l.Status != att.Status {
				statusDiff++
				t.Logf("STATUS_DIFF %s live=%s fixed=%s", em, l.Status, att.Status)
			}
		}
		for em, l := range liveBy {
			if _, ok := fixedByEmail[em]; !ok {
				onlyLive++
				t.Logf("ONLY_LIVE %s cat=%q status=%s", em, l.Category, l.Status)
			}
		}
		t.Logf("LIVE_SUMMARY only_fixed=%d only_live=%d category_diffs=%d status_diffs=%d",
			onlyFixed, onlyLive, catDiff, statusDiff)
	}

	t.Logf("SUMMARY truth_mismatches=%d old_vs_fixed_category_diffs=%d profile_mismatches=%d",
		truthMismatches, oldCatDiff, profileMismatches)
	if truthMismatches != 0 {
		t.Fatalf("fixed grouper is not 100%% vs paid/latest truth")
	}
}

// oldGroupCategories mirrors pre-fix GroupAttendees category rules:
// first non-empty category per email wins.
func oldGroupCategories(details []detailRow) map[string]string {
	out := map[string]string{}
	for _, d := range details {
		email := strings.ToLower(strings.TrimSpace(d.Email))
		if email == "" {
			continue
		}
		if out[email] != "" {
			continue
		}
		out[email] = strings.TrimSpace(d.RegCategory)
	}
	return out
}

func truthCategoryStatus(regs []detailRow) (category, status string) {
	for _, r := range regs {
		if strings.EqualFold(strings.TrimSpace(r.RegStatus), "paid") {
			status = StatusDone
			break
		}
	}
	if status == "" {
		status = MapStatus(regs[len(regs)-1].RegStatus)
	}
	var paidCat string
	var paidAt time.Time
	sawPaid := false
	for _, r := range regs {
		if !strings.EqualFold(strings.TrimSpace(r.RegStatus), "paid") {
			continue
		}
		cat := strings.TrimSpace(r.RegCategory)
		if cat == "" {
			continue
		}
		if !sawPaid || !r.RegUpdatedAt.Before(paidAt) {
			paidCat = cat
			paidAt = r.RegUpdatedAt
			sawPaid = true
		}
	}
	if sawPaid {
		return paidCat, status
	}
	for i := len(regs) - 1; i >= 0; i-- {
		cat := strings.TrimSpace(regs[i].RegCategory)
		if cat != "" {
			return cat, status
		}
	}
	return "", status
}

func loginAPI(baseURL, email, password string) (string, error) {
	payload, _ := json.Marshal(map[string]string{"email": email, "password": password})
	req, err := http.NewRequest("POST", baseURL+"/api/v1/auth/login", bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body)
	for _, c := range resp.Cookies() {
		if c.Name == "convene_session" {
			return c.Value, nil
		}
	}
	for _, h := range resp.Header.Values("Set-Cookie") {
		if strings.Contains(h, "convene_session=") {
			part := strings.SplitN(h, "convene_session=", 2)[1]
			return strings.SplitN(part, ";", 2)[0], nil
		}
	}
	return "", fmt.Errorf("no convene_session cookie (status %d)", resp.StatusCode)
}

func fetchLiveRegistrations(baseURL, cookie string) ([]liveReg, error) {
	req, err := http.NewRequest("GET", baseURL+"/api/v1/users/registrations", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+cookie)
	req.Header.Set("Accept", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("status %d: %s", resp.StatusCode, string(b[:min(300, len(b))]))
	}
	var env struct {
		Data struct {
			Registrations []liveReg `json:"registrations"`
		} `json:"data"`
	}
	if err := json.Unmarshal(b, &env); err != nil {
		return nil, err
	}
	return env.Data.Registrations, nil
}
