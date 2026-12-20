package period

import (
	"log"
	"time"

	"jomnay-api/pkg/utils"
)

// Location returns the app's time zone (TIME_ZONE, default Asia/Phnom_Penh).
func Location() *time.Location {
	loc, err := time.LoadLocation(utils.GetEnv("TIME_ZONE", "Asia/Phnom_Penh"))
	if err != nil {
		log.Fatalf("load time zone: %v", err)
	}
	return loc
}

// MonthRange returns [first moment of the month, first moment of the next month) in loc.
// An empty month means the current month.
func MonthRange(month string, loc *time.Location) (time.Time, time.Time, error) {
	var start time.Time
	if month == "" {
		now := time.Now().In(loc)
		start = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, loc)
	} else {
		t, err := time.ParseInLocation("2006-01", month, loc)
		if err != nil {
			return time.Time{}, time.Time{}, err
		}
		start = t
	}
	return start, start.AddDate(0, 1, 0), nil
}
