package utils

import "time"

func CalculateTimeTaken(start time.Time) int64 {
	return time.Since(start).Nanoseconds()
}
