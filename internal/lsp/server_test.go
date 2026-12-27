package lsp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func TestDocumentDiagnostics(t *testing.T) {
	uri := "file:///project/editor.pome"
	changed := func(version int, text string) string {
		return fmt.Sprintf(`{"jsonrpc":"2.0","method":"textDocument/didChange","params":{"textDocument":{"uri":%q,"version":%d},"contentChanges":[{"text":%q}]}}`, uri, version, text)
	}
	source := "// comment\r\n\"🐕\" ?"
	input := clientInput(t,
		`{"jsonrpc":"2.0","id":0,"method":"initialize","params":{}}`,
		fmt.Sprintf(`{"jsonrpc":"2.0","method":"textDocument/didOpen","params":{"textDocument":{"uri":%q,"version":1,"text":%q}}}`, uri, source),
		changed(3, "fixed"),
		changed(2, "stale"),
		fmt.Sprintf(`{"jsonrpc":"2.0","method":"textDocument/didClose","params":{"textDocument":{"uri":%q}}}`, uri),
		`{"jsonrpc":"2.0","id":"shutdown","method":"shutdown"}`,
		`{"jsonrpc":"2.0","method":"exit"}`,
	)
	var checked []string
	var output bytes.Buffer
	err := Serve(context.Background(), input, &output, func(_ context.Context, text string) error {
		checked = append(checked, text)
		if text == source {
			return &sourcecompiler.FrontendError{Diagnostic: fmt.Sprintf("expected expression at byte %d\n", strings.Index(text, "?"))}
		}
		return nil
	})
	if err != nil || len(checked) != 2 || checked[0] != source || checked[1] != "fixed" {
		t.Fatalf("processed %q, %v", checked, err)
	}
	reader := bufio.NewReader(&output)
	if response := nextMessage(t, reader); !strings.Contains(response, `"id":0`) || !strings.Contains(response, `"positionEncoding":"utf-16"`) {
		t.Fatal(response)
	}
	if response := nextMessage(t, reader); !strings.Contains(response, `"line":1,"character":5`) ||
		!strings.Contains(response, `"line":1,"character":6`) || !strings.Contains(response, `"version":1`) {
		t.Fatal(response)
	}
	if response := nextMessage(t, reader); !strings.Contains(response, `"version":3,"diagnostics":[]`) {
		t.Fatal(response)
	}
	if response := nextMessage(t, reader); strings.Contains(response, `"version"`) || !strings.Contains(response, `"diagnostics":[]`) {
		t.Fatal(response)
	}
	if response := nextMessage(t, reader); response != `{"jsonrpc":"2.0","id":"shutdown","result":null}` {
		t.Fatal(response)
	}
	if _, err := readMessage(reader); err != io.EOF {
		t.Fatalf("unexpected extra output: %v", err)
	}
}

func TestProtocolErrors(t *testing.T) {
	input := clientInput(t,
		"bad json",
		`{"jsonrpc":"2.0","id":1,"method":"hover"}`,
		`{"jsonrpc":"2.0","id":2,"method":"initialize"}`,
		`{"jsonrpc":"2.0","id":3,"method":"textDocument/hover"}`,
		`{"jsonrpc":"2.0","method":"exit"}`,
	)
	var output bytes.Buffer
	if err := Serve(context.Background(), input, &output, nil); !errors.Is(err, ErrExitWithoutShutdown) {
		t.Fatalf("early exit: %v", err)
	}
	for _, code := range []string{"-32700", "-32002", "-32601"} {
		if !strings.Contains(output.String(), code) {
			t.Fatalf("missing error %s: %s", code, output.String())
		}
	}
	for _, header := range []string{
		"\r\n", "Content-Length: 0\r\n\r\n", "Content-Length: 99999999\r\n\r\n",
		"Content-Length: 5\r\n\r\n{}", "Content-Length: 2\r\ncontent-length: 2\r\n\r\n{}",
	} {
		if _, err := readMessage(bufio.NewReader(strings.NewReader(header))); err == nil {
			t.Errorf("accepted frame %q", header)
		}
	}
}

func clientInput(t *testing.T, messages ...string) io.Reader {
	t.Helper()
	var input bytes.Buffer
	for _, message := range messages {
		if _, err := fmt.Fprintf(&input, "Content-Length: %d\r\n\r\n%s", len(message), message); err != nil {
			t.Fatal(err)
		}
	}
	return &input
}

func nextMessage(t *testing.T, reader *bufio.Reader) string {
	t.Helper()
	body, err := readMessage(reader)
	if err != nil || !json.Valid(body) {
		t.Fatalf("invalid server output %q: %v", body, err)
	}
	return string(body)
}
