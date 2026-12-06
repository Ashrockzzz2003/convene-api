package acl

import "sync"

var (
	globalMu sync.RWMutex
	global   *Catalog
)

// SetGlobal stores the process-wide ACL catalog (loaded once at API startup).
func SetGlobal(c *Catalog) {
	globalMu.Lock()
	defer globalMu.Unlock()
	global = c
}

// Global returns the process-wide ACL catalog, or nil if not loaded.
func Global() *Catalog {
	globalMu.RLock()
	defer globalMu.RUnlock()
	return global
}
