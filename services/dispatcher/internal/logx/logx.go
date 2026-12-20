// Package logx configura logs JSON com campos no formato ECS, lidos pelo Filebeat e pelo Kibana.
package logx

import (
	"io"
	"log/slog"
)

func New(w io.Writer, service, version string) *slog.Logger {
	h := slog.NewJSONHandler(w, &slog.HandlerOptions{
		Level: slog.LevelInfo,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if len(groups) > 0 {
				return a
			}
			switch a.Key {
			case slog.TimeKey:
				a.Key = "@timestamp"
			case slog.LevelKey:
				a.Key = "log.level"
			case slog.MessageKey:
				a.Key = "message"
			}
			return a
		},
	})
	return slog.New(h).With("service.name", service, "service.version", version, "ecs.version", "8.11")
}
