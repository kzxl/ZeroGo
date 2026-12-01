// Package wire implements the ZeroWire deterministic binary framing protocol
// used across ZeroC, ZeroRust, ZeroPlatform, and ZeroGo.
//
// Binary frame layout:
//
//	[0..1]     SOF (0xAA, 0x55)
//	[2]        Sequence (uint8)
//	[3]        MsgID (uint8)
//	[4..5]     Payload Length (uint16 Little-Endian, 0..256)
//	[6..6+N-1] Payload Data (0..256 bytes)
//	[6+N..7+N] CRC16-CCITT (uint16 Little-Endian, over bytes [0..6+N-1])
package wire

import (
	"encoding/binary"
	"errors"
)

const (
	SOF0         byte = 0xAA
	SOF1         byte = 0x55
	HeaderSize        = 6
	CRCSize           = 2
	MaxPayload        = 256
	MinFrameSize      = HeaderSize + CRCSize
	MaxFrameSize      = HeaderSize + MaxPayload + CRCSize
)

var (
	ErrIncomplete      = errors.New("wire: incomplete frame")
	ErrCorrupted       = errors.New("wire: corrupted frame")
	ErrPayloadTooLarge = errors.New("wire: payload exceeds 256 bytes")
	ErrBufferTooSmall  = errors.New("wire: destination buffer too small")
)

// Frame represents a decoded or outbound ZeroWire packet.
type Frame struct {
	Seq     uint8
	MsgID   uint8
	Payload []byte
}

// EncodedSize returns the total byte size of the encoded frame.
func (f Frame) EncodedSize() int {
	return HeaderSize + len(f.Payload) + CRCSize
}

// EncodeInto writes the binary ZeroWire frame into dst with zero allocations
// and returns the number of bytes written.
func (f Frame) EncodeInto(dst []byte) (int, error) {
	n := len(f.Payload)
	if n > MaxPayload {
		return 0, ErrPayloadTooLarge
	}

	total := HeaderSize + n + CRCSize
	if len(dst) < total {
		return 0, ErrBufferTooSmall
	}

	dst[0] = SOF0
	dst[1] = SOF1
	dst[2] = f.Seq
	dst[3] = f.MsgID
	binary.LittleEndian.PutUint16(dst[4:6], uint16(n))
	if n > 0 {
		copy(dst[HeaderSize:HeaderSize+n], f.Payload)
	}

	crc := CRC16(dst[:HeaderSize+n])
	binary.LittleEndian.PutUint16(dst[HeaderSize+n:total], crc)

	return total, nil
}

// Encode allocates a new byte slice containing the encoded ZeroWire frame.
func (f Frame) Encode() ([]byte, error) {
	if len(f.Payload) > MaxPayload {
		return nil, ErrPayloadTooLarge
	}
	buf := make([]byte, HeaderSize+len(f.Payload)+CRCSize)
	if _, err := f.EncodeInto(buf); err != nil {
		return nil, err
	}
	return buf, nil
}

// Decode parses a raw byte slice into a Frame, allocating a fresh payload slice.
func Decode(raw []byte) (Frame, error) {
	var f Frame
	payloadLen, err := validateRawFrame(raw)
	if err != nil {
		return f, err
	}

	f.Seq = raw[2]
	f.MsgID = raw[3]
	if payloadLen > 0 {
		f.Payload = make([]byte, payloadLen)
		copy(f.Payload, raw[HeaderSize:HeaderSize+payloadLen])
	}
	return f, nil
}

// DecodeInto parses a raw byte slice into dst using payloadBuf (if large enough)
// to avoid heap allocations on hot paths.
func DecodeInto(raw []byte, dst *Frame, payloadBuf []byte) error {
	payloadLen, err := validateRawFrame(raw)
	if err != nil {
		return err
	}

	dst.Seq = raw[2]
	dst.MsgID = raw[3]
	if payloadLen == 0 {
		dst.Payload = nil
		return nil
	}

	if cap(payloadBuf) < payloadLen {
		return ErrBufferTooSmall
	}
	dst.Payload = payloadBuf[:payloadLen]
	copy(dst.Payload, raw[HeaderSize:HeaderSize+payloadLen])
	return nil
}

func validateRawFrame(raw []byte) (int, error) {
	if len(raw) < MinFrameSize {
		return 0, ErrIncomplete
	}
	if raw[0] != SOF0 || raw[1] != SOF1 {
		return 0, ErrCorrupted
	}

	payloadLen := int(binary.LittleEndian.Uint16(raw[4:6]))
	if payloadLen > MaxPayload {
		return 0, ErrPayloadTooLarge
	}

	totalExpected := HeaderSize + payloadLen + CRCSize
	if len(raw) < totalExpected {
		return 0, ErrIncomplete
	}

	expectedCRC := CRC16(raw[:HeaderSize+payloadLen])
	actualCRC := binary.LittleEndian.Uint16(raw[totalExpected-CRCSize : totalExpected])
	if expectedCRC != actualCRC {
		return 0, ErrCorrupted
	}

	return payloadLen, nil
}
