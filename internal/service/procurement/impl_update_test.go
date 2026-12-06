package procurement

import (
	"testing"

	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
)

func TestMayChangeChargedDesk(t *testing.T) {
	if mayChangeChargedDesk(authmodels.AuthenticatedPrincipal{}) {
		t.Fatal("a desk member cannot change the charged desk")
	}
	if !mayChangeChargedDesk(authmodels.AuthenticatedPrincipal{IsGeneralAdmin: true}) {
		t.Fatal("a general admin can change the charged desk")
	}
	if !mayChangeChargedDesk(authmodels.AuthenticatedPrincipal{IsPlatformAdministrator: true}) {
		t.Fatal("a platform admin can change the charged desk")
	}
}
