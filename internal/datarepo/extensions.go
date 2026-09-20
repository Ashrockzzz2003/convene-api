// This package setups up a single-store from which all the data repositories
// are to be initialized in-situ and used. Everything relies on pointers so the
// memory allocation is fairly low.
package datarepo

import (
	auth "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/auth"
	devutil "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/devutil"
	"github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/perms"
	staffallotment "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/staffallotment"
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
