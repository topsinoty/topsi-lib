package test_test

import (
	"runtime"
	"testing"

	"go.bytecodealliance.org/cm"

	"github.com/topsinoty/topsi-lib/go/wire"
)

func Test_a_loop_of_import_calls_holds_only_the_result_it_is_taking(t *testing.T) {
	const (
		calls = 1000
		size  = 64 << 10
	)

	var stats runtime.MemStats

	for range calls {
		block := wire.Reallocate(nil, 0, 8, size)
		lowered := cm.OK[wire.Blob](cm.NewList((*uint8)(block), size))

		if _, err := wire.Take(lowered); err != nil {
			t.Fatal(err)
		}
	}

	runtime.GC()
	runtime.ReadMemStats(&stats)

	if stats.HeapAlloc > 16*size {
		t.Errorf("%d bytes still held after %d calls", stats.HeapAlloc, calls)
	}
}
