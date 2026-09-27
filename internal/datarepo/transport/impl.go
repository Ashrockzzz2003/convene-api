package transportrepo

import (
	"context"
	"encoding/json"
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
	return &repoImpl{dbtx: dbtx, log: log.Named(literals.RepoTransport)}
}

func (r *repoImpl) GetOrganizationBySlug(ctx context.Context, slug string) (*Org, error) {
	q := dbqueries.New()
	row, err := q.GetOrganizationBySlug(ctx, r.dbtx, slug)
	if err != nil {
		if errorsIsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &Org{ID: row.ID, Slug: row.Slug}, nil
}

func (r *repoImpl) InsertRequest(ctx context.Context, p InsertRequestParams) (*TransportRequest, error) {
	q := dbqueries.New()
	row, err := q.InsertTransportRequest(ctx, r.dbtx, &dbqueries.InsertTransportRequestParams{
		ID:                       p.ID,
		OrgID:                    p.OrgID,
		RequesterUserID:          uuidPtr(p.RequesterUserID),
		GuestName:                p.GuestName,
		GuestEmail:               p.GuestEmail,
		Notes:                    textPtr(p.Notes),
		PickupStatus:                       textPtr(p.Pickup.Status),
		PickupLocation:                     textPtr(p.Pickup.Location),
		PickupCampusLocation:               textPtr(p.Pickup.CampusLocation),
		PickupMapsUrl:                      textPtr(p.Pickup.MapsURL),
		PickupExpectedAt:                   timePtr(p.Pickup.ExpectedAt),
		PickupFleetRegistration:            textPtr(p.Pickup.FleetRegistration),
		PickupFleetDriverName:              textPtr(p.Pickup.FleetDriverName),
		PickupFleetDriverContact:           textPtr(p.Pickup.FleetDriverContact),
		PickupFleetCarModel:                textPtr(p.Pickup.FleetCarModel),
		PickupCabType:                      textPtr(p.Pickup.CabType),
		PickupDistanceKm:                   floatToNumeric(p.Pickup.DistanceKm),
		PickupCancellationReason:           textPtr(p.Pickup.CancellationReason),
		PickupChangeIntent:                 textPtr(p.Pickup.ChangeIntent),
		PickupChangeMessage:                textPtr(p.Pickup.ChangeMessage),
		PickupChangeProposedLocation:       textPtr(p.Pickup.ChangeProposedLocation),
		PickupChangeProposedMapsUrl:        textPtr(p.Pickup.ChangeProposedMapsURL),
		PickupChangeProposedExpectedAt:     timePtr(p.Pickup.ChangeProposedExpectedAt),
		PickupChangeRequestedAt:            timePtr(p.Pickup.ChangeRequestedAt),
		DropStatus:                         textPtr(p.Drop.Status),
		DropLocation:                       textPtr(p.Drop.Location),
		DropCampusLocation:                 textPtr(p.Drop.CampusLocation),
		DropMapsUrl:                        textPtr(p.Drop.MapsURL),
		DropExpectedAt:                     timePtr(p.Drop.ExpectedAt),
		DropFleetRegistration:              textPtr(p.Drop.FleetRegistration),
		DropFleetDriverName:                textPtr(p.Drop.FleetDriverName),
		DropFleetDriverContact:             textPtr(p.Drop.FleetDriverContact),
		DropFleetCarModel:                  textPtr(p.Drop.FleetCarModel),
		DropCabType:                        textPtr(p.Drop.CabType),
		DropDistanceKm:                     floatToNumeric(p.Drop.DistanceKm),
		DropCancellationReason:             textPtr(p.Drop.CancellationReason),
		DropChangeIntent:                   textPtr(p.Drop.ChangeIntent),
		DropChangeMessage:                  textPtr(p.Drop.ChangeMessage),
		DropChangeProposedLocation:         textPtr(p.Drop.ChangeProposedLocation),
		DropChangeProposedMapsUrl:          textPtr(p.Drop.ChangeProposedMapsURL),
		DropChangeProposedExpectedAt:       timePtr(p.Drop.ChangeProposedExpectedAt),
		DropChangeRequestedAt:              timePtr(p.Drop.ChangeRequestedAt),
		CreatedAt:                          textutils.ToPgtime(p.CreatedAt),
	})
	if err != nil {
		return nil, err
	}
	return mapRequest(row), nil
}

func (r *repoImpl) GetRequestByID(ctx context.Context, id uuid.UUID) (*TransportRequest, error) {
	q := dbqueries.New()
	row, err := q.GetTransportRequestByID(ctx, r.dbtx, id)
	if err != nil {
		if errorsIsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return mapRequest(row), nil
}

func (r *repoImpl) ListRequestsByOrgID(ctx context.Context, orgID uuid.UUID) ([]TransportRequest, error) {
	q := dbqueries.New()
	rows, err := q.ListTransportRequestsByOrgID(ctx, r.dbtx, orgID)
	if err != nil {
		return nil, err
	}
	out := make([]TransportRequest, 0, len(rows))
	for _, row := range rows {
		out = append(out, *mapRequest(row))
	}
	return out, nil
}

func (r *repoImpl) GetActiveByRequester(ctx context.Context, userID uuid.UUID) (*TransportRequest, error) {
	q := dbqueries.New()
	row, err := q.GetActiveTransportRequestByRequester(ctx, r.dbtx, uuidPtr(&userID))
	if err != nil {
		if errorsIsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return mapRequest(row), nil
}

func (r *repoImpl) UpdateRequest(ctx context.Context, p UpdateRequestParams) (*TransportRequest, error) {
	q := dbqueries.New()
	row, err := q.UpdateTransportRequest(ctx, r.dbtx, &dbqueries.UpdateTransportRequestParams{
		ID:                       p.ID,
		PickupStatus:                       textPtr(p.Pickup.Status),
		PickupLocation:                     textPtr(p.Pickup.Location),
		PickupCampusLocation:               textPtr(p.Pickup.CampusLocation),
		PickupMapsUrl:                      textPtr(p.Pickup.MapsURL),
		PickupExpectedAt:                   timePtr(p.Pickup.ExpectedAt),
		PickupFleetRegistration:            textPtr(p.Pickup.FleetRegistration),
		PickupFleetDriverName:              textPtr(p.Pickup.FleetDriverName),
		PickupFleetDriverContact:           textPtr(p.Pickup.FleetDriverContact),
		PickupFleetCarModel:                textPtr(p.Pickup.FleetCarModel),
		PickupCabType:                      textPtr(p.Pickup.CabType),
		PickupDistanceKm:                   floatToNumeric(p.Pickup.DistanceKm),
		PickupCancellationReason:           textPtr(p.Pickup.CancellationReason),
		PickupChangeIntent:                 textPtr(p.Pickup.ChangeIntent),
		PickupChangeMessage:                textPtr(p.Pickup.ChangeMessage),
		PickupChangeProposedLocation:       textPtr(p.Pickup.ChangeProposedLocation),
		PickupChangeProposedMapsUrl:        textPtr(p.Pickup.ChangeProposedMapsURL),
		PickupChangeProposedExpectedAt:     timePtr(p.Pickup.ChangeProposedExpectedAt),
		PickupChangeRequestedAt:            timePtr(p.Pickup.ChangeRequestedAt),
		DropStatus:                         textPtr(p.Drop.Status),
		DropLocation:                       textPtr(p.Drop.Location),
		DropCampusLocation:                 textPtr(p.Drop.CampusLocation),
		DropMapsUrl:                        textPtr(p.Drop.MapsURL),
		DropExpectedAt:                     timePtr(p.Drop.ExpectedAt),
		DropFleetRegistration:              textPtr(p.Drop.FleetRegistration),
		DropFleetDriverName:                textPtr(p.Drop.FleetDriverName),
		DropFleetDriverContact:             textPtr(p.Drop.FleetDriverContact),
		DropFleetCarModel:                  textPtr(p.Drop.FleetCarModel),
		DropCabType:                        textPtr(p.Drop.CabType),
		DropDistanceKm:                     floatToNumeric(p.Drop.DistanceKm),
		DropCancellationReason:             textPtr(p.Drop.CancellationReason),
		DropChangeIntent:                   textPtr(p.Drop.ChangeIntent),
		DropChangeMessage:                  textPtr(p.Drop.ChangeMessage),
		DropChangeProposedLocation:         textPtr(p.Drop.ChangeProposedLocation),
		DropChangeProposedMapsUrl:          textPtr(p.Drop.ChangeProposedMapsURL),
		DropChangeProposedExpectedAt:       timePtr(p.Drop.ChangeProposedExpectedAt),
		DropChangeRequestedAt:              timePtr(p.Drop.ChangeRequestedAt),
		UpdatedAt:                          textutils.ToPgtime(p.UpdatedAt),
		FromPickupStatus:                   textPtr(p.FromPickupStatus),
		FromDropStatus:                     textPtr(p.FromDropStatus),
	})
	if err != nil {
		if errorsIsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return mapRequest(row), nil
}

func (r *repoImpl) InsertNotification(ctx context.Context, p InsertNotificationParams) (*TransportNotification, error) {
	q := dbqueries.New()
	row, err := q.InsertTransportNotification(ctx, r.dbtx, &dbqueries.InsertTransportNotificationParams{
		ID:        p.ID,
		RequestID: p.RequestID,
		Audience:  p.Audience,
		Subject:   textPtr(p.Subject),
		Message:   p.Message,
		Extras:    metaBytes(p.Extras),
		SentBy:    p.SentBy,
		SentAt:    textutils.ToPgtime(p.SentAt),
	})
	if err != nil {
		return nil, err
	}
	return mapNotification(row), nil
}

func (r *repoImpl) ListNotificationsByRequestID(ctx context.Context, requestID uuid.UUID) ([]TransportNotification, error) {
	q := dbqueries.New()
	rows, err := q.ListTransportNotificationsByRequestID(ctx, r.dbtx, requestID)
	if err != nil {
		return nil, err
	}
	out := make([]TransportNotification, 0, len(rows))
	for _, row := range rows {
		out = append(out, *mapNotification(row))
	}
	return out, nil
}

func mapRequest(row *dbqueries.TransportRequest) *TransportRequest {
	if row == nil {
		return nil
	}
	return &TransportRequest{
		ID:              row.ID,
		OrgID:           row.OrgID,
		RequesterUserID: fromPgUUID(row.RequesterUserID),
		GuestName:       row.GuestName,
		GuestEmail:      row.GuestEmail,
		Notes:           fromPgText(row.Notes),
		Pickup: mapLegFields(
			row.PickupStatus, row.PickupLocation, row.PickupCampusLocation, row.PickupMapsUrl, row.PickupExpectedAt,
			row.PickupFleetRegistration, row.PickupFleetDriverName, row.PickupFleetDriverContact, row.PickupFleetCarModel,
			row.PickupCabType, row.PickupDistanceKm, row.PickupCancellationReason,
			row.PickupChangeIntent, row.PickupChangeMessage, row.PickupChangeProposedLocation, row.PickupChangeProposedMapsUrl,
			row.PickupChangeProposedExpectedAt, row.PickupChangeRequestedAt,
		),
		Drop: mapLegFields(
			row.DropStatus, row.DropLocation, row.DropCampusLocation, row.DropMapsUrl, row.DropExpectedAt,
			row.DropFleetRegistration, row.DropFleetDriverName, row.DropFleetDriverContact, row.DropFleetCarModel,
			row.DropCabType, row.DropDistanceKm, row.DropCancellationReason,
			row.DropChangeIntent, row.DropChangeMessage, row.DropChangeProposedLocation, row.DropChangeProposedMapsUrl,
			row.DropChangeProposedExpectedAt, row.DropChangeRequestedAt,
		),
		CreatedAt: fromPgTimeVal(row.CreatedAt),
		UpdatedAt: fromPgTimeVal(row.UpdatedAt),
	}
}

func mapLegFields(
	status, location, campusLocation, mapsURL pgtype.Text,
	expectedAt pgtype.Timestamp,
	fleetReg, fleetName, fleetContact, fleetModel, cabType pgtype.Text,
	distanceKm pgtype.Numeric,
	cancelReason pgtype.Text,
	changeIntent, changeMessage, changeProposedLoc, changeProposedMaps pgtype.Text,
	changeProposedExpected, changeRequestedAt pgtype.Timestamp,
) LegFields {
	return LegFields{
		Status:                   fromPgText(status),
		Location:                 fromPgText(location),
		CampusLocation:           fromPgText(campusLocation),
		MapsURL:                  fromPgText(mapsURL),
		ExpectedAt:               fromPgTimePtr(expectedAt),
		FleetRegistration:        fromPgText(fleetReg),
		FleetDriverName:          fromPgText(fleetName),
		FleetDriverContact:       fromPgText(fleetContact),
		FleetCarModel:            fromPgText(fleetModel),
		CabType:                  fromPgText(cabType),
		DistanceKm:               numericToFloat(distanceKm),
		CancellationReason:       fromPgText(cancelReason),
		ChangeIntent:             fromPgText(changeIntent),
		ChangeMessage:            fromPgText(changeMessage),
		ChangeProposedLocation:   fromPgText(changeProposedLoc),
		ChangeProposedMapsURL:    fromPgText(changeProposedMaps),
		ChangeProposedExpectedAt: fromPgTimePtr(changeProposedExpected),
		ChangeRequestedAt:        fromPgTimePtr(changeRequestedAt),
	}
}

func mapNotification(row *dbqueries.TransportNotification) *TransportNotification {
	return &TransportNotification{
		ID:        row.ID,
		RequestID: row.RequestID,
		Audience:  row.Audience,
		Subject:   fromPgText(row.Subject),
		Message:   row.Message,
		Extras:    json.RawMessage(row.Extras),
		SentBy:    row.SentBy,
		SentAt:    fromPgTimeVal(row.SentAt),
	}
}

func errorsIsNoRows(err error) bool {
	return errors.Is(err, pgx.ErrNoRows)
}

func textPtr(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *s, Valid: true}
}

func fromPgText(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	s := t.String
	return &s
}

func uuidPtr(id *uuid.UUID) pgtype.UUID {
	if id == nil {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: *id, Valid: true}
}

func fromPgUUID(u pgtype.UUID) *uuid.UUID {
	if !u.Valid {
		return nil
	}
	id := uuid.UUID(u.Bytes)
	return &id
}

func timePtr(t *time.Time) pgtype.Timestamp {
	if t == nil {
		return pgtype.Timestamp{}
	}
	return textutils.ToPgtime(t.UTC())
}

func fromPgTimePtr(t pgtype.Timestamp) *time.Time {
	if !t.Valid {
		return nil
	}
	v := t.Time
	return &v
}

func fromPgTimeVal(t pgtype.Timestamp) time.Time {
	if !t.Valid {
		return time.Time{}
	}
	return t.Time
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

func metaBytes(m json.RawMessage) []byte {
	if len(m) == 0 || string(m) == "null" {
		return nil
	}
	return []byte(m)
}
