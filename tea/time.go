package tea

import "time"

func Now() time.Time {
	return time.Now()
}

// StartOfDay 当前时区的00:00:00
func StartOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}
