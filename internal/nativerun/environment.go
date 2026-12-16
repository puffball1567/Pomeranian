package nativerun

import (
	"os"
	"runtime"
	"strings"
)

// Only the executed program receives project overrides, never the checker,
// compiler, parent process or other test programs.
func childEnvironment(dirs []string, values map[string]string) []string {
	if len(dirs) == 0 && len(values) == 0 {
		return nil
	}
	key := "LD_LIBRARY_PATH"
	switch runtime.GOOS {
	case "darwin":
		key = "DYLD_LIBRARY_PATH"
	case "windows":
		key = "PATH"
	}
	env := os.Environ()
	for k, v := range values {
		env = append(env, k+"="+v)
	}
	if len(dirs) > 0 {
		old, ok := values[key]
		if !ok {
			old = os.Getenv(key)
		}
		path := strings.Join(dirs, string(os.PathListSeparator))
		if old != "" {
			path += string(os.PathListSeparator) + old
		}
		env = append(env, key+"="+path)
	}
	return env
}
