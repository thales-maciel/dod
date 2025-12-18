package base

import (
	"math/rand"
	"testing"
	"unsafe"
)

func makeEvents(n int, errorEvery int) []LogEvent {
	events := make([]LogEvent, n)

	// Fixed seed for stable benchmarks.
	rng := rand.New(rand.NewSource(1))

	for i := 0; i < n; i++ {
		level := LevelInfo
		if i%97 == 0 {
			level = LevelWarn
		}
		if i%errorEvery == 0 {
			level = LevelError
		}

		msg := "ok"
		ng := rng.Uint64()
		attrs := map[string]string(nil)

		if level == LevelError {
			// Cold payload: only on errors.
			// Make some subset "suspended" to simulate an extra check.
			msg = "panic: simulated error"
			attrs = map[string]string{
				"route":          "/v1/items",
				"account_status": "active",
			}
			if i% (errorEvery*10) == 0 { // rarer within errors
				attrs["account_status"] = "suspended"
			}
		} else if i%13 == 0 {
			msg = "request processed"
		}

		events[i] = LogEvent{
			TsUnixNanos:  int64(1_700_000_000_000_000_000 + i), // fake-ish, monotonic-ish
			LatencyMicros: uint32(50 + (i % 2000)),
			ServiceID:    uint16(i % 256),
			Level:        level,
			UserID:       ng,

			Message: msg,
			Attrs:   attrs,
		}
	}

	return events
}

func BenchmarkProcess(b *testing.B) {
	const (
		N          = 1_000_000
		ErrorEvery = 1_000 // 0.1% errors
	)

	events := makeEvents(N, ErrorEvery)

	structSize := uintptr(unsafe.Sizeof(LogEvent{}))
	arrayBytes := structSize * uintptr(len(events))

	b.Logf("Struct size: %d bytes", structSize)
	b.Logf("Elements   : %d elements", len(events))
	b.Logf("Input size : %d bytes", arrayBytes)

	// Shows MB/s in output (bytes processed per op).
	b.SetBytes(int64(arrayBytes))
	b.ResetTimer()

	var sink Result
	for i := 0; i < b.N; i++ {
		sink = ProcessBaseline(events)
	}

	// Keep result alive.
	if sink.Checksum == 42 {
		b.Logf("impossible: %v", sink)
	}
}

