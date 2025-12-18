package split

import (
	"fmt"
	"math/rand"
	"testing"
	"unsafe"
)

func makeSplitEvents(n int, errorEvery int) ([]HotEvent, []ColdPayload) {
	hot := make([]HotEvent, n)
	cold := make([]ColdPayload, 0, n/errorEvery+1)

	rng := rand.New(rand.NewSource(1))

	for i := 0; i < n; i++ {
		level := LevelInfo
		if i%97 == 0 {
			level = LevelWarn
		}
		if i%errorEvery == 0 {
			level = LevelError
		}

		coldIdx := int32(NoCold)

		if level == LevelError {
			// Only errors get a cold payload entry.
			msg := "panic: simulated error"
			attrs := map[string]string{
				"route":          "/v1/items",
				"account_status": "active",
			}
			if i%(errorEvery*10) == 0 { // rarer within errors
				attrs["account_status"] = "suspended"
			}

			coldIdx = int32(len(cold))
			cold = append(cold, ColdPayload{
				Message: msg,
				Attrs:   attrs,
			})
		}

		hot[i] = HotEvent{
			TsUnixNanos:   int64(1_700_000_000_000_000_000 + i),
			UserID:        rng.Uint64(),
			LatencyMicros: uint32(50 + (i % 2000)),
			ServiceID:     uint16(i % 256),
			Level:         level,
			ColdIdx:       coldIdx,
		}
	}

	return hot, cold
}

func BenchmarkProcess(b *testing.B) {
	const (
		N          = 1_000_000
		ErrorEvery = 1_000 // 0.1% errors
	)

	hot, cold := makeSplitEvents(N, ErrorEvery)

	hotSize := uintptr(unsafe.Sizeof(HotEvent{}))
	coldSize := uintptr(unsafe.Sizeof(ColdPayload{}))

	hotBytes := hotSize * uintptr(len(hot))
	coldBytes := coldSize * uintptr(len(cold))

	b.Logf("HotEvent size:    %d bytes", hotSize)
	b.Logf("ColdPayload size:%d bytes", coldSize)
	b.Logf("Hot slice:       %d elements => %d bytes (backing array)", len(hot), hotBytes)
	b.Logf("Cold slice:      %d elements => %d bytes (backing array)", len(cold), coldBytes)
	b.Logf("Total backing:   %d bytes (hot+cold structs only)", hotBytes+coldBytes)

	// Throughput measurement for the hot scan primarily.
	b.SetBytes(int64(hotBytes))

	b.ResetTimer()

	var sink SplitResult
	for i := 0; i < b.N; i++ {
		sink = ProcessSplit(hot, cold)
	}

	if sink.Checksum == 42 {
		b.Logf("impossible: %v %s", sink, fmt.Sprint(cold[0]))
	}
}

