package base

type Level uint8

const (
	LevelInfo Level = iota
	LevelWarn
	LevelError
)

type LogEvent struct {
	TsUnixNanos  int64
	LatencyMicros uint32
	ServiceID    uint16
	Level        Level
	UserID       uint64

	Message string
	Attrs   map[string]string
}

type Result struct {
	TotalLatencyMicros uint64
	EventsByService    [256]uint64
	ErrorsByService    [256]uint64
	SuspendedHits      uint64
	Checksum           uint64
}

func ProcessBaseline(events []LogEvent) Result {
	var r Result

	for i := 0; i < len(events); i++ {
		e := events[i]

		r.EventsByService[uint8(e.ServiceID)]++
		r.TotalLatencyMicros += uint64(e.LatencyMicros)
		r.Checksum ^= e.UserID ^ uint64(e.ServiceID)

		if e.Level == LevelError {
			r.ErrorsByService[uint8(e.ServiceID)]++

			if len(e.Message) > 0 && e.Message[0] == 'p' {
				r.Checksum ^= uint64(e.Message[len(e.Message)-1])
			}

			if e.Attrs != nil {
				if status, ok := e.Attrs["account_status"]; ok && status == "suspended" {
					r.SuspendedHits++
					r.Checksum ^= 0x9e3779b97f4a7c15
				}
			}
		}
	}

	return r
}

