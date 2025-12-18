package soa

import (
	"fmt"
	"math/rand"
	"testing"
	"unsafe"
)

func makeData(n int, errorEvery int) (HotSoA, []int32, []ErrorPayload) {
	h := HotSoA{
		TsUnixNanos:   make([]int64, n),
		UserID:        make([]uint64, n),
		LatencyMicros: make([]uint32, n),
		ServiceID:     make([]uint16, n),
	}

	errIdx := make([]int32, 0, n/errorEvery+1)
	errPayload := make([]ErrorPayload, 0, n/errorEvery+1)

	rng := rand.New(rand.NewSource(1))

	for i := 0; i < n; i++ {
		h.TsUnixNanos[i] = int64(1_700_000_000_000_000_000 + i)
		h.UserID[i] = rng.Uint64()
		h.LatencyMicros[i] = uint32(50 + (i % 2000))
		h.ServiceID[i] = uint16(i % 256)

		if i%errorEvery == 0 {
			errIdx = append(errIdx, int32(i))

			attrs := map[string]string{
				"route":          "/v1/items",
				"account_status": "active",
			}
			if i%(errorEvery*10) == 0 {
				attrs["account_status"] = "suspended"
			}

			errPayload = append(errPayload, ErrorPayload{
				Message: "panic: simulated error",
				Attrs:   attrs,
			})
		}
	}

	return h, errIdx, errPayload
}

func BenchmarkProcess(b *testing.B) {
	const (
		N          = 1_000_000
		ErrorEvery = 1_000 // 0.1% errors
	)

	h, errIdx, errPayload := makeData(N, ErrorEvery)

	// Element sizes
	szI64 := uintptr(unsafe.Sizeof(int64(0)))
	szU64 := uintptr(unsafe.Sizeof(uint64(0)))
	szU32 := uintptr(unsafe.Sizeof(uint32(0)))
	szU16 := uintptr(unsafe.Sizeof(uint16(0)))
	szI32 := uintptr(unsafe.Sizeof(int32(0)))
	szErrPayload := uintptr(unsafe.Sizeof(ErrorPayload{}))

	// Backing array bytes (hot columns)
	tsBytes := szI64 * uintptr(len(h.TsUnixNanos))
	userBytes := szU64 * uintptr(len(h.UserID))
	latBytes := szU32 * uintptr(len(h.LatencyMicros))
	svcBytes := szU16 * uintptr(len(h.ServiceID))
	hotBytes := tsBytes + userBytes + latBytes + svcBytes

	// Backing array bytes (error stream)
	errIdxBytes := szI32 * uintptr(len(errIdx))
	errPayloadBytes := szErrPayload * uintptr(len(errPayload))

	b.Logf("Hot columns elem sizes: ts=%dB user=%dB lat=%dB svc=%dB", szI64, szU64, szU32, szU16)
	b.Logf("Error stream elem sizes: errIdx=%dB errPayload=%dB", szI32, szErrPayload)

	b.Logf("Hot columns backing arrays:")
	b.Logf("  TsUnixNanos:   %d elems => %d bytes", len(h.TsUnixNanos), tsBytes)
	b.Logf("  UserID:        %d elems => %d bytes", len(h.UserID), userBytes)
	b.Logf("  LatencyMicros: %d elems => %d bytes", len(h.LatencyMicros), latBytes)
	b.Logf("  ServiceID:     %d elems => %d bytes", len(h.ServiceID), svcBytes)
	b.Logf("  HOT TOTAL:     %d bytes", hotBytes)

	b.Logf("Error stream backing arrays:")
	b.Logf("  errIdx:        %d elems => %d bytes", len(errIdx), errIdxBytes)
	b.Logf("  errPayload:    %d elems => %d bytes (structs only)", len(errPayload), errPayloadBytes)
	b.Logf("  ERROR TOTAL:   %d bytes (errIdx + errPayload structs)", errIdxBytes+errPayloadBytes)

	b.Logf("Total backing arrays: %d bytes (hot + error stream structs only)", hotBytes+errIdxBytes+errPayloadBytes)

	// Throughput reporting: focus on the hot scan footprint.
	b.SetBytes(int64(hotBytes))

	b.ResetTimer()

	var sink Result
	for i := 0; i < b.N; i++ {
		sink = Process(h, errIdx, errPayload)
	}

	if sink.Checksum == 42 {
		b.Logf("impossible: %v %s", sink, fmt.Sprint(errPayload[0]))
	}
}

