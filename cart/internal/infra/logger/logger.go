package logger

import (
	"context"
	"os"
	"strings"
	"sync/atomic"
	"time"

	"github.com/google/uuid"

	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var (
	lg atomic.Value
)

func init() {
	lg.Store(zap.NewNop().Sugar())
}

func ensure() *zap.SugaredLogger {
	return lg.Load().(*zap.SugaredLogger)
}

func Init(service string, level string) (func() error, error) {
	var atomicLevel zap.AtomicLevel
	switch strings.ToLower(level) {
	case "debug":
		atomicLevel = zap.NewAtomicLevelAt(zap.DebugLevel)
	case "warn":
		atomicLevel = zap.NewAtomicLevelAt(zap.WarnLevel)
	case "error":
		atomicLevel = zap.NewAtomicLevelAt(zap.ErrorLevel)
	default:
		atomicLevel = zap.NewAtomicLevelAt(zap.InfoLevel)
	}

	// my NewProductionConfig()
	encCfg := zapcore.EncoderConfig{
		TimeKey:        "ts",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		MessageKey:     "msg",
		StacktraceKey:  "stack",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.LowercaseLevelEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
		EncodeDuration: zapcore.MillisDurationEncoder,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
	}
	encoder := zapcore.NewJSONEncoder(encCfg)

	ws := zapcore.Lock(os.Stdout)

	core := zapcore.NewCore(encoder, ws, atomicLevel)

	sampling := &zap.SamplingConfig{
		Initial:    100,
		Thereafter: 100,
	}
	core = zapcore.NewSamplerWithOptions(core, time.Second, sampling.Initial, sampling.Thereafter)

	zl := zap.New(core,
		zap.AddCaller(),
		zap.AddCallerSkip(1),
		zap.AddStacktrace(zap.ErrorLevel),
	).With(
		zap.String("service", service),
	)

	lg.Store(zl.Sugar())
	return zl.Sync, nil
}

type ctxKey string

const CtxKeyRequestID ctxKey = "req_id"

func RequestIDFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	v := ctx.Value(CtxKeyRequestID)
	s, ok := v.(string)
	if !ok || s == "" {
		return ""
	}
	return s
}

func withRequestID(ctx context.Context, reqID string) context.Context {
	if reqID == "" {
		return ctx
	}
	return context.WithValue(ctx, CtxKeyRequestID, reqID)
}

func fieldsFromCtx(ctx context.Context) []interface{} {
	if ctx == nil {
		return nil
	}
	fields := make([]interface{}, 0, 6)

	reqID, ok := ctx.Value(CtxKeyRequestID).(string)
	if !ok || reqID == "" {
		reqID = uuid.NewString()
		ctx = withRequestID(ctx, reqID)
	}
	fields = append(fields, string(CtxKeyRequestID), reqID)
	if sc := trace.SpanContextFromContext(ctx); sc.IsValid() {
		fields = append(fields,
			"trace_id", sc.TraceID().String(),
			"span_id", sc.SpanID().String(),
		)
	}
	return fields
}

func withCtx(ctx context.Context) *zap.SugaredLogger {
	l := ensure()
	f := fieldsFromCtx(ctx)
	if len(f) == 0 {
		return l
	}
	return l.With(f...)
}

func Debugw(msg string, kv ...interface{}) { ensure().Debugw(msg, kv...) }
func Infow(msg string, kv ...interface{})  { ensure().Infow(msg, kv...) }
func Warnw(msg string, kv ...interface{})  { ensure().Warnw(msg, kv...) }
func Errorw(msg string, kv ...interface{}) { ensure().Errorw(msg, kv...) }
func Fatalw(msg string, kv ...interface{}) { ensure().Fatalw(msg, kv...) }

func DebugwCtx(ctx context.Context, msg string, kv ...interface{}) { withCtx(ctx).Debugw(msg, kv...) }
func InfowCtx(ctx context.Context, msg string, kv ...interface{})  { withCtx(ctx).Infow(msg, kv...) }
func WarnwCtx(ctx context.Context, msg string, kv ...interface{})  { withCtx(ctx).Warnw(msg, kv...) }
func ErrorwCtx(ctx context.Context, msg string, kv ...interface{}) { withCtx(ctx).Errorw(msg, kv...) }
func FatalwCtx(ctx context.Context, msg string, kv ...interface{}) { withCtx(ctx).Fatalw(msg, kv...) }
