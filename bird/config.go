package bird

// Birdwatcher Birdc Configuration

import "fmt"

type StatusConfig struct {
	ReconfigTimestampSource string `toml:"reconfig_timestamp_source"`
	ReconfigTimestampMatch  string `toml:"reconfig_timestamp_match"`

	FilterFields []string `toml:"filter_fields"`
}

type BirdConfig struct {
	Listen         string
	ConfigFilename string `toml:"config"`
	BirdCmd        string `toml:"birdc"`
	CacheTtl       int    `toml:"ttl"`
	Dualstack      bool   `toml:"dualstack"`
}

type ParserConfig struct {
	FilterFields []string `toml:"filter_fields"`
}

type RateLimitConfig struct {
	Reqs    int
	Max     int `toml:"requests_per_second"`
	Enabled bool

	// DeprecatedMax is the old name of Max, which has always
	// been applied per second.
	DeprecatedMax int `toml:"requests_per_minute"`
}

// ApplyDeprecatedMax sets Max from requests_per_minute when
// requests_per_second is not set. A key set to 0 counts as not
// set. It returns a warning for the log whenever
// requests_per_minute is set, and "" otherwise.
func (c *RateLimitConfig) ApplyDeprecatedMax() string {
	if c.DeprecatedMax == 0 {
		return ""
	}
	if c.Max != 0 {
		return fmt.Sprintf(
			"ratelimit: ignoring requests_per_minute = %d, as requests_per_second = %d is set",
			c.DeprecatedMax, c.Max)
	}
	c.Max = c.DeprecatedMax
	return fmt.Sprintf(
		"ratelimit: requests_per_minute = %d is applied per second; rename it to requests_per_second",
		c.DeprecatedMax)
}

type CacheConfig struct {
	UseRedis      bool   `toml:"use_redis"`
	RedisServer   string `toml:"redis_server"`
	RedisPassword string `toml:"redis_password"`
	RedisDb       int    `toml:"redis_db"`

	MaxKeys int `toml:"max_keys"`
}
