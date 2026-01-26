package compute_test

import (
	"math/rand"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/grafana/loki/v3/pkg/columnar"
	"github.com/grafana/loki/v3/pkg/columnar/columnartest"
	"github.com/grafana/loki/v3/pkg/compute"
	"github.com/grafana/loki/v3/pkg/memory"
)

func TestNot(t *testing.T) {
	t.Run("invalid scalar kind", func(t *testing.T) {
		var alloc memory.Allocator

		res, err := compute.Not(&alloc, new(columnar.NullScalar))
		require.Error(t, err, "invalid function call should result in an error")
		require.Nil(t, res, "invalid function call should not result in a datum")
	})

	t.Run("invalid array kind", func(t *testing.T) {
		var alloc memory.Allocator

		res, err := compute.Not(&alloc, new(columnar.UTF8))
		require.Error(t, err, "invalid function call should result in an error")
		require.Nil(t, res, "invalid function call should not result in a datum")
	})

	t.Run("scalar", func(t *testing.T) {
		tt := []struct {
			name   string
			input  *columnar.BoolScalar
			expect *columnar.BoolScalar
		}{
			{
				name:   "true",
				input:  &columnar.BoolScalar{Value: true},
				expect: &columnar.BoolScalar{Value: false},
			},
			{
				name:   "false",
				input:  &columnar.BoolScalar{Value: false},
				expect: &columnar.BoolScalar{Value: true},
			},
			{
				name:   "null",
				input:  &columnar.BoolScalar{Null: true},
				expect: &columnar.BoolScalar{Null: true},
			},
		}

		for _, tc := range tt {
			t.Run(tc.name, func(t *testing.T) {
				var alloc memory.Allocator

				actual, err := compute.Not(&alloc, tc.input)
				require.NoError(t, err)
				columnartest.RequireDatumsEqual(t, tc.expect, actual)
			})
		}
	})

	t.Run("array", func(t *testing.T) {
		var alloc memory.Allocator

		var (
			input  = columnartest.Array(t, columnar.KindBool, &alloc, true, nil, false)
			expect = columnartest.Array(t, columnar.KindBool, &alloc, false, nil, true)
		)

		actual, err := compute.Not(&alloc, input)
		require.NoError(t, err)
		columnartest.RequireDatumsEqual(t, expect, actual)
	})

	t.Run("fully valid array", func(t *testing.T) {
		var alloc memory.Allocator

		var (
			input  = columnartest.Array(t, columnar.KindBool, &alloc, true, false, true, false)
			expect = columnartest.Array(t, columnar.KindBool, &alloc, false, true, false, true)
		)

		actual, err := compute.Not(&alloc, input)
		require.NoError(t, err)
		columnartest.RequireDatumsEqual(t, expect, actual)
	})
}

func BenchmarkNot_Array(b *testing.B) {
	var (
		alloc memory.Allocator

		validity = memory.MakeBitmap(&alloc, 8192)
		values   = memory.MakeBitmap(&alloc, 8192)
	)

	rnd := rand.New(rand.NewSource(0))
	for range 8192 {
		validity.Append(rnd.Intn(2) == 1)
		values.Append(rnd.Intn(2) == 1)
	}

	input := columnar.MakeBool(values, validity)

	tempAlloc := memory.MakeAllocator(&alloc)
	for b.Loop() {
		tempAlloc.Reclaim()

		_, _ = compute.Not(tempAlloc, input)
	}

	b.SetBytes(int64(validity.Len())/8 + int64(values.Len())/8)
	b.ReportMetric(float64(validity.Len()*b.N)/b.Elapsed().Seconds(), "values/s")
}
