// This package setups up a single-store from which all the data repositories
// are to be initialized in-situ and used. Everything relies on pointers so the
// memory allocation is fairly low.
package datarepo

import (
	auth "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/auth"
	devutil "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/devutil"
	user "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/user"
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
