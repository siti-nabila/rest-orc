package localdev

import (
	"bytes"
	"fmt"
	"io"
)

// startupOutput inserts the proxy address immediately after REST's listen line.
// Child stdout can arrive in partial lines or contain several lines per write.
type startupOutput struct {
	output  io.Writer
	port    int
	pending []byte
	printed bool
}

func (out *startupOutput) Write(data []byte) (int, error) {
	if out.printed {
		return out.output.Write(data)
	}
	out.pending = append(out.pending, data...)
	for {
		end := bytes.IndexByte(out.pending, '\n')
		if end < 0 {
			return len(data), nil
		}
		line := out.pending[:end+1]
		if _, err := out.output.Write(line); err != nil {
			return 0, err
		}
		out.pending = out.pending[end+1:]
		if bytes.HasPrefix(line, []byte("🟢 [")) && bytes.Contains(line, []byte("] is running at ")) {
			if _, err := fmt.Fprintf(out.output, "⏪ reverse proxy at https://localhost:%d (port %d)\n", out.port, out.port); err != nil {
				return 0, err
			}
			out.printed = true
			return len(data), out.flush()
		}
	}
}

func (out *startupOutput) flush() error {
	_, err := out.output.Write(out.pending)
	out.pending = nil
	return err
}
