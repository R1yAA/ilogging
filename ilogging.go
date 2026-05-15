package ilogging

import (
	"log"
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

type LoggerConfig struct {
	LogPath    string
	LogFolder  string
	MaxSizeMB  int
	MaxBackups int
	MaxAgeDays int
	Compress   bool
	LogLevel   zapcore.Level
}

var Ilogger *zap.Logger

func GetLogger() *zap.Logger {
	if Ilogger == nil {
		return zap.NewNop()
	}
	return Ilogger
}

func CreateLogger(cfg LoggerConfig) {
	hostName, hostErr := os.Hostname()
	if hostErr != nil {
		log.Fatal("Unable to find host name")
	}

	encoderConfig := zapcore.EncoderConfig{
		TimeKey:        "date",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.CapitalLevelEncoder,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}

	logFolder := cfg.LogPath + cfg.LogFolder
	logFile := logFolder + hostName + "_logstash.log"

	if err := os.MkdirAll(logFolder, os.ModePerm); err != nil {
		log.Fatal("Failed to create log directory", err)
	}

	file, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		log.Fatal("Failed to create log file", err)
	}
	file.Close()

	logger := &lumberjack.Logger{
		Filename:   logFile,
		MaxSize:    cfg.MaxSizeMB,
		MaxBackups: cfg.MaxBackups,
		MaxAge:     cfg.MaxAgeDays,
		Compress:   cfg.Compress,
	}

	core := zapcore.NewCore(
		zapcore.NewJSONEncoder(encoderConfig),
		zapcore.AddSync(logger),
		cfg.LogLevel,
	)

	Ilogger = zap.New(core, zap.AddCaller(), zap.AddStacktrace(zapcore.ErrorLevel))
	Ilogger.Info("App Logger initialization done for", zap.String("hostname", hostName))
}
