package soa

// HotSoA stores hot fields as separate “columns” (Structure of Arrays).
// This makes scans pull only the fields they actually touch.
type HotSoA struct {
	TsUnixNanos   []int64
	UserID        []uint64
	LatencyMicros []uint32
	ServiceID     []uint16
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

// Process scans the hot columns; errors come as a sparse stream:
// errIdx is sorted event indices, errPayload aligns 1:1 with errIdx.
func Process(h HotSoA, errIdx []int32, errPayload []ErrorPayload) Result {
	var r Result

	p := 0
	nextErr := int32(-1)
	if len(errIdx) > 0 {
		nextErr = errIdx[0]
	}

	// Assume all hot columns have identical length.
	n := len(h.ServiceID)

	for i := 0; i < n; i++ {
		svc := h.ServiceID[i]
		r.EventsByService[uint8(svc)]++
		r.TotalLatencyMicros += uint64(h.LatencyMicros[i])

		r.Checksum ^= h.UserID[i] ^ uint64(svc)

		// Rare path: only when i hits the next error index.
		if int32(i) == nextErr {
			r.ErrorsByService[uint8(svc)]++

			ep := errPayload[p]

			if len(ep.Message) > 0 && ep.Message[0] == 'p' {
				r.Checksum ^= uint64(ep.Message[len(ep.Message)-1])
			}

			if ep.Attrs != nil {
				if status, ok := ep.Attrs["account_status"]; ok && status == "suspended" {
					r.SuspendedCount++
					r.Checksum ^= 0x9e3779b97f4a7c15
				}
			}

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

