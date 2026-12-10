package model

import (
	"database/sql/driver"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Duration is a time.Duration that is persisted as a whole number of SECONDS
// in a BIGINT column.
//
// PostgreSQL stored durations as native `interval` values (rendered as
// 'hh:mm:ss' strings); MySQL has no interval type, so the value is stored as
// a BIGINT number of seconds. Value() therefore emits an int64 and Scan()
// accepts an int64, float64, []byte or string containing a number of seconds.
//
// For backwards compatibility Scan() still understands the old PostgreSQL
// 'hh:mm:ss' textual form, so existing rows / queries that still return that
// shape keep working.
type Duration time.Duration

// Value implements driver.Valuer: the duration is stored as whole seconds.
func (d Duration) Value() (driver.Value, error) {
	return int64(time.Duration(d) / time.Second), nil
}

// Scan implements sql.Scanner: accepts a number of seconds (int64, float64,
// []byte or string) or the legacy PostgreSQL 'hh:mm:ss' string form.
func (d *Duration) Scan(value interface{}) error {
	switch v := value.(type) {
	case nil:
		*d = 0
		return nil
	case int64:
		*d = Duration(time.Duration(v) * time.Second)
		return nil
	case float64:
		*d = Duration(time.Duration(v * float64(time.Second)))
		return nil
	case []byte:
		return d.scanString(string(v))
	case string:
		return d.scanString(v)
	default:
		return fmt.Errorf("cannot sql.Scan() Duration from: %#v", v)
	}
}

func (d *Duration) scanString(v string) error {
	v = strings.TrimSpace(v)
	if v == "" {
		*d = 0
		return nil
	}

	if secs, err := strconv.ParseInt(v, 10, 64); err == nil {
		*d = Duration(time.Duration(secs) * time.Second)
		return nil
	}

	if secs, err := strconv.ParseFloat(v, 64); err == nil {
		*d = Duration(time.Duration(secs * float64(time.Second)))
		return nil
	}

	// Legacy PostgreSQL interval format: hh:mm:ss[.fraction]
	legacy := strings.Replace(v, ":", "h", 1)
	legacy = strings.Replace(legacy, ":", "m", 1)
	legacy += "s"

	dur, err := time.ParseDuration(legacy)
	if err != nil {
		return fmt.Errorf("cannot sql.Scan() Duration from: %#v", v)
	}

	*d = Duration(dur)

	return nil
}
