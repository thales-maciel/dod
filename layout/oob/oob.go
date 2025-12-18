package oob

type Level uint8

const (
	LevelInfo Level = iota
	LevelWarn
	LevelError
)

type HotEvent struct {
	TsUnixNanos   int64
	UserID        uint64
	LatencyMicros uint32
	ServiceID     uint16
}

type ErrorPayload struct {
	Message string
	Attrs   map[string]string
}

type Result struct {
	TotalLatencyMicros uint64
	EventsByService    [256]uint64
	ErrorsByService    [256]uint64
	SuspendedCount     uint64
	Checksum           uint64
}

// Process scans hot events. Errors are provided out-of-band as a sparse stream:
// errIdx contains sorted event indices, and errPayload aligns 1:1 with errIdx.
func Process(hot []HotEvent, errIdx []int32, errPayload []ErrorPayload) Result {
	var r Result

	// p points at the "next error event" in errIdx.
	p := 0
	nextErr := int32(-1)
	if len(errIdx) > 0 {
		nextErr = errIdx[0]
	}

	for i := 0; i < len(hot); i++ {
		e := hot[i]

		// Hot-path: always-on scan work
		r.EventsByService[uint8(e.ServiceID)]++
		r.TotalLatencyMicros += uint64(e.LatencyMicros)
		r.Checksum ^= e.UserID ^ uint64(e.ServiceID)

		// Rare-path: only when this event index matches the next error index.
		if int32(i) == nextErr {
			r.ErrorsByService[uint8(e.ServiceID)]++

			ep := errPayload[p]

			if len(ep.Message) > 0 && ep.Message[0] == 'p' { // "panic: ..."
				r.Checksum ^= uint64(ep.Message[len(ep.Message)-1])
			}

			if ep.Attrs != nil {
				if status, ok := ep.Attrs["account_status"]; ok && status == "suspended" {
					r.SuspendedCount++
					r.Checksum ^= 0x9e3779b97f4a7c15
				}
			}

			// Advance error pointer
			p++
			if p < len(errIdx) {
				nextErr = errIdx[p]
			} else {
				nextErr = -1
			}
		}
	}

	return r
}

