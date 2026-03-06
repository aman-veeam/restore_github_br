package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
)

// Git pkt-line protocol utilities

// writePkt writes a pkt-line formatted packet
func writePkt(w io.Writer, data string) {
	length := len(data) + 4
	fmt.Fprintf(w, "%04x%s", length, data)
}

// writeFlush writes a flush packet (0000)
func writeFlush(w io.Writer) {
	w.Write([]byte("0000"))
}

// writeDelim writes a delimiter packet (0001)
func writeDelim(w io.Writer) {
	w.Write([]byte("0001"))
}

// readPktLine reads a single pkt-line packet
func readPktLine(r io.Reader) ([]byte, error) {
	header := make([]byte, 4)
	_, err := io.ReadFull(r, header)
	if err != nil {
		return nil, err
	}

	// Check if this is raw PACK data (not a pkt-line)
	if bytes.Equal(header, []byte("PACK")) {
		return nil, fmt.Errorf("RAW_PACK_DATA")
	}

	// Parse 4-character hex string as length
	var l int
	_, err = fmt.Sscanf(string(header), "%04x", &l)
	if err != nil {
		// Not valid hex - might be in the middle of something
		return nil, fmt.Errorf("invalid pkt-line header: %s (hex decode failed)", string(header))
	}

	if l == 0 {
		return nil, nil // Flush packet
	}
	if l == 1 {
		return nil, nil // Delimiter packet
	}

	if l < 4 {
		return nil, fmt.Errorf("invalid pkt-line length: %d", l)
	}

	payload := make([]byte, l-4)
	_, err = io.ReadFull(r, payload)
	if err != nil {
		return nil, fmt.Errorf("failed to read pkt-line payload: %w", err)
	}

	return payload, nil
}

// readPktLineString reads a pkt-line and returns it as a string
func readPktLineString(r *bufio.Reader) (string, error) {
	data, err := readPktLine(r)
	if err != nil {
		return "", err
	}
	if data == nil {
		return "", nil // Flush/delimiter
	}
	return string(data), nil
}
