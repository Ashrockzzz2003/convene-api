package registry

import (
	"context"
	"sync"
)

var (
	instance *Registry
	once     sync.Once
)

type Registry struct {
	mu       sync.RWMutex
	checkers map[Subsystem]Checker
}

func GetRegistry() *Registry {
	once.Do(func() {
		instance = &Registry{
			checkers: make(map[Subsystem]Checker),
		}
	})
	return instance
}

func (r *Registry) Register(name Subsystem, checker Checker) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.checkers[name] = checker
}

func (r *Registry) GetStatus(ctx context.Context, name Subsystem) (bool, error) {
	r.mu.RLock()
	checker, exists := r.checkers[name]
	r.mu.RUnlock()

	if !exists {
		return false, ErrSubsystemNotFound
	}
	return checker.CheckStatus(ctx)
}
