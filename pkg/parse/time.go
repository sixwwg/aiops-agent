package parse

import "time"

func ParseTimestampToTime(timestamp int64) time.Time {
	return time.Unix(timestamp, 0).Local()
}
