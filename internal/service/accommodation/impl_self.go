package accommodation

import (
	"context"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/accommodation"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/accommodation"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/idutils"
)

func (s *impl) GetMe(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
) (models.SelfStatusDTO, error) {
	allot, err := s.store.GetAccommodationRepo().GetActiveAllotmentByUserID(ctx, principal.UserID, nowUTC())
	if err != nil {
		return models.SelfStatusDTO{}, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if allot != nil {
		room, err := s.store.GetAccommodationRepo().GetRoomByID(ctx, allot.RoomID)
		if err != nil {
			return models.SelfStatusDTO{}, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		checkIn := allot.CheckInAt
		checkOut := allot.CheckOutAt
		out := models.SelfStatusDTO{
			State:       models.SelfStateAllotted,
			AllotmentID: &allot.ID,
			CheckInAt:   &checkIn,
			CheckOutAt:  &checkOut,
		}
		if room != nil {
			out.RoomNumber = &room.Number
			pool, err := s.store.GetAccommodationRepo().GetPoolByID(ctx, room.PoolID)
			if err != nil {
				return models.SelfStatusDTO{}, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
					SetCustAppError(custerr.SetErr(err))
			}
			if pool != nil {
				out.PoolName = &pool.Name
			}
		}
		return out, nil
	}
	open, err := s.store.GetAccommodationRepo().GetOpenRequestByUserID(ctx, principal.UserID)
	if err != nil {
		return models.SelfStatusDTO{}, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if open != nil {
		checkIn := open.CheckInAt
		checkOut := open.CheckOutAt
		return models.SelfStatusDTO{
			State:      models.SelfStateRequested,
			CheckInAt:  &checkIn,
			CheckOutAt: &checkOut,
		}, nil
	}
	return models.SelfStatusDTO{State: models.SelfStateNotRequested}, nil
}

func (s *impl) CreateRequest(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	req *models.CreateStayRequestBody,
) (models.SelfStatusDTO, error) {
	allot, err := s.store.GetAccommodationRepo().GetActiveAllotmentByUserID(ctx, principal.UserID, nowUTC())
	if err != nil {
		return models.SelfStatusDTO{}, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if allot != nil {
		return models.SelfStatusDTO{}, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage("you already have an allotted room"))
	}
	open, err := s.store.GetAccommodationRepo().GetOpenRequestByUserID(ctx, principal.UserID)
	if err != nil {
		return models.SelfStatusDTO{}, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if open != nil {
		return models.SelfStatusDTO{}, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage("you already have an open stay request"))
	}
	orgID, err := s.accommodationOrgID(ctx)
	if err != nil {
		return models.SelfStatusDTO{}, err
	}
	checkIn := req.CheckInAt.UTC()
	checkOut := req.CheckOutAt.UTC()
	if err := s.inTx(ctx, func(txs *impl) error {
		if _, err := txs.store.GetAccommodationRepo().InsertRequest(ctx, repo.InsertRequestParams{
			ID:         idutils.NewUUID(),
			OrgID:      orgID,
			UserID:     principal.UserID,
			Status:     models.RequestStatusRequested,
			CheckInAt:  checkIn,
			CheckOutAt: checkOut,
			CreatedAt:  nowUTC(),
		}); err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		return nil
	}); err != nil {
		return models.SelfStatusDTO{}, err
	}
	return models.SelfStatusDTO{
		State:      models.SelfStateRequested,
		CheckInAt:  &checkIn,
		CheckOutAt: &checkOut,
	}, nil
}
