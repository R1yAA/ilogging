package dto

import (
	"time"

	"github.com/R1yAA/ilogging/constants"
	"github.com/gin-gonic/gin"
)

const timingsKey = "timings"

type timingEntry struct {
	Method    string `json:"method"`
	StartTime string `json:"startTime"`
	EndTime   string `json:"endTime"`
	TimeTaken int64  `json:"timeTaken_ms"`
}

// TraceFunc records the execution time of the calling function and appends it
// to the logstash timings slice in the gin context. Designed for use with defer:
//
//	defer dto.TraceFunc(ctx, "MyFunction")()
func TraceFunc(ctx *gin.Context, method string) func() {
	start := time.Now()
	return func() {
		end := time.Now()
		entry := timingEntry{
			Method:    method,
			StartTime: start.Format(time.RFC3339Nano),
			EndTime:   end.Format(time.RFC3339Nano),
			TimeTaken: end.Sub(start).Milliseconds(),
		}

		val, exists := ctx.Get(constants.LOGSTASH_DATA)
		if !exists {
			return
		}
		logstashData, ok := val.(LogstashData)
		if !ok {
			return
		}

		existing, _ := logstashData[timingsKey].([]timingEntry)
		logstashData[timingsKey] = append(existing, entry)
	}
}
