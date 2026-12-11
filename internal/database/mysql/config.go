package mysql

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// Config holds the connection settings for the MySQL/MariaDB database.
type Config struct {
	DSN               string
	Host              string
	User              string
	Port              uint
	Name              string
	ConnectionTimeout uint
	Password          string
	// TLSMode mirrors the semantics of the MySQL client:
	// disabled | preferred | required | verify-ca | verify-identity
	TLSMode string
	// Params are additional DSN key/value pairs, e.g. "parseTime" or "charset"
	Params map[string]string
}

func NewDefaultConfig() Config {
	return Config{
		Host: "localhost",
		User: "root",
		Port: 3306,
		Name: "dhtcrawler",
	}
}

// CreateDSN builds a go-sql-driver/mysql DSN string.
func (c *Config) CreateDSN() string {
	if c.DSN != "" {
		return c.DSN
	}

	params := map[string]string{}

	setIfNotEmpty(params, "charset", "utf8mb4")
	// timestamps are stored as DATETIME(6); always read them back as time.Time
	setIfNotEmpty(params, "parseTime", "true")
	setIfNotEmpty(params, "loc", "UTC")
	setIfPositive(params, "timeout", c.ConnectionTimeout)
	setIfNotEmpty(params, "tls", c.tlsParam())

	for k, v := range c.Params {
		params[k] = v
	}

	return fmt.Sprintf(
		"%s:%s@tcp(%s:%d)/%s?%s",
		c.User,
		c.Password,
		c.Host,
		c.Port,
		c.Name,
		c.encodeParams(params),
	)
}

func (c *Config) tlsParam() string {
	switch strings.ToLower(c.TLSMode) {
	case "", "disabled":
		return ""
	case "preferred":
		return "preferred"
	case "required":
		return "true"
	case "verify-ca":
		return "skip-verify"
	case "verify-identity":
		return "true"
	default:
		return strings.ToLower(c.TLSMode)
	}
}

func (*Config) encodeParams(params map[string]string) string {
	if len(params) == 0 {
		return ""
	}

	keys := make([]string, 0, len(params))

	for k := range params {
		keys = append(keys, k)
	}

	// stable ordering keeps the DSN deterministic
	sortStrings(keys)

	parts := make([]string, 0, len(keys))

	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s=%s", k, url.QueryEscape(params[k])))
	}

	return strings.Join(parts, "&")
}

func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j] < s[j-1]; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}

func setIfNotEmpty(m map[string]string, key string, val interface{}) {
	strVal := fmt.Sprintf("%v", val)
	if strVal != "" {
		m[key] = strVal
	}
}

func setIfPositive(m map[string]string, key string, val uint) {
	if val > 0 {
		m[key] = strconv.FormatUint(uint64(val), 10) + "s"
	}
}
