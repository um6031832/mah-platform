package logger

import (
    "context"
    "io"
    "log/slog"
    "os"
    "runtime"
    
    "github.com/gin-gonic/gin"
    "gopkg.in/natefinch/lumberjack.v2"
    "math-platform/internal/config"
)

var Log *slog.Logger

type LevelFilterHandler struct {
    infoWriter  io.Writer
    warnWriter  io.Writer
    errorWriter io.Writer
}

func (h *LevelFilterHandler) Enabled(ctx context.Context, level slog.Level) bool {
    return true
}

func (h *LevelFilterHandler) Handle(ctx context.Context, r slog.Record) error {
    // Автоматически добавляем функцию
    if pc, _, _, ok := runtime.Caller(5); ok {
        fn := runtime.FuncForPC(pc)
        if fn != nil {
            r.AddAttrs(slog.String("func_name", fn.Name()))
        }
    }
    
    // Извлекаем из контекста
    if reqID := ctx.Value("request_id"); reqID != nil {
        r.AddAttrs(slog.String("request_id", reqID.(string)))
    }
    
    if clientIP := ctx.Value("client_ip"); clientIP != nil {
        r.AddAttrs(slog.String("client_ip", clientIP.(string)))
    }

    // Выбираем файл по уровню лога
    var writer io.Writer
    switch r.Level {
    case slog.LevelInfo, slog.LevelDebug:
        writer = h.infoWriter
    case slog.LevelWarn:
        writer = h.warnWriter
    case slog.LevelError:
        writer = h.errorWriter
    default:
        writer = h.infoWriter
    }

    // Создаём отдельный handler для этого writer
    handler := slog.NewJSONHandler(writer, &slog.HandlerOptions{
        Level: slog.LevelDebug,
    })

    return handler.Handle(ctx, r)
}

func (h *LevelFilterHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
    return &LevelFilterHandler{
        infoWriter:  h.infoWriter,
        warnWriter:  h.warnWriter,
        errorWriter: h.errorWriter,
    }
}

func (h *LevelFilterHandler) WithGroup(name string) slog.Handler {
    return &LevelFilterHandler{
        infoWriter:  h.infoWriter,
        warnWriter:  h.warnWriter,
        errorWriter: h.errorWriter,
    }
}

func Init(cfg *config.Config) error {
    if err := os.MkdirAll("logs", 0755); err != nil {
        return err
    }

    lumberLogInfo := &lumberjack.Logger{
        Filename:   cfg.AppParams.LogInfo,
        MaxSize:    cfg.AppParams.LogMaxSize,
        MaxBackups: cfg.AppParams.LogMaxBackups,
        MaxAge:     cfg.AppParams.LogMaxAge,
        Compress:   cfg.AppParams.LogCompress,
        LocalTime:  true,
    }

    lumberLogError := &lumberjack.Logger{
        Filename:   cfg.AppParams.LogError,
        MaxSize:    cfg.AppParams.LogMaxSize,
        MaxBackups: cfg.AppParams.LogMaxBackups,
        MaxAge:     cfg.AppParams.LogMaxAge,
        Compress:   cfg.AppParams.LogCompress,
        LocalTime:  true,
    }

    lumberLogWarn := &lumberjack.Logger{
        Filename:   cfg.AppParams.LogWarn,
        MaxSize:    cfg.AppParams.LogMaxSize,
        MaxBackups: cfg.AppParams.LogMaxBackups,
        MaxAge:     cfg.AppParams.LogMaxAge,
        Compress:   cfg.AppParams.LogCompress,
        LocalTime:  true,
    }

    handler := &LevelFilterHandler{
        infoWriter:  lumberLogInfo,
        warnWriter:  lumberLogWarn,
        errorWriter: lumberLogError,
    }

    Log = slog.New(handler)
    
    return nil
}

// Функция которая принимает либо gin.Context либо context.Context
func Slog(ctx any, level slog.Level, msg string, args ...any) {
    var c context.Context
    
    switch v := ctx.(type) {
    case *gin.Context:
        c = v.Request.Context()
    case context.Context:
        c = v
    default:
        c = context.Background()
    }
    
    Log.Log(c, level, msg, args...)
}