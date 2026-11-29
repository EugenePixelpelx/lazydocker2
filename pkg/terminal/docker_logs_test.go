package terminal

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"testing"
)

func TestDockerLogFrames(t *testing.T) {
	var stream bytes.Buffer
	for i, text := range []string{"stdout\n", "stderr\n"} {
		header := []byte{byte(i + 1), 0, 0, 0, 0, 0, 0, 0}
		binary.BigEndian.PutUint32(header[4:], uint32(len(text)))
		stream.Write(header)
		stream.WriteString(text)
	}
	var output bytes.Buffer
	if err := CopyDockerLogs(&output, &stream); err != nil {
		t.Fatal(err)
	}
	if output.String() != "stdout\nstderr\n" {
		t.Fatal(output.String())
	}
}

func TestDockerLogDecoderDoesNotAllocateAdvertisedLength(t *testing.T) {
	// A header alone must fail as a truncated stream, without allocating its
	// advertised size. This also checks 32-bit integer safety.
	input := []byte{1, 0, 0, 0, 255, 255, 255, 255}
	if err := CopyDockerLogs(io.Discard, bytes.NewReader(input)); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatal(err)
	}
	for _, input := range [][]byte{{1, 0}, {9, 0, 0, 0, 0, 0, 0, 0}, {1, 1, 0, 0, 0, 0, 0, 0}} {
		if err := CopyDockerLogs(io.Discard, bytes.NewReader(input)); err == nil {
			t.Fatal("accepted invalid stream")
		}
	}
}
