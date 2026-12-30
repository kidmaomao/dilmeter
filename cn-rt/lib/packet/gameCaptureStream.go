package packet

import (
	"encoding/binary"
	"errors"
	"io"
	"time"
)

// A roaming filter can see several sockets at once. Only a complete game
// message on a new socket may replace the current TCP stream and its epoch.
// Keep unconfirmed bytes out of both the active reorder queue and the parser.
type gameCaptureStream struct {
	active, previous string
	restarted        bool
	baseSeq          uint32
	tcp              tcpStreamBuffer
	probes           map[string]*gameFlowProbe
}

type gameFlowProbe struct {
	tcp   tcpStreamBuffer
	parts []gamePacketPayload
	data  []byte
	bytes int
}

const (
	maxGameFlowProbes = 4
	// The control packets used for discovery carry at most a 32-bit
	// heartbeat. Arbitrary bytes inside snapshots can look like much
	// larger short frames, which lack an inner length to cross-check.
	maxProbeControlSize = 6 + 4
)

var errNotGameFrame = errors.New("not a game frame")

func (s *gameCaptureStream) syn(flow string) {
	delete(s.probes, flow)
	if flow == s.active {
		s.restarted = true
		s.tcp = tcpStreamBuffer{}
	}
	if flow == s.previous {
		s.previous = ""
	}
}

// During discovery a capture can start inside a large snapshot. Check the
// inner message length before waiting for a potentially bogus outer length.
// Once synchronized, the usual packet parser handles every subsequent byte.
func probeGameFrame(data []byte, initial bool) error {
	// A heartbeat is enough to start on a quiet map, but cannot replace a
	// running session. A regular message may follow it in the same segment.
	for len(data) >= 6 && (data[5] == 1 || data[5] == 2) {
		n := int(le.Uint32(data[1:5]))
		if n < 6 || n > maxProbeControlSize {
			return errNotGameFrame
		}
		if len(data) < n {
			return io.EOF
		}
		if initial {
			return nil
		}
		data = data[n:]
		if len(data) == 0 {
			return errNotGameFrame
		}
	}
	if len(data) < 6 {
		return io.EOF
	}
	n := int(le.Uint32(data[1:5]))
	if n < 21 || n > maxGamePacketSize || data[5] > 4 {
		return errNotGameFrame
	}
	// 6-byte header, opcode, entity ID, then the variable-length message
	// size, element count and a reserved byte.
	if len(data) < 21 {
		return io.EOF
	}
	header := data[18:min(n, len(data))]
	size, a := binary.Uvarint(header)
	if a == 0 && len(data) < n {
		return io.EOF
	}
	if a <= 0 {
		return errNotGameFrame
	}
	count, b := binary.Uvarint(header[a:])
	if b == 0 && len(data) < n {
		return io.EOF
	}
	remaining := n - 18 - a
	if b <= 0 || b+1 > remaining || count > uint64((remaining-b-1)/2) ||
		(size != uint64(remaining) && size != uint64(remaining-b-1)) {
		return errNotGameFrame
	}
	if len(data) < n {
		return io.EOF
	}
	msg, _, err := parseGamePacket(data, time.Time{})
	if err != nil || msg.Op == 0 {
		return errNotGameFrame
	}
	return nil
}

func (s *gameCaptureStream) push(flow string, seq uint32, data []byte, at, observedAt time.Time) ([]gamePacketPayload, bool) {
	if len(data) == 0 {
		return nil, false
	}
	if flow == s.active && !s.restarted {
		return s.tcp.pushObserved(seq, data, at, observedAt), false
	}
	if flow == s.previous && flow != s.active {
		// Ignore late segments from the socket just replaced. A new SYN
		// allows the endpoints to be reused by a later connection.
		return nil, false
	}

	probe := s.probes[flow]
	if probe == nil {
		probe = &gameFlowProbe{}
	}
	probe.bytes += len(data)
	parts := probe.tcp.pushObserved(seq, data, at, observedAt)
	for _, part := range parts {
		probe.parts = append(probe.parts, part)
		probe.data = append(probe.data, part.data...)
	}
	err := probeGameFrame(probe.data, s.active == "")
	if err == io.EOF && probe.bytes < maxGamePacketSize && len(probe.parts)+len(probe.tcp.pending) < maxPendingTCPSegments {
		if s.probes == nil {
			s.probes = make(map[string]*gameFlowProbe)
		}
		// Bound provisional state even on a broad diagnostic filter.
		if len(s.probes) >= maxGameFlowProbes && s.probes[flow] == nil {
			var oldest string
			for key, candidate := range s.probes {
				if oldest == "" || candidate.parts[0].at.Before(s.probes[oldest].parts[0].at) {
					oldest = key
				}
			}
			delete(s.probes, oldest)
		}
		s.probes[flow] = probe
		return nil, false
	}
	delete(s.probes, flow)
	if err != nil {
		// A four-byte handshake or a truncated capture prefix can precede
		// the first clean segment. Try that boundary once on its own.
		if len(probe.parts) > 1 {
			return s.push(flow, seq, data, at, observedAt)
		}
		return nil, false
	}

	switched := s.active != ""
	s.previous, s.active, s.restarted = s.active, flow, false
	s.baseSeq, s.tcp = probe.parts[0].relSeq, probe.tcp
	clear(s.probes)
	return probe.parts, switched
}
