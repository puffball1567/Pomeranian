package lsp

import (
	"context"
	"encoding/json"
	"time"
)

type documentUpdate struct {
	Document struct {
		URI     string  `json:"uri"`
		Text    *string `json:"text"`
		Version *int    `json:"version"`
	} `json:"textDocument"`
	Changes []struct {
		Text  *string         `json:"text"`
		Range json.RawMessage `json:"range"`
	} `json:"contentChanges"`
}

func (s *server) document(ctx context.Context, message request) error {
	switch message.Method {
	case "textDocument/didOpen", "textDocument/didChange", "textDocument/didClose":
	default:
		return nil
	}
	var update documentUpdate
	if err := json.Unmarshal(message.Params, &update); err != nil || update.Document.URI == "" {
		return nil
	}
	uri := update.Document.URI
	previous, opened := s.versions[uri]
	if message.Method == "textDocument/didClose" {
		if !opened {
			return nil
		}
		delete(s.versions, uri)
		return s.publish(uri, nil, []diagnostic{})
	}
	version := update.Document.Version
	if version == nil {
		return nil
	}
	text := update.Document.Text
	if message.Method == "textDocument/didChange" {
		if !opened || *version <= previous || len(update.Changes) != 1 || update.Changes[0].Range != nil {
			return nil
		}
		text = update.Changes[0].Text
	} else if opened {
		return nil
	}
	if text == nil {
		return nil
	}
	s.versions[uri] = *version
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	items := []diagnostic{}
	if err := s.check(ctx, *text); err != nil {
		items = append(items, editorDiagnostic(err, *text))
	}
	return s.publish(uri, version, items)
}

func (s *server) publish(uri string, version *int, items []diagnostic) error {
	return s.notify("textDocument/publishDiagnostics", struct {
		URI         string       `json:"uri"`
		Version     *int         `json:"version,omitempty"`
		Diagnostics []diagnostic `json:"diagnostics"`
	}{uri, version, items})
}
