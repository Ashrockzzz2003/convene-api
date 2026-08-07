// This package setups up a single-store from which all the data repositories
// are to be initialized in-situ and used. Everything relies on pointers so the
// memory allocation is fairly low.
package datarepo

import (
	statusrepo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/status"
	userrepo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/user"
)

func (s *DataStore) GetStatusRepo() statusrepo.DataRepo {
	return statusrepo.NewRepo(s.db, s.kv, s.log)
}

func (s *DataStore) GetUserRepo() userrepo.DataRepo {
	return userrepo.NewRepo(s.db, s.kv, s.log)
}
