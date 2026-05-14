package logstash

import (
	"time"

	ilogging "github.com/R1yAA/ilogging"
	fields "github.com/R1yAA/ilogging/constants"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type LogstashData map[string]interface{}

func UpdateLogstashData(ctx *gin.Context, key string, value interface{}) {
	val, ok := ctx.Get(fields.LOGSTASH_DATA)
	logstashData, _ := val.(LogstashData)

	if !ok {
		logstashData = make(LogstashData)
		val, _ := ctx.Get(fields.TRACE_ID)
		logstashData[fields.TRACE_ID] = val.(string)
		ctx.Set(fields.LOGSTASH_DATA, logstashData)
	}

	logstashData[key] = value
}

func AppendLogstashToLogFile(logstashData LogstashData) {
	logstashData[fields.END_TIME] = time.Now()

	if len(logstashData) == 0 {
		return
	}

	startTime, ok := logstashData[fields.START_TIME].(time.Time)
	if ok {
		logstashData[fields.TIME_TAKEN] = time.Since(startTime).Milliseconds()
	}

	if ilogging.Ilogger == nil {
		return
	}

	if logstashData[fields.ERROR_MESSAGE] != nil {
		ilogging.Ilogger.Error("logstash", zap.Any("data", logstashData))
	} else {
		ilogging.Ilogger.Info("logstash", zap.Any("data", logstashData))
	}
}
