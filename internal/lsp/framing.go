package lsp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
)

const maxHeaderBytes = 4 << 10
const maxMessageBytes = 8 << 20

func readMessage(reader *bufio.Reader) ([]byte, error) {
	size, headerBytes := -1, 0
	for {
		line, err := reader.ReadSlice('\n')
		headerBytes += len(line)
		if err == bufio.ErrBufferFull || headerBytes > maxHeaderBytes {
			return nil, fmt.Errorf("LSP header exceeds %d bytes", maxHeaderBytes)
		}
		if err != nil {
			if err == io.EOF && headerBytes != 0 {
				return nil, io.ErrUnexpectedEOF
			}
			return nil, err
		}
		header := strings.TrimRight(string(line), "\r\n")
		if header == "" {
			break
		}
		name, value, ok := strings.Cut(header, ":")
		if !ok {
			return nil, fmt.Errorf("invalid LSP header")
		}
		if !strings.EqualFold(name, "Content-Length") {
			continue
		}
		if size != -1 {
			return nil, fmt.Errorf("duplicate LSP Content-Length")
		}
		size, err = strconv.Atoi(strings.TrimSpace(value))
		if err != nil || size <= 0 || size > maxMessageBytes {
			return nil, fmt.Errorf("invalid LSP Content-Length")
		}
	}
	if size < 0 {
		return nil, fmt.Errorf("missing LSP Content-Length")
	}
	body := make([]byte, size)
	_, err := io.ReadFull(reader, body)
	if err == io.EOF {
		err = io.ErrUnexpectedEOF
	}
	return body, err
}

func writeMessage(writer io.Writer, message any) error {
	data, err := json.Marshal(message)
	if err != nil {
		return err
	}
	frame := append(fmt.Appendf(nil, "Content-Length: %d\r\n\r\n", len(data)), data...)
	n, err := writer.Write(frame)
	if err == nil && n != len(frame) {
		return io.ErrShortWrite
	}
	return err
}
