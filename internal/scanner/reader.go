package scanner

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"os"
)

const (
	// BinarySniffBytes is the number of leading bytes inspected for NUL bytes.
	BinarySniffBytes = 512

	// initialLineBufSize is the starting buffer allocated by StreamLines.
	initialLineBufSize = 64 * 1024 // 64 KiB

	// maxLineBufSize is the maximum single-line buffer size supported by StreamLines.
	maxLineBufSize = 32 * 1024 * 1024 // 32 MiB
)

// ErrStopStreaming may be returned by a StreamLines callback to stop reading early without error.
var ErrStopStreaming = errors.New("stop streaming")

// DetectBinary inspects the first BinarySniffBytes of the file at path and returns true
// if a NUL byte (\x00) is present.
func DetectBinary(path string) (bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer f.Close()

	return DetectBinaryReader(f)
}

// DetectBinaryReader inspects up to BinarySniffBytes from r and returns true if a NUL byte is found.
func DetectBinaryReader(r io.Reader) (bool, error) {
	var buf [BinarySniffBytes]byte
	n, err := io.ReadFull(r, buf[:])
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return false, err
	}
	return bytes.IndexByte(buf[:n], 0x00) >= 0, nil
}

// StreamLines reads the file at path line by line using bufio.Scanner with an expandable buffer,
// invoking fn with 1-based line numbers. If fn returns ErrStopStreaming, StreamLines stops and returns nil.
func StreamLines(path string, fn func(lineNum int, line string) error) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, initialLineBufSize), maxLineBufSize)

	lineNum := 0
	for sc.Scan() {
		lineNum++
		if err := fn(lineNum, sc.Text()); err != nil {
			if errors.Is(err, ErrStopStreaming) {
				return nil
			}
			return err
		}
	}

	return sc.Err()
}
