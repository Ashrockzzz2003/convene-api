package accommodation

import (
	"context"
	"errors"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/accommodation"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/accommodation"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/idutils"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

func (s *impl) ListRooms(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	poolID uuid.UUID,
) ([]models.RoomDTO, error) {
	pool, err := s.requirePool(ctx, poolID)
	if err != nil {
		return nil, err
	}
	if err := s.authorize(principal, "accommodation.pool.read", &pool.OrgID); err != nil {
		return nil, err
	}
	rooms, err := s.store.GetAccommodationRepo().ListRoomsByPoolID(ctx, poolID)
	if err != nil {
		return nil, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	amendments, err := s.loadAmendmentsByOrg(ctx, pool.OrgID)
	if err != nil {
		return nil, err
	}
	out := make([]models.RoomDTO, 0, len(rooms))
	for i := range rooms {
		dto, err := s.enrichRoomWithAmendments(ctx, &rooms[i], true, amendments)
		if err != nil {
			return nil, err
		}
		out = append(out, dto)
	}
	return out, nil
}

func (s *impl) CreateRoom(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	poolID uuid.UUID,
	req *models.CreateRoomRequest,
) (models.RoomDTO, error) {
	var out models.RoomDTO
	pool, err := s.requirePool(ctx, poolID)
	if err != nil {
		return out, err
	}
	if err := s.authorize(principal, "accommodation.room.write", &pool.OrgID); err != nil {
		return out, err
	}
	gender, err := models.NormalizeGender(req.Gender)
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage(err.Error()))
	}
	ac := false
	if req.AC != nil {
		ac = *req.AC
	}
	attachedBathroom := true
	if req.AttachedBathroom != nil {
		attachedBathroom = *req.AttachedBathroom
	}
	err = s.inTx(ctx, func(txs *impl) error {
		row, err := txs.store.GetAccommodationRepo().InsertRoom(ctx, repo.InsertRoomParams{
			ID:               idutils.NewUUID(),
			PoolID:           poolID,
			Number:           req.Number,
			Floor:            req.Floor,
			RoomType:         normalizeRoomType(req.RoomType),
			Capacity:         req.Capacity,
			Gender:           gender,
			AC:               ac,
			AttachedBathroom: attachedBathroom,
			Notes:            req.Notes,
			CreatedAt:        nowUTC(),
		})
		if err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		out, err = txs.enrichRoom(ctx, row, true)
		return err
	})
	return out, err
}

func (s *impl) GetRoom(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	poolID, roomID uuid.UUID,
) (models.RoomDTO, error) {
	var out models.RoomDTO
	pool, err := s.requirePool(ctx, poolID)
	if err != nil {
		return out, err
	}
	if err := s.authorize(principal, "accommodation.pool.read", &pool.OrgID); err != nil {
		return out, err
	}
	room, err := s.requireRoomInPool(ctx, poolID, roomID)
	if err != nil {
		return out, err
	}
	return s.enrichRoom(ctx, room, true)
}

func (s *impl) UpdateRoom(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	poolID, roomID uuid.UUID,
	req *models.UpdateRoomRequest,
) (models.RoomDTO, error) {
	var out models.RoomDTO
	pool, err := s.requirePool(ctx, poolID)
	if err != nil {
		return out, err
	}
	if err := s.authorize(principal, "accommodation.room.write", &pool.OrgID); err != nil {
		return out, err
	}
	room, err := s.requireRoomInPool(ctx, poolID, roomID)
	if err != nil {
		return out, err
	}
	number := room.Number
	floor := room.Floor
	roomType := room.RoomType
	capacity := room.Capacity
	gender := room.Gender
	ac := room.AC
	attachedBathroom := room.AttachedBathroom
	notes := room.Notes
	if req.Number != nil {
		number = *req.Number
	}
	if req.Floor != nil {
		floor = *req.Floor
	}
	if req.RoomType != nil {
		roomType = normalizeRoomType(*req.RoomType)
	}
	if req.Capacity != nil {
		capacity = *req.Capacity
	}
	if req.Gender != nil {
		g, err := models.NormalizeGender(*req.Gender)
		if err != nil {
			return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
				SetCustAppError(custerr.SetMessage(err.Error()))
		}
		gender = g
	}
	if req.AC != nil {
		ac = *req.AC
	}
	if req.AttachedBathroom != nil {
		attachedBathroom = *req.AttachedBathroom
	}
	if req.Notes != nil {
		notes = req.Notes
	}
	allots, err := s.store.GetAccommodationRepo().ListActiveAllotmentsByRoomID(ctx, roomID, nowUTC())
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	peak := peakOccupancy(allots)
	if capacity < peak {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage("capacity cannot be less than current allotments"))
	}
	if gender != room.Gender && len(allots) > 0 {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage("gender cannot change while the room has active allotments"))
	}
	err = s.inTx(ctx, func(txs *impl) error {
		row, err := txs.store.GetAccommodationRepo().UpdateRoom(ctx, repo.UpdateRoomParams{
			ID:               roomID,
			Number:           number,
			Floor:            floor,
			RoomType:         roomType,
			Capacity:         capacity,
			Gender:           gender,
			AC:               ac,
			AttachedBathroom: attachedBathroom,
			Notes:            notes,
			UpdatedAt:        nowUTC(),
		})
		if err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		out, err = txs.enrichRoom(ctx, row, true)
		return err
	})
	return out, err
}

func (s *impl) DeleteRoom(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	poolID, roomID uuid.UUID,
) error {
	pool, err := s.requirePool(ctx, poolID)
	if err != nil {
		return err
	}
	if err := s.authorize(principal, "accommodation.room.write", &pool.OrgID); err != nil {
		return err
	}
	if _, err := s.requireRoomInPool(ctx, poolID, roomID); err != nil {
		return err
	}
	allots, err := s.store.GetAccommodationRepo().ListActiveAllotmentsByRoomID(ctx, roomID, nowUTC())
	if err != nil {
		return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if len(allots) > 0 {
		return custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage("room still has allotments"))
	}
	return s.inTx(ctx, func(txs *impl) error {
		if err := txs.store.GetAccommodationRepo().DeleteRoom(ctx, roomID); err != nil {
			// Expired holds keep their room reference; the FK blocks the delete.
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23503" {
				return custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
					SetCustAppError(custerr.SetMessage("room still has allotment history"))
			}
			return internalErr(err)
		}
		return nil
	})
}
