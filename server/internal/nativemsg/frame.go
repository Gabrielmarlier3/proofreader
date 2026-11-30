// Package nativemsg speaks the browser's native messaging: each message is a 32-bit length in native byte order followed by UTF-8 JSON.
package nativemsg

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sync"
)

const (
	MaxToBrowser   = 1 << 20
	MaxFromBrowser = 64 << 20
)

var ErrTooLarge = errors.New("nativemsg: message over the size limit")

// Read returns the next message, or io.EOF when the browser closed the pipe between messages.
func Read(r io.Reader) ([]byte, error) {
	var size [4]byte
	if _, err := io.ReadFull(r, size[:]); err != nil {
		return nil, err
	}
	n := binary.NativeEndian.Uint32(size[:])
	if n > MaxFromBrowser {
		return nil, fmt.Errorf("%w: %d bytes from the browser", ErrTooLarge, n)
	}
	message := make([]byte, n)
	if _, err := io.ReadFull(r, message); err != nil {
		if errors.Is(err, io.EOF) {
			err = io.ErrUnexpectedEOF
		}
		return nil, fmt.Errorf("nativemsg: read a message of %d bytes: %w", n, err)
	}
	return message, nil
}

// Writer sends whole messages to the browser, one at a time, from any goroutine.
type Writer struct {
	mu  sync.Mutex
	out io.Writer
}

func NewWriter(out io.Writer) *Writer {
	return &Writer{out: out}
}

// Write encodes v as JSON and sends it as one message.
func (w *Writer) Write(v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("nativemsg: encode a message: %w", err)
	}
	if len(data) > MaxToBrowser {
		return fmt.Errorf("%w: %d bytes to the browser", ErrTooLarge, len(data))
	}
	frame := make([]byte, 4+len(data))
	binary.NativeEndian.PutUint32(frame, uint32(len(data)))
	copy(frame[4:], data)
	w.mu.Lock()
	defer w.mu.Unlock()
	if _, err := w.out.Write(frame); err != nil {
		return fmt.Errorf("nativemsg: send a message: %w", err)
	}
	return nil
}
