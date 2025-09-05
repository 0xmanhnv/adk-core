package logger

import (
    "fmt"
    "os"
    "path/filepath"
    "time"

    "go.uber.org/zap"
    "go.uber.org/zap/zapcore"
)

var Logger *zap.Logger

func init() {
    var cfg zap.Config
    if os.Getenv("ADK_DEBUG") == "1" { cfg = zap.NewDevelopmentConfig() } else { cfg = zap.NewProductionConfig() }
    if lvlStr := os.Getenv("ADK_LOG_LEVEL"); lvlStr != "" { var lvl zapcore.Level; if err := lvl.Set(lvlStr); err == nil { cfg.Level = zap.NewAtomicLevelAt(lvl) } }
    if path := os.Getenv("ADK_LOG_FILE"); path != "" {
        if dir := filepath.Dir(path); dir != "." && dir != "" { _ = os.MkdirAll(dir, 0755) }
        encCfg := zap.NewProductionEncoderConfig(); encCfg.EncodeTime = zapcore.ISO8601TimeEncoder
        encoder := zapcore.NewJSONEncoder(encCfg)
        if f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644); err == nil { Logger = zap.New(zapcore.NewCore(encoder, zapcore.AddSync(f), cfg.Level), zap.AddCaller()); return }
        fmt.Fprintf(os.Stderr, "[logger] failed to open %s; fallback stdout\n", path)
    }
    var err error; Logger, err = cfg.Build(); if err != nil { panic(err) }
}

func LogFlag(roundID, teamID, svc, mutator, flagHash string, duration time.Duration) {
    Logger.Info("flag_detected", zap.String("round", roundID), zap.String("team", teamID), zap.String("service", svc), zap.String("mutator", mutator), zap.String("flag_hash", flagHash), zap.Duration("time_to_flag", duration))
}
func LogError(component, operation string, err error, fields ...zap.Field) { all := append([]zap.Field{ zap.String("component", component), zap.String("operation", operation), zap.Error(err) }, fields...); Logger.Error("operation_failed", all...) }
func LogAttempt(roundID, teamID, svc, mutator string, status int, success bool) { Logger.Info("attack_attempt", zap.String("round", roundID), zap.String("team", teamID), zap.String("service", svc), zap.String("mutator", mutator), zap.Int("status", status), zap.Bool("success", success)) }
func LogWorkerActivity(worker, hostname string) { Logger.Debug("worker_activity", zap.String("worker", worker), zap.String("hostname", hostname), zap.Time("timestamp", time.Now())) }


