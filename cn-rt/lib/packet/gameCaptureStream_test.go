package packet

import (
	"bytes"
	"testing"
	"time"
)

// A regular frame with one byte element. No player data or capture required.
func captureTestFrame(value byte) []byte {
	return []byte{0x30, 23, 0, 0, 0, 3, 0, 0, 0x52, 0x6c,
		0, 0, 0, 0, 0, 0, 0, 1, 2, 1, 0, 1, value}
}

func TestRoamingCapturePreservesActiveStream(t *testing.T) {
	var s gameCaptureStream
	at := time.Unix(10, 0)
	var got []byte
	push := func(flow string, seq uint32, data []byte) {
		t.Helper()
		parts, switched := s.push(flow, seq, data, at, at)
		if switched || (flow != "game" && len(parts) != 0) {
			t.Fatalf("unverified flow %q replaced the session", flow)
		}
		for _, p := range parts {
			if p.gapBefore || p.relSeq != 100+uint32(len(got)) {
				t.Fatalf("lost TCP continuity at %d: %+v", len(got), p)
			}
			got = append(got, p.data...)
		}
	}
	first, next := captureTestFrame(1), captureTestFrame(2)
	aux := []byte{0x55, 0x21, 0, 0x35, 0, 0, 0, 0, 0}
	push("game", 100, first)
	push("game", 123, next[:4])
	push("other", 514, aux)
	push("game", 134, next[11:])
	push("other", 523, make([]byte, 48))
	push("ping", 900, []byte{0x88, 10, 0, 0, 0, 1, 1, 2, 3, 4})
	push("bad", 10, append(captureTestFrame(3)[:21], 0xff, 3))
	push("game", 134, next[11:])
	push("game", 127, next[4:11])
	push("game", 123, next)
	if !bytes.Equal(got, append(first, next...)) || s.baseSeq != 100 {
		t.Fatalf("bad reassembly across auxiliary traffic: %x", got)
	}
}

func TestRoamingCaptureConfirmsHandoffOnce(t *testing.T) {
	var s gameCaptureStream
	at := time.Unix(10, 0)
	frame := captureTestFrame(1)
	s.push("old", 30, frame, at, at)
	s.push("old", 90, []byte("unfilled gap"), at, at)
	// The first four bytes of a real header are not a handshake. The old
	// socket can continue to supply complete packets until the new one is ready.
	if parts, changed := s.push("new", 800, frame[:4], at, at); len(parts) != 0 || changed {
		t.Fatal("switched on an incomplete header")
	}
	frame[0] = 0 // Simulate reuse of the capture driver buffer.
	if parts, changed := s.push("old", 53, captureTestFrame(2), at, at); len(parts) != 1 || changed {
		t.Fatal("old active stream was reset early")
	}
	s.push("new", 810, frame[10:], at, at)
	parts, changed := s.push("new", 804, frame[4:10], at.Add(time.Second), at.Add(time.Second))
	var got []byte
	for _, p := range parts {
		got = append(got, p.data...)
	}
	if !changed || !bytes.Equal(got, captureTestFrame(1)) || !parts[0].at.Equal(at) || !parts[0].observedAt.Equal(at) || s.baseSeq != 800 {
		t.Fatalf("handoff dropped or altered the first frame: %x", got)
	}
	if parts, changed := s.push("old", 76, captureTestFrame(3), at, at); len(parts) != 0 || changed {
		t.Fatal("late old packet reopened a retired session")
	}
	if parts, changed := s.push("new", 823, captureTestFrame(4), at, at); len(parts) != 1 || changed {
		t.Fatal("new session was not retained")
	}
	if parts := s.tcp.finish(); len(parts) != 0 {
		t.Fatal("old pending data leaked into the new session")
	}
	s.syn("old")
	if parts, changed := s.push("old", 4000, captureTestFrame(5), at, at); len(parts) != 1 || !changed {
		t.Fatal("fresh connection could not reuse retired endpoints")
	}
	s.syn("old")
	if parts, changed := s.push("old", 5000, captureTestFrame(6), at, at); len(parts) != 1 || !changed {
		t.Fatal("reconnect with the same endpoints did not start a new session")
	}
}

func TestCaptureStartsInTruncatedSnapshot(t *testing.T) {
	var s gameCaptureStream
	at := time.Unix(20, 0)
	// Interior bytes can look like a multi-megabyte normal frame or a 64 KiB
	// short control packet. Missing earlier segments will never arrive.
	for i, prefix := range [][]byte{{0, 0, 0x32, 0x30, 0, 0}, {0, 0, 0, 1, 0, 1}} {
		data := make([]byte, 1436)
		copy(data, prefix)
		if parts, changed := s.push("game", uint32(2000*i), data, at, at); len(parts) != 0 || changed {
			t.Fatal("locked onto a truncated snapshot")
		}
	}
	// A connection preamble, split headers and stray control traffic must
	// not stall the first ordinary frame or create spurious sessions.
	s.push("game", 5000, []byte{1, 2, 3, 4}, at, at)
	s.push("game", 5004, []byte{0x88, 7, 0, 0, 0, 0, 6}, at, at)
	want := captureTestFrame(7)
	parts, changed := s.push("game", 5011, want, at, at)
	if changed || len(parts) != 1 || !bytes.Equal(parts[0].data, want) || s.baseSeq != 5011 {
		t.Fatalf("did not recover at the first complete game frame: %+v", parts)
	}
}
