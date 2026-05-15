package logstash

import (
	"time"

	fields "github.com/R1yAA/ilogging/constants"
	"github.com/gin-gonic/gin"
)

type timingEntry struct {
	Method    string `json:"method"`
	StartTime string `json:"startTime"`
	EndTime   string `json:"endTime"`
	TimeTaken int64  `json:"timeTaken_ms"`
}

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

		val, exists := ctx.Get(fields.LOGSTASH_DATA)
		if !exists {
			return
		}
		logstashData, ok := val.(LogstashData)
		if !ok {
			return
		}

		existing, _ := logstashData[fields.TIMINGS].([]timingEntry)
		logstashData[fields.TIMINGS] = append(existing, entry)
	}
}
