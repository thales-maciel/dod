package oob

import (
	"fmt"
	"math/rand"
	"testing"
	"unsafe"
)

func makeData(n int, errorEvery int) ([]HotEvent, []int32, []ErrorPayload) {
	hot := make([]HotEvent, n)

	// Sparse error stream
	errIdx := make([]int32, 0, n/errorEvery+1)
	errPayload := make([]ErrorPayload, 0, n/errorEvery+1)

	rng := rand.New(rand.NewSource(1))

	for i := 0; i < n; i++ {
		// Hot data for everyone
		hot[i] = HotEvent{
			TsUnixNanos:   int64(1_700_000_000_000_000_000 + i),
			UserID:        rng.Uint64(),
			LatencyMicros: uint32(50 + (i % 2000)),
			ServiceID:     uint16(i % 256),
		}

		// Errors are rare and stored out-of-band.
		if i%errorEvery == 0 {
			errIdx = append(errIdx, int32(i))

			// Cold payload only exists for errors.
			msg := "panic: simulated error"

			attrs := map[string]string{
				"route":          "/v1/items",
				"account_status": "active",
			}
			// Even rarer: suspended accounts within errors.
			if i%(errorEvery*10) == 0 {
				attrs["account_status"] = "suspended"
			}

			errPayload = append(errPayload, ErrorPayload{
				Message: msg,
				Attrs:   attrs,
			})
		}
	}

	return hot, errIdx, errPayload
}

func BenchmarkProcess(b *testing.B) {
	const (
		N          = 1_000_000
		ErrorEvery = 1_000 // 0.1% errors
	)

	hot, errIdx, errPayload := makeData(N, ErrorEvery)

	hotSize := uintptr(unsafe.Sizeof(HotEvent{}))
	errIdxElem := uintptr(unsafe.Sizeof(int32(0)))
	errPayloadSize := uintptr(unsafe.Sizeof(ErrorPayload{}))

	hotBytes := hotSize * uintptr(len(hot))
	errIdxBytes := errIdxElem * uintptr(len(errIdx))
	errPayloadBytes := errPayloadSize * uintptr(len(errPayload))

	b.Logf("HotEvent size:        %d bytes", hotSize)
	b.Logf("Error index elem:     %d bytes", errIdxElem)
	b.Logf("ErrorPayload size:    %d bytes", errPayloadSize)
	b.Logf("Hot slice:            %d elems => %d bytes (backing array)", len(hot), hotBytes)
	b.Logf("Error index slice:    %d elems => %d bytes (backing array)", len(errIdx), errIdxBytes)
	b.Logf("Error payload slice:  %d elems => %d bytes (backing array)", len(errPayload), errPayloadBytes)
	b.Logf("Total backing arrays: %d bytes (hot + errIdx + errPayload structs only)",
		hotBytes+errIdxBytes+errPayloadBytes,
	)

	// We mainly scan hot; this makes the benchmark print MB/s for hot scanning.
	b.SetBytes(int64(hotBytes))

	b.ResetTimer()

	var sink Result
	for i := 0; i < b.N; i++ {
		sink = Process(hot, errIdx, errPayload)
	}

	// Keep things alive / prevent “too smart” elimination.
	if sink.Checksum == 42 {
		b.Logf("impossible: %v %s", sink, fmt.Sprint(errPayload[0]))
	}
}

