package userrepo

import (
	"github.com/IAmRiteshKoushik/convene-platform/internal/infra/db"
	"github.com/IAmRiteshKoushik/convene-platform/internal/infra/kv"
	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
)

type repoImpl struct {
	db  *db.Client
	kv  *kv.Client
	log *logger.Logger
}

func NewRepo(db *db.Client, kv *kv.Client, log *logger.Logger) DataRepo {
	return &repoImpl{
		db:  db,
		kv:  kv,
		log: log.Named(literals.RepoAuth),
	}
}
