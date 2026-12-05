package a

import (
	"log" // want "use \"log/slog\" instead of \"log\""
	//nolint:nologpkg
	_ "log"
	"log/slog"
)

func f() {
	log.Print("x")
	slog.Info("y")
}
