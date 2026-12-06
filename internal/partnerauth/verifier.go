package partnerauth

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"strings"
	"sync"
	"time"
)

// Verifier holds the digests of the accepted partner API keys. Only digests are
// retained so a heap dump or log line never exposes a usable key.
type Verifier struct {
	digests [][32]byte
	holdTTL time.Duration
}

func NewVerifier(cfg Config) *Verifier {
	v := &Verifier{holdTTL: cfg.HoldTTL()}
	for _, key := range cfg.AccommodationAPIKeys {
		key = strings.TrimSpace(key)
		if key == "" {
			continue
		}
		v.digests = append(v.digests, sha256.Sum256([]byte(key)))
	}
	return v
}

// Configured reports whether at least one key is accepted. Routes guarded by
// the verifier must fail closed when this is false.
func (v *Verifier) Configured() bool {
	return v != nil && len(v.digests) > 0
}

func (v *Verifier) HoldTTL() time.Duration {
	if v == nil || v.holdTTL <= 0 {
		return Config{}.HoldTTL()
	}
	return v.holdTTL
}

// Verify checks a presented key against every configured key in constant time
// per candidate. The returned fingerprint (first 8 hex chars of the digest) is
// safe to log and lets operators tell which key a partner used.
func (v *Verifier) Verify(presented string) (fingerprint string, ok bool) {
	if !v.Configured() {
		return "", false
	}
	presented = strings.TrimSpace(presented)
	if presented == "" {
		return "", false
	}
	sum := sha256.Sum256([]byte(presented))
	matched := false
	for i := range v.digests {
		if subtle.ConstantTimeCompare(sum[:], v.digests[i][:]) == 1 {
			matched = true
		}
	}
	if !matched {
		return "", false
	}
	return hex.EncodeToString(sum[:4]), true
}

var (
	globalMu sync.RWMutex
	global   *Verifier
)

// SetGlobal stores the process-wide partner verifier (built once at API startup).
func SetGlobal(v *Verifier) {
	globalMu.Lock()
	defer globalMu.Unlock()
	global = v
}

// Global returns the process-wide partner verifier, or nil if not configured.
func Global() *Verifier {
	globalMu.RLock()
	defer globalMu.RUnlock()
	return global
}
