package accommodation

import (
	"context"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/accommodation"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/accommodation"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/idutils"
	"github.com/google/uuid"
)

func (s *impl) ListPools(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
) (models.ListPoolsResponse, error) {
	resp := models.ListPoolsResponse{Pools: []models.PoolDTO{}}
	orgID, err := s.accommodationOrgID(ctx)
	if err != nil {
		return resp, err
	}
	if err := s.authorize(principal, "accommodation.pool.read", &orgID); err != nil {
		return resp, err
	}
	rows, err := s.store.GetAccommodationRepo().ListPoolsByOrgID(ctx, orgID)
	if err != nil {
		return resp, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	amendments, err := s.loadAmendmentsByOrg(ctx, orgID)
	if err != nil {
		return resp, err
	}
	for i := range rows {
		dto, err := s.enrichPoolWithAmendments(ctx, &rows[i], amendments)
		if err != nil {
			return resp, err
		}
		resp.Pools = append(resp.Pools, dto)
	}
	return resp, nil
}

func (s *impl) CreatePool(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	req *models.CreatePoolRequest,
) (models.PoolDTO, error) {
	var out models.PoolDTO
	orgID, err := s.accommodationOrgID(ctx)
	if err != nil {
		return out, err
	}
	if err := s.authorize(principal, "accommodation.pool.write", &orgID); err != nil {
		return out, err
	}
	err = s.inTx(ctx, func(txs *impl) error {
		row, err := txs.store.GetAccommodationRepo().InsertPool(ctx, repo.InsertPoolParams{
			ID:        idutils.NewUUID(),
			OrgID:     orgID,
			Name:      req.Name,
			Location:  req.Location,
			CreatedAt: nowUTC(),
		})
		if err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		out, err = txs.enrichPool(ctx, row)
		return err
	})
	return out, err
}

func (s *impl) GetPool(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	poolID uuid.UUID,
) (models.PoolDTO, error) {
	var out models.PoolDTO
	pool, err := s.requirePool(ctx, poolID)
	if err != nil {
		return out, err
	}
	if err := s.authorize(principal, "accommodation.pool.read", &pool.OrgID); err != nil {
		return out, err
	}
	return s.enrichPool(ctx, pool)
}

func (s *impl) UpdatePool(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	poolID uuid.UUID,
	req *models.UpdatePoolRequest,
) (models.PoolDTO, error) {
	var out models.PoolDTO
	pool, err := s.requirePool(ctx, poolID)
	if err != nil {
		return out, err
	}
	if err := s.authorize(principal, "accommodation.pool.write", &pool.OrgID); err != nil {
		return out, err
	}
	name := pool.Name
	location := pool.Location
	if req.Name != nil {
		name = *req.Name
	}
	if req.Location != nil {
		location = *req.Location
	}
	err = s.inTx(ctx, func(txs *impl) error {
		row, err := txs.store.GetAccommodationRepo().UpdatePool(ctx, repo.UpdatePoolParams{
			ID:        poolID,
			Name:      name,
			Location:  location,
			UpdatedAt: nowUTC(),
		})
		if err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		out, err = txs.enrichPool(ctx, row)
		return err
	})
	return out, err
}

func (s *impl) DeletePool(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	poolID uuid.UUID,
) error {
	pool, err := s.requirePool(ctx, poolID)
	if err != nil {
		return err
	}
	if err := s.authorize(principal, "accommodation.pool.write", &pool.OrgID); err != nil {
		return err
	}
	count, err := s.store.GetAccommodationRepo().CountRoomsByPoolID(ctx, poolID)
	if err != nil {
		return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if count > 0 {
		return custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage("pool still has rooms"))
	}
	return s.inTx(ctx, func(txs *impl) error {
		if err := txs.store.GetAccommodationRepo().DeletePool(ctx, poolID); err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		return nil
	})
}
