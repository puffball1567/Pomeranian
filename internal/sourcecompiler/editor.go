package sourcecompiler

import (
	"context"
	"fmt"
	"strings"
)

// FrontendError carries the frontend diagnostic separately from process errors.
type FrontendError struct {
	Process    error
	Diagnostic string
}

func (e *FrontendError) Error() string {
	return fmt.Sprintf("frontend failed: %v: %s", e.Process, e.Diagnostic)
}

func (e *FrontendError) Unwrap() error { return e.Process }

// CheckBuffer checks a standalone document without generating code or
// starting a native build.
func CheckBuffer(ctx context.Context, frontend, text string) error {
	_, err := runFrontend(ctx, Options{Frontend: frontend}, strings.NewReader(text), nil, []string{"--check-buffer"})
	return err
}
