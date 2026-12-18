package bootstrap

import (
	"fmt"
	"io"
	"os"
	"time"
)

type buildProgress struct {
	log  io.Writer
	live bool
}

func newBuildProgress(log io.Writer) buildProgress {
	p := buildProgress{log: log}
	term := os.Getenv("TERM")
	if file, ok := log.(*os.File); ok && term != "" && term != "dumb" {
		info, err := file.Stat()
		p.live = err == nil && info.Mode()&os.ModeCharDevice != 0
	}
	return p
}

func (p buildProgress) clear() {
	if p.live {
		fmt.Fprint(p.log, "\r\x1b[2K")
	}
}

func (p buildProgress) line(stage, message string) {
	p.clear()
	fmt.Fprintf(p.log, "[%s] %s\n", stage, message)
}

func (p buildProgress) activity(stage, message string) func(error) {
	finish := func(err error) {
		state := "DONE"
		if err != nil {
			state = "FAILED"
		}
		p.line(stage, message+" "+state)
	}
	if !p.live {
		p.line(stage, message)
		return finish
	}

	// Koichiro returns one report for the whole analysis. Animate its
	// current phase while waiting for that report.
	stop, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(150 * time.Millisecond)
		defer ticker.Stop()
		const frames = "|/-\\"
		for frame := 0; ; frame = (frame + 1) % len(frames) {
			fmt.Fprintf(p.log, "\r\x1b[2K[%s] %c %s", stage, frames[frame], message)
			select {
			case <-stop:
				return
			case <-ticker.C:
			}
		}
	}()
	return func(err error) {
		close(stop)
		<-done
		finish(err)
	}
}

func (p buildProgress) compiled(count, total int) {
	message := fmt.Sprintf("%d/%d translation units compiled", count, total)
	if count == total {
		p.line("C++", message+" DONE")
	} else if p.live {
		fmt.Fprintf(p.log, "\r\x1b[2K[C++] %s", message)
	} else if count%25 == 0 {
		p.line("C++", message)
	}
}
