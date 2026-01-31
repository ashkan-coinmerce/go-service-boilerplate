package logger

import (
	"strings"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func New(level string, env string) (*zap.Logger, error) {
	lvl := zapcore.InfoLevel
	_ = lvl.Set(strings.ToLower(level))

	cfg := zap.NewProductionConfig()
	if strings.ToLower(env) == "dev" {
		cfg = zap.NewDevelopmentConfig()
	}

	cfg.Level = zap.NewAtomicLevelAt(lvl)
	return cfg.Build()
}
