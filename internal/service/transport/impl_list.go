package transport

import (
	"context"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/transport"
)

func (s *impl) List(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	query models.ListTransportQuery,
) (models.ListTransportRequestsResponse, error) {
	resp := models.ListTransportRequestsResponse{Requests: []models.TransportRequestDTO{}}
	orgID, err := s.transportOrgID(ctx)
	if err != nil {
		return resp, err
	}
	if query.OrgID != nil {
		orgID = *query.OrgID
	}
	if err := s.authorize(principal, "transport.read", &orgID); err != nil {
		return resp, err
	}
	var status *string
	if query.Status != "" {
		status = &query.Status
	}
	rows, err := s.store.GetTransportRepo().ListRequestsByOrgID(ctx, orgID, status)
	if err != nil {
		return resp, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	out := make([]models.TransportRequestDTO, 0, len(rows))
	for i := range rows {
		dto, err := s.enrich(ctx, &rows[i])
		if err != nil {
			return resp, err
		}
		out = append(out, dto)
	}
	resp.Requests = out
	return resp, nil
}
