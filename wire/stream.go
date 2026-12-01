package wire

// StreamSync scans stream for the next valid ZeroWire frame, skipping leading noise bytes.
// It returns the decoded frame, the number of bytes consumed from stream, and an error
// (ErrIncomplete if more bytes are needed; consumed tells the caller how many noise bytes
// can safely be discarded while retaining a potential trailing 0xAA SOF0 byte).
func StreamSync(stream []byte) (Frame, int, error) {
	n := len(stream)
	for i := 0; i+1 < n; i++ {
		if stream[i] == SOF0 && stream[i+1] == SOF1 {
			frame, err := Decode(stream[i:])
			if err == nil {
				return frame, i + frame.EncodedSize(), nil
			}
			if err == ErrIncomplete {
				return Frame{}, i, ErrIncomplete
			}
			// Corrupted or oversized candidate: advance past false SOF and keep scanning.
		}
	}

	if n > 0 {
		return Frame{}, n - 1, ErrIncomplete
	}
	return Frame{}, 0, ErrIncomplete
}
