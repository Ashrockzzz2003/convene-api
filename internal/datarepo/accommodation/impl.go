package accommodationrepo

import (
	"context"
	"errors"
	"fmt"
	"time"

	dbqueries "github.com/IAmRiteshKoushik/convene-platform/internal/infra/db/gen"
	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/textutils"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type repoImpl struct {
	dbtx dbqueries.DBTX
	log  *logger.Logger
}

func NewRepo(dbtx dbqueries.DBTX, log *logger.Logger) DataRepo {
	return &repoImpl{dbtx: dbtx, log: log.Named(literals.RepoAccommodation)}
}

func (r *repoImpl) GetOrganizationBySlug(ctx context.Context, slug string) (*Org, error) {
	q := dbqueries.New()
	row, err := q.GetOrganizationBySlug(ctx, r.dbtx, slug)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &Org{ID: row.ID, Slug: row.Slug}, nil
}

func (r *repoImpl) InsertPool(ctx context.Context, p InsertPoolParams) (*Pool, error) {
	q := dbqueries.New()
	row, err := q.InsertAccommodationPool(ctx, r.dbtx, &dbqueries.InsertAccommodationPoolParams{
		ID:        p.ID,
		OrgID:     p.OrgID,
		Name:      p.Name,
		Location:  p.Location,
		CreatedAt: textutils.ToPgtime(p.CreatedAt),
	})
	if err != nil {
		return nil, err
	}
	return mapPool(row), nil
}

func (r *repoImpl) GetPoolByID(ctx context.Context, id uuid.UUID) (*Pool, error) {
	q := dbqueries.New()
	row, err := q.GetAccommodationPoolByID(ctx, r.dbtx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapPool(row), nil
}

func (r *repoImpl) ListPoolsByOrgID(ctx context.Context, orgID uuid.UUID) ([]Pool, error) {
	q := dbqueries.New()
	rows, err := q.ListAccommodationPoolsByOrgID(ctx, r.dbtx, orgID)
	if err != nil {
		return nil, err
	}
	out := make([]Pool, 0, len(rows))
	for _, row := range rows {
		out = append(out, *mapPool(row))
	}
	return out, nil
}

func (r *repoImpl) UpdatePool(ctx context.Context, p UpdatePoolParams) (*Pool, error) {
	q := dbqueries.New()
	row, err := q.UpdateAccommodationPool(ctx, r.dbtx, &dbqueries.UpdateAccommodationPoolParams{
		ID:        p.ID,
		Name:      p.Name,
		Location:  p.Location,
		UpdatedAt: textutils.ToPgtime(p.UpdatedAt),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapPool(row), nil
}

func (r *repoImpl) DeletePool(ctx context.Context, id uuid.UUID) error {
	q := dbqueries.New()
	return q.DeleteAccommodationPool(ctx, r.dbtx, id)
}

func (r *repoImpl) CountRoomsByPoolID(ctx context.Context, poolID uuid.UUID) (int64, error) {
	q := dbqueries.New()
	return q.CountAccommodationRoomsByPoolID(ctx, r.dbtx, poolID)
}

func (r *repoImpl) InsertRoom(ctx context.Context, p InsertRoomParams) (*Room, error) {
	q := dbqueries.New()
	row, err := q.InsertAccommodationRoom(ctx, r.dbtx, &dbqueries.InsertAccommodationRoomParams{
		ID:               p.ID,
		PoolID:           p.PoolID,
		Number:           p.Number,
		Floor:            p.Floor,
		RoomType:         p.RoomType,
		Capacity:         int32(p.Capacity),
		Gender:           p.Gender,
		Ac:               p.AC,
		AttachedBathroom: p.AttachedBathroom,
		Notes:            textPtr(p.Notes),
		CreatedAt:        textutils.ToPgtime(p.CreatedAt),
	})
	if err != nil {
		return nil, err
	}
	return mapRoom(row), nil
}

func (r *repoImpl) GetRoomByID(ctx context.Context, id uuid.UUID) (*Room, error) {
	q := dbqueries.New()
	row, err := q.GetAccommodationRoomByID(ctx, r.dbtx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapRoom(row), nil
}

func (r *repoImpl) GetRoomByIDForUpdate(ctx context.Context, id uuid.UUID) (*Room, error) {
	q := dbqueries.New()
	row, err := q.GetAccommodationRoomByIDForUpdate(ctx, r.dbtx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapRoom(row), nil
}

func (r *repoImpl) ListRoomsByPoolID(ctx context.Context, poolID uuid.UUID) ([]Room, error) {
	q := dbqueries.New()
	rows, err := q.ListAccommodationRoomsByPoolID(ctx, r.dbtx, poolID)
	if err != nil {
		return nil, err
	}
	out := make([]Room, 0, len(rows))
	for _, row := range rows {
		out = append(out, *mapRoom(row))
	}
	return out, nil
}

func (r *repoImpl) ListRoomsWithOccupancy(ctx context.Context, orgID uuid.UUID, f RoomFilter, now time.Time, stay StayWindow) ([]RoomWithOccupancy, error) {
	q := dbqueries.New()
	rows, err := q.ListAccommodationRoomsWithOccupancyByOrgID(ctx, r.dbtx, &dbqueries.ListAccommodationRoomsWithOccupancyByOrgIDParams{
		Now:              textutils.ToPgtime(now),
		CheckIn:          textutils.ToPgtime(stay.CheckIn),
		CheckOut:         textutils.ToPgtime(stay.CheckOut),
		OrgID:            orgID,
		Gender:           textPtr(f.Gender),
		Ac:               boolPtr(f.AC),
		AttachedBathroom: boolPtr(f.AttachedBathroom),
		Sharing:          boolPtr(f.Sharing),
	})
	if err != nil {
		return nil, err
	}
	out := make([]RoomWithOccupancy, 0, len(rows))
	for _, row := range rows {
		out = append(out, RoomWithOccupancy{
			Room: Room{
				ID:               row.ID,
				PoolID:           row.PoolID,
				Number:           row.Number,
				Floor:            row.Floor,
				RoomType:         row.RoomType,
				Capacity:         int(row.Capacity),
				Gender:           row.Gender,
				AC:               row.Ac,
				AttachedBathroom: row.AttachedBathroom,
				Notes:            fromPgText(row.Notes),
				CreatedAt:        fromPgTime(row.CreatedAt),
				UpdatedAt:        fromPgTime(row.UpdatedAt),
			},
			PoolName:     row.PoolName,
			PoolLocation: row.PoolLocation,
			Occupied:     int(row.Occupied),
		})
	}
	return out, nil
}

func (r *repoImpl) UpdateRoom(ctx context.Context, p UpdateRoomParams) (*Room, error) {
	q := dbqueries.New()
	row, err := q.UpdateAccommodationRoom(ctx, r.dbtx, &dbqueries.UpdateAccommodationRoomParams{
		ID:               p.ID,
		Number:           p.Number,
		Floor:            p.Floor,
		RoomType:         p.RoomType,
		Capacity:         int32(p.Capacity),
		Gender:           p.Gender,
		Ac:               p.AC,
		AttachedBathroom: p.AttachedBathroom,
		Notes:            textPtr(p.Notes),
		UpdatedAt:        textutils.ToPgtime(p.UpdatedAt),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapRoom(row), nil
}

func (r *repoImpl) UpdateRoomPoolID(ctx context.Context, roomID, poolID uuid.UUID, updatedAt time.Time) (*Room, error) {
	q := dbqueries.New()
	row, err := q.UpdateAccommodationRoomPoolID(ctx, r.dbtx, &dbqueries.UpdateAccommodationRoomPoolIDParams{
		ID:        roomID,
		PoolID:    poolID,
		UpdatedAt: textutils.ToPgtime(updatedAt),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapRoom(row), nil
}

func (r *repoImpl) DeleteRoom(ctx context.Context, id uuid.UUID) error {
	q := dbqueries.New()
	return q.DeleteAccommodationRoom(ctx, r.dbtx, id)
}

func (r *repoImpl) CountActiveAllotmentsByRoomID(ctx context.Context, roomID uuid.UUID, now time.Time, stay StayWindow) (int64, error) {
	q := dbqueries.New()
	return q.CountActiveAccommodationAllotmentsByRoomID(ctx, r.dbtx, &dbqueries.CountActiveAccommodationAllotmentsByRoomIDParams{
		RoomID:   roomID,
		Now:      textutils.ToPgtime(now),
		CheckIn:  textutils.ToPgtime(stay.CheckIn),
		CheckOut: textutils.ToPgtime(stay.CheckOut),
	})
}

func (r *repoImpl) InsertAllotment(ctx context.Context, p InsertAllotmentParams) (*Allotment, error) {
	q := dbqueries.New()
	txnIDs := p.RegistrationTransactionIDs
	if txnIDs == nil {
		txnIDs = []string{}
	}
	row, err := q.InsertAccommodationAllotment(ctx, r.dbtx, &dbqueries.InsertAccommodationAllotmentParams{
		ID:                         p.ID,
		RoomID:                     p.RoomID,
		UserID:                     p.UserID,
		GuestName:                  p.GuestName,
		GuestEmail:                 p.GuestEmail,
		GuestPhone:                 textPtr(p.GuestPhone),
		GuestGender:                textPtr(p.GuestGender),
		Status:                     p.Status,
		Source:                     p.Source,
		PartnerRef:                 textPtr(p.PartnerRef),
		RegistrationTransactionIds: txnIDs,
		Notes:                      textPtr(p.Notes),
		CheckInAt:                  textutils.ToPgtime(p.CheckInAt),
		CheckOutAt:                 textutils.ToPgtime(p.CheckOutAt),
		ExpiresAt:                  timePtr(p.ExpiresAt),
		ConfirmedAt:                timePtr(p.ConfirmedAt),
		AllottedAt:                 textutils.ToPgtime(p.AllottedAt),
	})
	if err != nil {
		return nil, err
	}
	return mapAllotment(row), nil
}

func (r *repoImpl) GetAllotmentByID(ctx context.Context, id uuid.UUID) (*Allotment, error) {
	q := dbqueries.New()
	row, err := q.GetAccommodationAllotmentByID(ctx, r.dbtx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapAllotment(row), nil
}

func (r *repoImpl) GetAllotmentByIDForUpdate(ctx context.Context, id uuid.UUID) (*Allotment, error) {
	q := dbqueries.New()
	row, err := q.GetAccommodationAllotmentByIDForUpdate(ctx, r.dbtx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapAllotment(row), nil
}

func (r *repoImpl) ListActiveAllotmentsByGuestEmail(ctx context.Context, emailNormalized string, now time.Time) ([]Allotment, error) {
	q := dbqueries.New()
	rows, err := q.ListActiveAccommodationAllotmentsByGuestEmail(ctx, r.dbtx, &dbqueries.ListActiveAccommodationAllotmentsByGuestEmailParams{
		GuestEmail: emailNormalized,
		Now:        textutils.ToPgtime(now),
	})
	if err != nil {
		return nil, err
	}
	out := make([]Allotment, 0, len(rows))
	for _, row := range rows {
		out = append(out, *mapAllotment(row))
	}
	return out, nil
}

func (r *repoImpl) ListActiveAllotmentsByRoomID(ctx context.Context, roomID uuid.UUID, now time.Time) ([]Allotment, error) {
	q := dbqueries.New()
	rows, err := q.ListActiveAccommodationAllotmentsByRoomID(ctx, r.dbtx, &dbqueries.ListActiveAccommodationAllotmentsByRoomIDParams{
		RoomID: roomID,
		Now:    textutils.ToPgtime(now),
	})
	if err != nil {
		return nil, err
	}
	out := make([]Allotment, 0, len(rows))
	for _, row := range rows {
		out = append(out, *mapAllotment(row))
	}
	return out, nil
}

func (r *repoImpl) GetActiveAllotmentByUserID(ctx context.Context, userID uuid.UUID, now time.Time) (*Allotment, error) {
	q := dbqueries.New()
	row, err := q.GetActiveAccommodationAllotmentByUserID(ctx, r.dbtx, &dbqueries.GetActiveAccommodationAllotmentByUserIDParams{
		UserID: userID,
		Now:    textutils.ToPgtime(now),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapAllotment(row), nil
}

func (r *repoImpl) UpdateAllotment(ctx context.Context, p UpdateAllotmentParams) (*Allotment, error) {
	q := dbqueries.New()
	row, err := q.UpdateAccommodationAllotment(ctx, r.dbtx, &dbqueries.UpdateAccommodationAllotmentParams{
		ID:         p.ID,
		RoomID:     p.RoomID,
		Notes:      textPtr(p.Notes),
		CheckInAt:  textutils.ToPgtime(p.CheckInAt),
		CheckOutAt: textutils.ToPgtime(p.CheckOutAt),
		UpdatedAt:  textutils.ToPgtime(p.UpdatedAt),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapAllotment(row), nil
}

func (r *repoImpl) ConfirmAllotment(ctx context.Context, p ConfirmAllotmentParams) (*Allotment, error) {
	q := dbqueries.New()
	row, err := q.ConfirmAccommodationAllotment(ctx, r.dbtx, &dbqueries.ConfirmAccommodationAllotmentParams{
		ID:                   p.ID,
		PaymentTransactionID: textutils.ToPgstring(p.PaymentTransactionID),
		PaymentAmount:        floatToNumeric(p.PaymentAmount),
		PaidAt:               timePtr(p.PaidAt),
		ConfirmedAt:          textutils.ToPgtime(p.ConfirmedAt),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapAllotment(row), nil
}

func (r *repoImpl) PatchAllotmentSyncFields(ctx context.Context, p PatchAllotmentSyncFieldsParams) (*Allotment, error) {
	q := dbqueries.New()
	txnIDs := p.RegistrationTransactionIDs
	if txnIDs == nil {
		txnIDs = []string{}
	}
	row, err := q.PatchAccommodationAllotmentSyncFields(ctx, r.dbtx, &dbqueries.PatchAccommodationAllotmentSyncFieldsParams{
		ID:                         p.ID,
		RegistrationTransactionIds: txnIDs,
		UpdatedAt:                  textutils.ToPgtime(p.UpdatedAt),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapAllotment(row), nil
}

func (r *repoImpl) ListActiveAllotmentsByOrgID(ctx context.Context, orgID uuid.UUID, now time.Time) ([]Allotment, error) {
	q := dbqueries.New()
	rows, err := q.ListActiveAccommodationAllotmentsByOrgID(ctx, r.dbtx, &dbqueries.ListActiveAccommodationAllotmentsByOrgIDParams{
		OrgID: orgID,
		Now:   textutils.ToPgtime(now),
	})
	if err != nil {
		return nil, err
	}
	out := make([]Allotment, 0, len(rows))
	for _, row := range rows {
		out = append(out, *mapAllotment(row))
	}
	return out, nil
}

func (r *repoImpl) ExpireStaleAllotments(ctx context.Context, now time.Time) (int64, error) {
	q := dbqueries.New()
	return q.ExpireStaleAccommodationAllotments(ctx, r.dbtx, textutils.ToPgtime(now))
}

func (r *repoImpl) DeleteAllotment(ctx context.Context, id uuid.UUID) error {
	q := dbqueries.New()
	return q.DeleteAccommodationAllotment(ctx, r.dbtx, id)
}

func (r *repoImpl) InsertRequest(ctx context.Context, p InsertRequestParams) (*Request, error) {
	q := dbqueries.New()
	row, err := q.InsertAccommodationRequest(ctx, r.dbtx, &dbqueries.InsertAccommodationRequestParams{
		ID:         p.ID,
		OrgID:      p.OrgID,
		UserID:     p.UserID,
		Status:     p.Status,
		CheckInAt:  textutils.ToPgtime(p.CheckInAt),
		CheckOutAt: textutils.ToPgtime(p.CheckOutAt),
		CreatedAt:  textutils.ToPgtime(p.CreatedAt),
	})
	if err != nil {
		return nil, err
	}
	return mapRequest(row), nil
}

func (r *repoImpl) GetOpenRequestByUserID(ctx context.Context, userID uuid.UUID) (*Request, error) {
	q := dbqueries.New()
	row, err := q.GetOpenAccommodationRequestByUserID(ctx, r.dbtx, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapRequest(row), nil
}

func (r *repoImpl) CancelOpenRequestByUserID(ctx context.Context, userID uuid.UUID, updatedAt time.Time) error {
	q := dbqueries.New()
	return q.CancelAccommodationRequestByUserID(ctx, r.dbtx, &dbqueries.CancelAccommodationRequestByUserIDParams{
		UserID:    userID,
		UpdatedAt: textutils.ToPgtime(updatedAt),
	})
}

func mapPool(row *dbqueries.AccommodationPool) *Pool {
	if row == nil {
		return nil
	}
	return &Pool{
		ID:        row.ID,
		OrgID:     row.OrgID,
		Name:      row.Name,
		Location:  row.Location,
		CreatedAt: fromPgTime(row.CreatedAt),
		UpdatedAt: fromPgTime(row.UpdatedAt),
	}
}

func mapRoom(row *dbqueries.AccommodationRoom) *Room {
	if row == nil {
		return nil
	}
	return &Room{
		ID:               row.ID,
		PoolID:           row.PoolID,
		Number:           row.Number,
		Floor:            row.Floor,
		RoomType:         row.RoomType,
		Capacity:         int(row.Capacity),
		Gender:           row.Gender,
		AC:               row.Ac,
		AttachedBathroom: row.AttachedBathroom,
		Notes:            fromPgText(row.Notes),
		CreatedAt:        fromPgTime(row.CreatedAt),
		UpdatedAt:        fromPgTime(row.UpdatedAt),
	}
}

func mapAllotment(row *dbqueries.AccommodationAllotment) *Allotment {
	if row == nil {
		return nil
	}
	txnIDs := row.RegistrationTransactionIds
	if txnIDs == nil {
		txnIDs = []string{}
	}
	return &Allotment{
		ID:                         row.ID,
		RoomID:                     row.RoomID,
		UserID:                     row.UserID,
		GuestName:                  row.GuestName,
		GuestEmail:                 row.GuestEmail,
		GuestPhone:                 fromPgText(row.GuestPhone),
		GuestGender:                fromPgText(row.GuestGender),
		Status:                     row.Status,
		Source:                     row.Source,
		PartnerRef:                 fromPgText(row.PartnerRef),
		RegistrationTransactionIDs: txnIDs,
		PaymentTransactionID:       fromPgText(row.PaymentTransactionID),
		PaymentAmount:              numericToFloat(row.PaymentAmount),
		PaidAt:                     fromPgTimePtr(row.PaidAt),
		Notes:                      fromPgText(row.Notes),
		CheckInAt:                  fromPgTime(row.CheckInAt),
		CheckOutAt:                 fromPgTime(row.CheckOutAt),
		ExpiresAt:                  fromPgTimePtr(row.ExpiresAt),
		ConfirmedAt:                fromPgTimePtr(row.ConfirmedAt),
		AllottedAt:                 fromPgTime(row.AllottedAt),
		UpdatedAt:                  fromPgTime(row.UpdatedAt),
	}
}

func mapRequest(row *dbqueries.AccommodationRequest) *Request {
	if row == nil {
		return nil
	}
	return &Request{
		ID:         row.ID,
		OrgID:      row.OrgID,
		UserID:     row.UserID,
		Status:     row.Status,
		CheckInAt:  fromPgTime(row.CheckInAt),
		CheckOutAt: fromPgTime(row.CheckOutAt),
		CreatedAt:  fromPgTime(row.CreatedAt),
		UpdatedAt:  fromPgTime(row.UpdatedAt),
	}
}

func textPtr(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *s, Valid: true}
}

func boolPtr(b *bool) pgtype.Bool {
	if b == nil {
		return pgtype.Bool{}
	}
	return pgtype.Bool{Bool: *b, Valid: true}
}

func timePtr(t *time.Time) pgtype.Timestamp {
	if t == nil {
		return pgtype.Timestamp{}
	}
	return textutils.ToPgtime(*t)
}

func fromPgText(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	s := t.String
	return &s
}

func fromPgTime(t pgtype.Timestamp) time.Time {
	if !t.Valid {
		return time.Time{}
	}
	return t.Time
}

func fromPgTimePtr(t pgtype.Timestamp) *time.Time {
	if !t.Valid {
		return nil
	}
	v := t.Time
	return &v
}

func floatToNumeric(f *float64) pgtype.Numeric {
	if f == nil {
		return pgtype.Numeric{}
	}
	var n pgtype.Numeric
	_ = n.Scan(fmt.Sprintf("%.2f", *f))
	return n
}

func numericToFloat(n pgtype.Numeric) *float64 {
	if !n.Valid {
		return nil
	}
	v, err := n.Float64Value()
	if err != nil || !v.Valid {
		return nil
	}
	f := v.Float64
	return &f
}
