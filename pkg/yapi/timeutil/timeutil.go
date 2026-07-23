package timeutil

import "time"

func UnixSeconds(t time.Time) int64 {
	return t.Unix()
}

func NowUnixSeconds() int64 {
	return UnixSeconds(time.Now())
}

func ExpireAfterDays(now time.Time, days int) time.Time {
	return now.Add(time.Duration(days) * 24 * time.Hour)
}
