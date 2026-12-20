package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/koichirogate"
	"os"
	"path/filepath"
	"testing"
)

func verifyFrontendKoichiro(dir string) (string, error) {
	files, err := filepath.Glob("../../frontend/cpp/*.cpp")
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), koichirogate.FrontendTimeout)
	defer cancel()
	return koichirogate.Verify(ctx, koichirogate.Options{Tool: os.Getenv("KIR_KOICHIRO"), Files: files, ClangFlags: []string{"-std=c++20", "-I../../frontend/cpp"}, WorkDir: dir})
}
func TestCPPFrontendKoichiro(t *testing.T) { t.Log(koichiroSummary) }
