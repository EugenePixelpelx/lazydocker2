package terminal

import (
	"encoding/binary"
	"fmt"
	"io"
)

// CopyDockerLogs demultiplexes Docker's eight-byte log frame headers without
// allocating a buffer based on the daemon-supplied frame length. Memory use is
// bounded even for large frames; truncated streams return an error.
func CopyDockerLogs(dst io.Writer, src io.Reader) error {
	var header [8]byte
	buffer := make([]byte, 32*1024)
	for {
		_, err := io.ReadFull(src, header[:])
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if header[0] > 3 || header[1] != 0 || header[2] != 0 || header[3] != 0 {
			return fmt.Errorf("invalid Docker log frame header")
		}
		size := int64(binary.BigEndian.Uint32(header[4:]))
		frame := &io.LimitedReader{R: src, N: size}
		if header[0] == 3 {
			message, err := io.ReadAll(io.LimitReader(frame, 4096))
			if err != nil {
				return err
			}
			return fmt.Errorf("Docker log stream error: %s", message)
		}
		if _, err = io.CopyBuffer(dst, frame, buffer); err != nil {
			return err
		}
		if frame.N != 0 {
			return io.ErrUnexpectedEOF
		}
	}
}
