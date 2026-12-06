// This package setups up a single-store from which all the data repositories
// are to be initialized in-situ and used. Everything relies on pointers so the
// memory allocation is fairly low.
package datarepo

import (
	accommodation "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/accommodation"
	aiactionrepo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/aiaction"
	apprelease "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/apprelease"
	approvalrepo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/approval"
	auth "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/auth"
	devutil "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/devutil"
	eventrepo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/event"
	"github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/perms"
	posterrepo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/poster"
	procurementrepo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/procurement"
	registrationrepo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/registration"
	staffrepo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/staff"
	staffallotment "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/staffallotment"
	statusupdate "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/statusupdate"
	transport "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/transport"
	user "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/user"
	venue "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/venue"
)

func (s *DataStore) GetStatusRepo() devutil.DataRepo {
	return devutil.NewRepo(s.dbtx(), s.kv, s.amqp, s.rustfs, s.log)
}

func (s *DataStore) GetUserRepo() user.DataRepo {
	return user.NewRepo(s.dbtx(), s.kv, s.log)
}

func (s *DataStore) GetAuthRepo() auth.DataRepo {
	return auth.NewRepo(s.dbtx(), s.log)
}

func (s *DataStore) GetPermsRepo() perms.DataRepo {
	return perms.NewRepo(s.dbtx(), s.log)
}

func (s *DataStore) GetVenueRepo() venue.DataRepo {
	return venue.NewRepo(s.dbtx(), s.log)
}

func (s *DataStore) GetStaffAllotmentRepo() staffallotment.DataRepo {
	return staffallotment.NewRepo(s.dbtx(), s.log)
}

func (s *DataStore) GetStatusUpdateRepo() statusupdate.DataRepo {
	return statusupdate.NewRepo(s.dbtx(), s.log)
}

func (s *DataStore) GetTransportRepo() transport.DataRepo {
	return transport.NewRepo(s.dbtx(), s.log)
}

func (s *DataStore) GetAccommodationRepo() accommodation.DataRepo {
	return accommodation.NewRepo(s.dbtx(), s.log)
}

func (s *DataStore) GetEventRepo() eventrepo.DataRepo {
	return eventrepo.NewRepo(s.dbtx(), s.log)
}

func (s *DataStore) GetStaffRepo() staffrepo.DataRepo {
	return staffrepo.NewRepo(s.dbtx(), s.log)
}

func (s *DataStore) GetPosterRepo() posterrepo.DataRepo {
	return posterrepo.NewRepo(s.dbtx(), s.rustfs, s.log)
}

func (s *DataStore) GetApprovalRepo() approvalrepo.DataRepo {
	return approvalrepo.NewRepo(s.dbtx(), s.log)
}

func (s *DataStore) GetProcurementRepo() procurementrepo.DataRepo {
	return procurementrepo.NewRepo(s.dbtx(), s.rustfs, s.log)
}

func (s *DataStore) GetAppReleaseRepo() apprelease.DataRepo {
	return apprelease.NewRepo(s.dbtx(), s.log)
}

func (s *DataStore) GetRegistrationRepo() registrationrepo.DataRepo {
	return registrationrepo.NewRepo(s.dbtx(), s.log)
}

func (s *DataStore) GetAIActionRepo() aiactionrepo.DataRepo {
	return aiactionrepo.NewRepo(s.dbtx(), s.rustfs, s.log)
}
