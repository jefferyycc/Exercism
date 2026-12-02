package meetup

import "time"

// Define the WeekSchedule type here.
type WeekSchedule int

const (
	First WeekSchedule = iota + 1
	Second
	Third
	Fourth
	Teenth
	Last
)

func Day(wSched WeekSchedule, wDay time.Weekday, month time.Month, year int) int {
	daysInMonth := time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
	occurence := 0
	lastMatch := 0

	for day := 1; day <= daysInMonth; day++ {
		date := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
		if date.Weekday() != wDay {
			continue
		}
		occurence++
		lastMatch = day

		if wSched >= First && wSched <= Fourth && occurence == int(wSched){
			return day
		}
		if wSched == Teenth && day >= 13 && day <= 19 {
			return day
		}
	}
	if wSched == Last {
		return lastMatch
	}
	return 0
}
