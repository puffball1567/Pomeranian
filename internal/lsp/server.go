package lsp

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

type request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

var ErrExitWithoutShutdown = errors.New("LSP client exited before shutdown")

type server struct {
	writer      io.Writer
	check       func(context.Context, string) error
	versions    map[string]int
	initialized bool
	shutdown    bool
}

// Serve handles one Language Server Protocol connection over standard streams.
func Serve(ctx context.Context, input io.Reader, output io.Writer, check func(context.Context, string) error) error {
	s := server{writer: output, check: check, versions: make(map[string]int)}
	reader := bufio.NewReader(input)
	for ctx.Err() == nil {
		payload, err := readMessage(reader)
		if ctx.Err() != nil {
			break
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		var message request
		if !json.Valid(payload) {
			if err := s.writeError(nil, -32700, "parse error"); err != nil {
				return err
			}
			continue
		}
		if err := json.Unmarshal(payload, &message); err != nil || !message.valid() {
			if err := s.writeError(nil, -32600, "invalid request"); err != nil {
				return err
			}
			continue
		}
		if message.Method == "exit" && message.ID == nil {
			if !s.shutdown {
				return ErrExitWithoutShutdown
			}
			return nil
		}
		if err := s.handle(ctx, message); err != nil {
			return err
		}
	}
	return ctx.Err()
}

func (r request) valid() bool {
	if r.JSONRPC != "2.0" || r.Method == "" {
		return false
	}
	if r.ID == nil {
		return true
	}
	var number int64
	var text string
	return r.ID[0] == '"' && json.Unmarshal(r.ID, &text) == nil ||
		r.ID[0] != 'n' && json.Unmarshal(r.ID, &number) == nil
}

func (s *server) handle(ctx context.Context, message request) error {
	if message.ID == nil {
		if s.initialized && !s.shutdown {
			return s.document(ctx, message)
		}
		return nil
	}
	if s.shutdown {
		return s.writeError(message.ID, -32600, "server has shut down")
	}
	if !s.initialized && message.Method != "initialize" {
		return s.writeError(message.ID, -32002, "server is not initialized")
	}
	switch message.Method {
	case "initialize":
		if s.initialized {
			return s.writeError(message.ID, -32600, "server is already initialized")
		}
		s.initialized = true
		return s.writeResult(message.ID, json.RawMessage(`{"capabilities":{"positionEncoding":"utf-16","textDocumentSync":{"openClose":true,"change":1}},"serverInfo":{"name":"pomec"}}`))
	case "shutdown":
		s.shutdown = true
		return s.writeResult(message.ID, json.RawMessage("null"))
	default:
		return s.writeError(message.ID, -32601, "method not found")
	}
}

func (s *server) writeResult(id json.RawMessage, result json.RawMessage) error {
	return writeMessage(s.writer, response{JSONRPC: "2.0", ID: id, Result: result})
}

func (s *server) writeError(id json.RawMessage, code int, message string) error {
	if id == nil {
		id = json.RawMessage("null")
	}
	return writeMessage(s.writer, response{JSONRPC: "2.0", ID: id, Error: &rpcError{Code: code, Message: message}})
}

func (s *server) notify(method string, payload any) error {
	value, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("LSP notification %s: %w", method, err)
	}
	return writeMessage(s.writer, request{JSONRPC: "2.0", Method: method, Params: value})
}
