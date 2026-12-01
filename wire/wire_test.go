package wire

import (
	"bytes"
	"errors"
	"testing"
)

func TestCRC16CCITT(t *testing.T) {
	if got := CRC16(nil); got != 0 {
		t.Fatalf("CRC16(nil) = 0x%04X; want 0x0000", got)
	}
	if got := CRC16([]byte{}); got != 0 {
		t.Fatalf("CRC16([]) = 0x%04X; want 0x0000", got)
	}
	// Standard CCITT-FALSE (init 0xFFFF, poly 0x1021) test vector: "123456789" -> 0x29B1
	if got := CRC16([]byte("123456789")); got != 0x29B1 {
		t.Fatalf("CRC16(123456789) = 0x%04X; want 0x29B1", got)
	}
}

func TestEncodeDecodeRoundTrip(t *testing.T) {
	cases := []struct {
		name    string
		frame   Frame
		wantErr error
	}{
		{
			name:  "empty payload",
			frame: Frame{Seq: 1, MsgID: 0x10},
		},
		{
			name:  "normal payload",
			frame: Frame{Seq: 42, MsgID: 0x05, Payload: []byte("zerowire-telemetry")},
		},
		{
			name:  "max payload 256 bytes",
			frame: Frame{Seq: 255, MsgID: 0xFF, Payload: bytes.Repeat([]byte{0x5A}, MaxPayload)},
		},
		{
			name:    "oversized payload",
			frame:   Frame{Seq: 1, MsgID: 1, Payload: make([]byte, MaxPayload+1)},
			wantErr: ErrPayloadTooLarge,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := tc.frame.Encode()
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Encode() err = %v; want %v", err, tc.wantErr)
			}
			if tc.wantErr != nil {
				return
			}

			decoded, err := Decode(raw)
			if err != nil {
				t.Fatalf("Decode() failed: %v", err)
			}
			if decoded.Seq != tc.frame.Seq || decoded.MsgID != tc.frame.MsgID || !bytes.Equal(decoded.Payload, tc.frame.Payload) {
				t.Fatalf("roundtrip mismatch: got %+v, want %+v", decoded, tc.frame)
			}
		})
	}
}

func TestDecodeIntoZeroAlloc(t *testing.T) {
	orig := Frame{Seq: 7, MsgID: 9, Payload: []byte("fast-path")}
	var wireBuf [MaxFrameSize]byte
	n, err := orig.EncodeInto(wireBuf[:])
	if err != nil {
		t.Fatal(err)
	}

	var dst Frame
	var payloadBuf [MaxPayload]byte
	if err := DecodeInto(wireBuf[:n], &dst, payloadBuf[:]); err != nil {
		t.Fatal(err)
	}
	if dst.Seq != 7 || dst.MsgID != 9 || string(dst.Payload) != "fast-path" {
		t.Fatalf("DecodeInto mismatch: %+v", dst)
	}
}

func TestDecodeErrors(t *testing.T) {
	raw, err := (Frame{Seq: 1, MsgID: 2, Payload: []byte("abc")}).Encode()
	if err != nil {
		t.Fatal(err)
	}

	// Bad SOF
	badSOF := append([]byte(nil), raw...)
	badSOF[0] = 0x00
	if _, err := Decode(badSOF); !errors.Is(err, ErrCorrupted) {
		t.Fatalf("bad SOF err = %v; want ErrCorrupted", err)
	}

	// Bad payload byte
	badPayload := append([]byte(nil), raw...)
	badPayload[HeaderSize] ^= 0xFF
	if _, err := Decode(badPayload); !errors.Is(err, ErrCorrupted) {
		t.Fatalf("bad payload err = %v; want ErrCorrupted", err)
	}

	// Truncated
	if _, err := Decode(raw[:len(raw)-1]); !errors.Is(err, ErrIncomplete) {
		t.Fatalf("truncated err = %v; want ErrIncomplete", err)
	}
}

func TestStreamSyncWithNoiseAndPartialFrames(t *testing.T) {
	f1, _ := (Frame{Seq: 1, MsgID: 10, Payload: []byte("first")}).Encode()
	f2, _ := (Frame{Seq: 2, MsgID: 20, Payload: []byte("second")}).Encode()

	// Build noisy stream: garbage + false SOF + garbage + f1 + garbage + f2
	var stream []byte
	stream = append(stream, 0x00, 0x11, 0x22)
	stream = append(stream, SOF0, SOF1, 0x99, 0x99, 0x05, 0x00, 0x01, 0x02) // corrupted candidate
	stream = append(stream, f1...)
	stream = append(stream, 0xFF, 0xEE)
	stream = append(stream, f2...)

	var frames []Frame
	for len(stream) > 0 {
		fr, consumed, err := StreamSync(stream)
		if err == nil {
			frames = append(frames, fr)
			stream = stream[consumed:]
			continue
		}
		if errors.Is(err, ErrIncomplete) {
			break
		}
		t.Fatalf("unexpected StreamSync error: %v", err)
	}

	if len(frames) != 2 {
		t.Fatalf("decoded %d frames; want 2", len(frames))
	}
	if string(frames[0].Payload) != "first" || string(frames[1].Payload) != "second" {
		t.Fatalf("unexpected payloads: %q, %q", frames[0].Payload, frames[1].Payload)
	}

	// Trailing 0xAA must be preserved across chunks
	partial := []byte{0x12, 0x34, SOF0}
	_, consumed, err := StreamSync(partial)
	if !errors.Is(err, ErrIncomplete) || consumed != 2 {
		t.Fatalf("trailing SOF0: consumed=%d err=%v; want consumed=2, ErrIncomplete", consumed, err)
	}
	// Append rest of f1 after retaining trailing 0xAA
	combined := append(partial[consumed:], f1[1:]...)
	fr, consumed2, err := StreamSync(combined)
	if err != nil || consumed2 != len(f1) || string(fr.Payload) != "first" {
		t.Fatalf("recombined frame failed: fr=%+v consumed=%d err=%v", fr, consumed2, err)
	}
}

func BenchmarkEncodeInto(b *testing.B) {
	f := Frame{Seq: 1, MsgID: 2, Payload: []byte("sensor-payload-1234567890")}
	var buf [MaxFrameSize]byte
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := f.EncodeInto(buf[:]); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkDecodeInto(b *testing.B) {
	f := Frame{Seq: 1, MsgID: 2, Payload: []byte("sensor-payload-1234567890")}
	raw, _ := f.Encode()
	var dst Frame
	var payloadBuf [MaxPayload]byte
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if err := DecodeInto(raw, &dst, payloadBuf[:]); err != nil {
			b.Fatal(err)
		}
	}
}
