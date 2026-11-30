package nativemsg

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"strings"
	"sync"
	"testing"
)

func frame(body string) []byte {
	out := make([]byte, 4+len(body))
	binary.NativeEndian.PutUint32(out, uint32(len(body)))
	copy(out[4:], body)
	return out
}

func TestReadReturnsEachMessageAndEOFAtTheEnd(t *testing.T) {
	stream := bytes.NewReader(append(frame(`{"type":"status","id":"1"}`), frame(`{"type":"check","id":"2","text":"amanhã"}`)...))
	for _, want := range []string{`{"type":"status","id":"1"}`, `{"type":"check","id":"2","text":"amanhã"}`} {
		got, err := Read(stream)
		if err != nil || string(got) != want {
			t.Fatalf("Read = %q, %v; want %q", got, err, want)
		}
	}
	if _, err := Read(stream); !errors.Is(err, io.EOF) {
		t.Fatalf("Read at the end returned %v, want io.EOF", err)
	}
}

func TestReadRefusesACutMessageAndAnOversizedOne(t *testing.T) {
	cut := frame(`{"type":"status"}`)
	if _, err := Read(bytes.NewReader(cut[:len(cut)-3])); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("Read of a cut message returned %v, want io.ErrUnexpectedEOF", err)
	}
	var size [4]byte
	binary.NativeEndian.PutUint32(size[:], MaxFromBrowser+1)
	if _, err := Read(bytes.NewReader(size[:])); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("Read of an oversized message returned %v, want ErrTooLarge", err)
	}
}

func TestWriterSendsWholeMessagesFromManyGoroutines(t *testing.T) {
	var out bytes.Buffer
	w := NewWriter(&out)
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := w.Write(map[string]string{"id": strings.Repeat("x", 300)}); err != nil {
				t.Errorf("Write: %v", err)
			}
		}()
	}
	wg.Wait()
	for i := 0; i < 50; i++ {
		got, err := Read(&out)
		if err != nil || !bytes.HasPrefix(got, []byte(`{"id":"xxx`)) {
			t.Fatalf("message %d = %q, %v; want a whole message", i, got, err)
		}
	}
}

func TestWriterRefusesAMessageOverTheBrowserLimit(t *testing.T) {
	var out bytes.Buffer
	if err := NewWriter(&out).Write(map[string]string{"text": strings.Repeat("a", MaxToBrowser)}); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("Write returned %v, want ErrTooLarge", err)
	}
	if out.Len() != 0 {
		t.Fatalf("Write sent %d bytes of a refused message", out.Len())
	}
}
