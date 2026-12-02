package swiftscheduling

import (
	"strconv"
	"strings"
	"time"
)

const dateLayout = "2006-01-02T15:04:05"

func DeliveryDate(start, delivery string) string {
	startTime, err := time.Parse(dateLayout, start)
	if err != nil {
		panic(err)
	}

	var deliveryTime time.Time
	switch delivery {
	case "NOW":
		deliveryTime = startTime.Add(2 * time.Hour)
	case "ASAP":
		date, hour := startTime, 17
		if startTime.Hour() >= 13 {
			date = date.AddDate(0, 0, 1)
			hour = 13
		}
		deliveryTime = at(date, hour)
	case "EOW":
		hour := 17
		targetWeekday := time.Friday
		if startTime.Weekday() == time.Thursday || startTime.Weekday() == time.Friday {
			targetWeekday = time.Sunday
			hour = 20
		}
		days := (int(targetWeekday) - int(startTime.Weekday()) + 7) % 7
		deliveryTime = at(startTime.AddDate(0, 0, days), hour)
	default:
		switch {
		case strings.HasSuffix(delivery, "M"):
			month, err := strconv.Atoi(strings.TrimSuffix(delivery, "M"))
			if err != nil || month < 1 || month > 12 {
				panic("invalid month delivery description: " + delivery)
			}
			deliveryTime = monthDeliveryDate(startTime, time.Month(month))
		case strings.HasPrefix(delivery, "Q"):
			quarter, err := strconv.Atoi(strings.TrimPrefix(delivery, "Q"))
			if err != nil || quarter < 1 || quarter > 4 {
				panic("invalid quarter delivery description: " + delivery)
			}
			deliveryTime = quarterDeliveryDate(startTime, quarter)
		default:
			panic("invalid delivery description: " + delivery)
		}
	}
	return deliveryTime.Format(dateLayout)
}

func quarterDeliveryDate(start time.Time, quarter int) time.Time {
	year := start.Year()
	currentQuarter := int((start.Month()-1)/3) + 1
	if currentQuarter > quarter {
		year++
	}

	date := time.Date(year, time.Month(quarter*3+1), 0, 8, 0, 0, 0, start.Location())
	for date.Weekday() == time.Saturday || date.Weekday() == time.Sunday {
		date = date.AddDate(0, 0, -1)
	}
	return date
}

func monthDeliveryDate(start time.Time, month time.Month) time.Time {
	year := start.Year()
	if start.Month() >= month {
		year++
	}

	date := time.Date(year, month, 1, 8, 0, 0, 0, start.Location())
	for date.Weekday() == time.Saturday || date.Weekday() == time.Sunday {
		date = date.AddDate(0, 0, 1)
	}
	return date
}

func at(date time.Time, hour int) time.Time {
	return time.Date(date.Year(), date.Month(), date.Day(), hour, 0, 0, 0, date.Location())
}
