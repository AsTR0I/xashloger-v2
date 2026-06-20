package logger

import "log/slog"

func colorizeLevel(level slog.Level, text string) string {
	const reset = "\033[0m"

	switch {

	case level <= slog.LevelDebug:
		return "\033[36m" + text + reset

	case level < slog.LevelWarn:
		return "\033[32m" + text + reset

	case level < slog.LevelError:
		return "\033[33m" + text + reset

	default:
		return "\033[31m" + text + reset
	}
}

func colorizeComponent(component string) string {
	const reset = "\033[0m"

	switch component {

	case "HLDSLOG":
		return "\033[34m" + component + reset

	case "WEB":
		return "\033[35m" + component + reset
	default:
		return component
	}
}
