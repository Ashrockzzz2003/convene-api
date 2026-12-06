package partnerauth

import "time"

const DefaultHoldTTLMinutes = 24 * 60

// Config is the [partner] section of the API config. Keys are opaque shared
// secrets handed to trusted partner backends (e.g. the ACM registration app);
// more than one key may be active at once so a key can be rotated without
// downtime.
type Config struct {
	AccommodationAPIKeys        []string `koanf:"accommodation_api_keys"`
	AccommodationHoldTTLMinutes int      `koanf:"accommodation_hold_ttl_minutes"`
}

func (c Config) HoldTTL() time.Duration {
	minutes := c.AccommodationHoldTTLMinutes
	if minutes <= 0 {
		minutes = DefaultHoldTTLMinutes
	}
	return time.Duration(minutes) * time.Minute
}
