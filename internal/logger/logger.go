package logger

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type Logger struct {
	*zap.Logger
}

func New(levelStr string) *Logger {
	config := zap.NewDevelopmentConfig()

	level := zapcore.InfoLevel
	switch levelStr {
	case "debug":
		level = zapcore.DebugLevel
	case "info":
		level = zapcore.InfoLevel
	case "warn":
		level = zapcore.WarnLevel
	case "error":
		level = zapcore.ErrorLevel
	}

	config.Level = zap.NewAtomicLevel()
	config.Level.SetLevel(level)

	l, err := config.Build()
	if err != nil {
		panic("logger init failed: " + err.Error())
	}

	return &Logger{Logger: l}
}

func (l *Logger) WithContext(fields ...zap.Field) *Logger {
	return &Logger{Logger: l.Logger.With(fields...)}
}

func (l *Logger) Sugar() *zap.SugaredLogger {
	return l.Logger.Sugar()
}
