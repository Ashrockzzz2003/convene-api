package aiaction

import (
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/datarepo"
	aiactionrepo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/aiaction"
	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/IAmRiteshKoushik/convene-platform/internal/mcp"
	"github.com/IAmRiteshKoushik/convene-platform/internal/service/auth"
)

type impl struct {
	store *datarepo.DataStore
	repo  aiactionrepo.DataRepo
	log   *logger.Logger
	auth  auth.Service
	exec  ExecutorFunc
	tools []mcp.Tool
	now   func() time.Time
}

func NewService(store *datarepo.DataStore, log *logger.Logger) Service {
	return &impl{
		store: store,
		log:   log.Named(literals.ServiceAIAction),
		auth:  auth.NewService(store, log),
		now:   func() time.Time { return time.Now().UTC() },
	}
}

// NewServiceForTest creates an aiaction service with injectable repo, executor,
// tool catalog, and clock for unit testing.
func NewServiceForTest(
	repo aiactionrepo.DataRepo,
	exec ExecutorFunc,
	tools []mcp.Tool,
	now func() time.Time,
	log *logger.Logger,
) Service {
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	return &impl{
		repo:  repo,
		log:   log,
		exec:  exec,
		tools: tools,
		now:   now,
	}
}

func (s *impl) Stop() error {
	if s.auth != nil {
		return s.auth.Stop()
	}
	return nil
}

func (s *impl) AuthService() auth.Service {
	return s.auth
}

func (s *impl) getRepo() aiactionrepo.DataRepo {
	if s.repo != nil {
		return s.repo
	}
	return s.store.GetAIActionRepo()
}

func (s *impl) getExecutor() ExecutorFunc {
	if s.exec != nil {
		return s.exec
	}
	return getGlobalExecutor()
}
