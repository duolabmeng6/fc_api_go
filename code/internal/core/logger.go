package core

import (
	"os"
	"path/filepath"
	"sync"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var loggerNames = []string{"app", "api", "error", "file", "health"}

var (
	loggerMu sync.RWMutex
	loggers  = map[string]*StructuredLogger{}
)

type StructuredLogger struct {
	name   string
	logger *zap.Logger
}

func SetupLogger(baseDir string, isFC bool) error {
	loggerMu.Lock()
	defer loggerMu.Unlock()

	loggers = map[string]*StructuredLogger{}

	var base *zap.Logger
	var err error
	if isTestLoggingDisabled() {
		base = zap.NewNop()
	} else {
		base, err = createZapLogger(baseDir, isFC)
		if err != nil {
			return err
		}
	}

	for _, name := range loggerNames {
		loggers[name] = &StructuredLogger{name: name, logger: base.Named(name)}
	}
	return nil
}

func GetLogger(name string) *StructuredLogger {
	if name == "" {
		name = "app"
	}

	loggerMu.RLock()
	existing := loggers[name]
	loggerMu.RUnlock()
	if existing != nil {
		return existing
	}

	loggerMu.Lock()
	defer loggerMu.Unlock()
	if existing = loggers[name]; existing != nil {
		return existing
	}
	logger := &StructuredLogger{name: name, logger: zap.NewExample().Named(name)}
	loggers[name] = logger
	return logger
}

func (l *StructuredLogger) Info(msg string, fields map[string]any) {
	l.logger.Info(msg, toZapFields(fields)...)
}

func (l *StructuredLogger) Warn(msg string, fields map[string]any) {
	l.logger.Warn(msg, toZapFields(fields)...)
}

func (l *StructuredLogger) Error(msg string, fields map[string]any) {
	l.logger.Error(msg, toZapFields(fields)...)
}

func (l *StructuredLogger) Debug(msg string, fields map[string]any) {
	l.logger.Debug(msg, toZapFields(fields)...)
}

func toZapFields(fields map[string]any) []zap.Field {
	cleaned := CleanLogObject(fields)
	zapFields := make([]zap.Field, 0, len(cleaned))
	for key, value := range cleaned {
		zapFields = append(zapFields, zap.Any(key, value))
	}
	return zapFields
}

func createZapLogger(baseDir string, isFC bool) (*zap.Logger, error) {
	encoderConfig := zapcore.EncoderConfig{
		TimeKey:        "timestamp",
		LevelKey:       "level",
		NameKey:        "logger",
		MessageKey:     "message",
		EncodeLevel:    zapcore.LowercaseLevelEncoder,
		EncodeTime:     beijingTimeEncoder,
		EncodeDuration: zapcore.MillisDurationEncoder,
	}
	encoder := zapcore.NewJSONEncoder(encoderConfig)
	stdoutCore := zapcore.NewCore(encoder, zapcore.AddSync(os.Stdout), zapcore.DebugLevel)

	if isFC {
		return zap.New(stdoutCore), nil
	}

	logDir := filepath.Join(baseDir, "logs")
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		return nil, err
	}

	date := Now("YYYY-MM-DD")
	logFile, err := os.OpenFile(filepath.Join(logDir, date+".log"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, err
	}
	errorFile, err := os.OpenFile(filepath.Join(logDir, "error-"+date+".log"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		_ = logFile.Close()
		return nil, err
	}

	infoCore := zapcore.NewCore(encoder, zapcore.AddSync(logFile), zap.LevelEnablerFunc(func(level zapcore.Level) bool {
		return level >= zapcore.InfoLevel
	}))
	errorCore := zapcore.NewCore(encoder, zapcore.AddSync(errorFile), zap.LevelEnablerFunc(func(level zapcore.Level) bool {
		return level >= zapcore.ErrorLevel
	}))

	return zap.New(zapcore.NewTee(stdoutCore, infoCore, errorCore)), nil
}

func beijingTimeEncoder(t time.Time, enc zapcore.PrimitiveArrayEncoder) {
	loc, err := time.LoadLocation(beijingTimeZone)
	if err != nil {
		loc = time.FixedZone("CST", 8*60*60)
	}
	enc.AppendString(t.In(loc).Format("2006-01-02 15:04:05"))
}

func isTestLoggingDisabled() bool {
	return os.Getenv("APP_ENV") == "test" || os.Getenv("ENV") == "test"
}
