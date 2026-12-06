package auth

import (
	"context"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
)

func (s *impl) Logout(ctx context.Context, req *models.LogoutRequest) (models.LogoutResponse, error) {
	var (
		resp models.LogoutResponse
	)

	return resp, nil
}
