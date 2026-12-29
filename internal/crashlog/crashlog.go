// Package crashlog gives any goroutine in this app a safety net: recover
// a panic and write it, with a stack trace, to crash.log next to the
// executable, rather than letting an unrecovered panic in a background
// goroutine silently kill the whole process -- which the -H windowsgui
// build would do with no console to show anything on. Copied from
// ark-ip-scanner's internal/scan/crashlog.go (same need, different app).
package crashlog

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"time"
)

// Recover recovers a panic in the calling goroutine (if any) and appends
// it to crash.log. Meant to be deferred directly (defer
// crashlog.Recover("context")) at the top of any goroutine this app
// spawns.
func Recover(context string) {
	if r := recover(); r != nil {
		write(context, r, debug.Stack())
	}
}

// Log is the exported form for a caller that already has its own
// recover() and just needs somewhere to put the result.
func Log(context string, r any) {
	write(context, r, debug.Stack())
}

func write(context string, r any, stack []byte) {
	f, err := os.OpenFile(logPath(), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return // best-effort
	}
	defer f.Close()
	fmt.Fprintf(f, "\n--- panic recovered: %s at %s ---\n%v\n%s\n", context, time.Now().Format(time.RFC3339), r, stack)
}

func logPath() string {
	exe, err := os.Executable()
	if err != nil {
		return "crash.log"
	}
	return filepath.Join(filepath.Dir(exe), "crash.log")
}
