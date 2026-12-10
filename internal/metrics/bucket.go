package metrics

import "fmt"

// BucketDuration represents the duration of bucketing for queue metrics
// ENUM(minute, hour, day)
type BucketDuration string

const (
	BucketDurationMinute BucketDuration = "minute"
	BucketDurationHour   BucketDuration = "hour"
	BucketDurationDay    BucketDuration = "day"
)

// DateFormat returns the MySQL DATE_FORMAT pattern that truncates a timestamp
// to the granularity of the bucket duration.
//
// PostgreSQL used date_trunc('minute'|'hour'|'day', ts); MySQL has no
// date_trunc(), so the equivalent is DATE_FORMAT(ts, <pattern>) which yields
// the same truncated value.
func (d BucketDuration) DateFormat() (string, error) {
	switch d {
	case BucketDurationMinute:
		return "%Y-%m-%d %H:%i:00", nil
	case BucketDurationHour:
		return "%Y-%m-%d %H:00:00", nil
	case BucketDurationDay:
		return "%Y-%m-%d 00:00:00", nil
	default:
		return "", fmt.Errorf("unsupported bucket duration: %s", string(d))
	}
}
