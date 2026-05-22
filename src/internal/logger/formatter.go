package logger

import (
	"fmt"
	"log/slog"
	"strings"
)

func formatRecord(r slog.Record, color bool) string {
	ts := r.Time.Format("2006-01-02 15:04:05")

	level := strings.ToUpper(r.Level.String())

	if color {
		level = colorizeLevel(r.Level, level)
	}

	var builder strings.Builder

	builder.WriteString(ts)
	builder.WriteString(" ")

	ctx := ""
	callID := ""
	component := ""

	var attrs []string

	r.Attrs(func(a slog.Attr) bool {
		switch a.Key {

		// case "ctx":
		// 	ctx = fmt.Sprintf("[%v] ", a.Value)

		// case "call_id":
		// 	callID = fmt.Sprintf("[call_id=%v] ", a.Value)

		case "component":
			component = strings.ToUpper(a.Value.String())
			if color {
				component = colorizeComponent(component)
			}

		default:
			attrs = append(
				attrs,
				fmt.Sprintf("%s=%v", a.Key, a.Value),
			)
		}

		return true
	})

	builder.WriteString(ctx)
	builder.WriteString(callID)

	builder.WriteString("[")
	builder.WriteString(level)
	builder.WriteString("] ")

	if component != "" {
		builder.WriteString("[")
		builder.WriteString(component)
		builder.WriteString("] ")
	}

	builder.WriteString(r.Message)

	if len(attrs) > 0 {
		builder.WriteString(" ")
		builder.WriteString(strings.Join(attrs, " "))
	}

	builder.WriteString("\n")

	return builder.String()
}
