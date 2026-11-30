package safe

import (
	"fmt"
	"log/slog"
)

// Go runs fn in a goroutine and logs a panic instead of letting it kill the process.
func Go(name string, fn func()) {
	go func() {
		defer func() {
			if r := recover(); r != nil {
				slog.Error("goroutine panicked and was stopped", "goroutine", name, "panic", fmt.Sprint(r))
			}
		}()
		fn()
	}()
}
