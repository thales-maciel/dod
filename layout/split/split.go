 package split

// Level is a tiny enum-like severity.
type Level uint8

const (
	LevelInfo Level = iota
	LevelWarn
	LevelError
)

const NoCold = int32(-1)

type HotEvent struct {
	TsUnixNanos   int64
	UserID        uint64
	LatencyMicros uint32
	ServiceID     uint16
	Level         Level

	ColdIdx int32 // index into cold slice (only meaningful for errors)
}

type ColdPayload struct {
	Message string
	Attrs   map[string]string
}

type SplitResult struct {
	TotalLatencyMicros uint64
	EventsByService    [256]uint64
	ErrorsByService    [256]uint64
	SuspendedHits      uint64
	Checksum           uint64
}

func ProcessSplit(hot []HotEvent, cold []ColdPayload) SplitResult {
	var r SplitResult

	for i := 0; i < len(hot); i++ {
		e := hot[i]

		r.EventsByService[uint8(e.ServiceID)]++
		r.TotalLatencyMicros += uint64(e.LatencyMicros)
		r.Checksum ^= e.UserID ^ uint64(e.ServiceID)

		if e.Level == LevelError && e.ColdIdx != NoCold {
			r.ErrorsByService[uint8(e.ServiceID)]++

			p := cold[e.ColdIdx]

			if len(p.Message) > 0 && p.Message[0] == 'p' {
				r.Checksum ^= uint64(p.Message[len(p.Message)-1])
			}

			if p.Attrs != nil {
				if status, ok := p.Attrs["account_status"]; ok && status == "suspended" {
					r.SuspendedHits++
					r.Checksum ^= 0x9e3779b97f4a7c15
				}
			}
		}
	}

	return r
}

