package nativerun

import (
	"io"
	"os"
	"os/exec"
	"syscall"
)

func ConfigureProcess(cmd *exec.Cmd, input io.Reader, output, diagnostics io.Writer) {
	// Character-device streams stay in the foreground job's process group.
	// Noninteractive streams can isolate descendants for deadline cancellation.
	for _, stream := range []any{input, output, diagnostics} {
		if file, ok := stream.(*os.File); ok {
			if info, err := file.Stat(); err == nil && info.Mode()&os.ModeCharDevice != 0 {
				return
			}
		}
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		if err == syscall.ESRCH {
			return os.ErrProcessDone
		}
		return err
	}
}
