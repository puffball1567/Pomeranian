package bootstrap

import (
	"fmt"
	"io"
	"time"
)

// reportActivity reports elapsed time for operations that expose no progress.
// The caller stops it before writing the operation's result to log.
func reportActivity(log io.Writer, message string, interval time.Duration) func() {
	fmt.Fprintln(log, message+"...")
	start := time.Now()
	stop, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case now := <-ticker.C:
				fmt.Fprintf(log, "%s (%s elapsed)\n", message, now.Sub(start).Round(time.Second))
			}
		}
	}()
	return func() {
		close(stop)
		<-done
	}
}
