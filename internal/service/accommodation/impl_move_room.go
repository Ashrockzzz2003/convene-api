package accommodation

import (
	"context"
	"errors"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/accommodation"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

// MoveRoom points a room at another pool in the same org. Allotments stay on
// the room id, so stays are preserved.
func (s *impl) MoveRoom(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	poolID, roomID uuid.UUID,
	req *models.MoveRoomRequest,
) (models.RoomDTO, error) {
	var out models.RoomDTO
	src, err := s.requirePool(ctx, poolID)
	if err != nil {
		return out, err
	}
	if err := s.authorize(principal, "accommodation.room.move", &src.OrgID); err != nil {
		return out, err
	}
	if _, err := s.requireRoomInPool(ctx, poolID, roomID); err != nil {
		return out, err
	}
	dest, err := s.requirePool(ctx, req.PoolID)
	if err != nil {
		return out, err
	}
	if dest.OrgID != src.OrgID {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
	}
	if dest.ID == src.ID {
		room, err := s.requireRoomInPool(ctx, poolID, roomID)
		if err != nil {
			return out, err
		}
		return s.enrichRoom(ctx, room, true)
	}

	err = s.inTx(ctx, func(txs *impl) error {
		arepo := txs.store.GetAccommodationRepo()
		locked, err := arepo.GetRoomByIDForUpdate(ctx, roomID)
		if err != nil {
			return internalErr(err)
		}
		if locked == nil || locked.PoolID != poolID {
			return custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
		}
		row, err := arepo.UpdateRoomPoolID(ctx, roomID, dest.ID, nowUTC())
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				return conflictErr("room number already exists in the destination pool", map[string]any{
					"number":  locked.Number,
					"pool_id": dest.ID,
				})
			}
			return internalErr(err)
		}
		out, err = txs.enrichRoom(ctx, row, true)
		return err
	})
	return out, err
}
