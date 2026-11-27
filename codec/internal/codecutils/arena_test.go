// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package codecutils

import (
	"runtime"
	"strings"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-openapi/go-yaml/token"
)

// TestArenaBoxHoldsWhatItWasGiven checks the hand-built interface behaves like
// one the compiler made: it asserts, compares and keys a map.
func TestArenaBoxHoldsWhatItWasGiven(t *testing.T) {
	var a Arena

	want := make([]string, 0, 3*arenaSlab)
	got := make([]any, 0, 3*arenaSlab)
	for i := range 3 * arenaSlab {
		s := string(rune('a'+i%26)) + string(rune('0'+i%10)) + strings.Repeat("x", i%64)
		want = append(want, s)
		got = append(got, a.Value(s))
	}

	// The interface points into a slab the arena no longer holds, so the
	// collector has to keep that slab alive on the strength of the interface
	// alone. Dropping the arena and collecting twice checks that it does.
	a = Arena{}
	runtime.GC()
	runtime.GC()

	m := map[any]int{}
	for i, v := range got {
		s, ok := v.(string)
		require.Truef(t, ok, "%d: holds %T, not a string", i, v)
		require.Equalf(t, want[i], s, "%d", i)
		assert.Truef(t, v == any(want[i]), "%d: does not compare equal to the same string", i)
		m[v] = i
	}
	assert.Len(t, m, len(got), "boxed strings key a map, one entry each")
}

// TestBoxIntegerTypesAsParseIntegerDoes checks that a number boxed from a slab is the value token.ParseInteger
// returns for the same text: the Go type and the value, at the edges of the runtime's free boxing and of int64.
func TestBoxIntegerTypesAsParseIntegerDoes(t *testing.T) {
	var a Arena
	for _, text := range []string{
		"0", "-0", "1", "255", "256", "-255", "-256", "4294967296", "-4294967296",
		"9223372036854775807", "9223372036854775808", "-9223372036854775808", "18446744073709551615",
	} {
		want, ok := token.ParseInteger(text, token.IntegerType)
		require.Truef(t, ok, "%s", text)
		u, negative, ok := token.ParseWholeNumber(text, token.IntegerType)
		require.Truef(t, ok, "%s", text)

		got := a.BoxInteger(u, negative)
		assert.Equalf(t, want, got, "%s", text)
		assert.IsTypef(t, want, got, "%s", text)
	}
}

// TestBoxedValuesStayPutAcrossSlabs fills more than one slab and reads every value back: a slot never moves.
func TestBoxedValuesStayPutAcrossSlabs(t *testing.T) {
	var a Arena
	boxed := make([]any, 0, 3*arenaSlab)
	for i := range 3 * arenaSlab {
		boxed = append(boxed, a.BoxFloat(float64(i)+0.5), a.BoxInteger(uint64(1000+i), i%2 == 0))
	}
	for i := range 3 * arenaSlab {
		assert.InDelta(t, float64(i)+0.5, boxed[2*i], 0)
		if i%2 == 0 {
			assert.Equal(t, -int64(1000+i), boxed[2*i+1])
		} else {
			assert.Equal(t, uint64(1000+i), boxed[2*i+1])
		}
	}
}

// TestBoxSeqHoldsTheSlice checks that a slice boxed from a slab asserts back to the same slice.
func TestBoxSeqHoldsTheSlice(t *testing.T) {
	var a Arena
	seq := []any{"a", uint64(1)}
	boxed := a.BoxSeq(seq)

	got, ok := boxed.([]any)
	require.True(t, ok)
	assert.Equal(t, seq, got)
	assert.Same(t, &seq[0], &got[0], "the elements are not copied")
	assert.Equal(t, []any{}, a.BoxSeq([]any{}), "an empty sequence stays non-nil")
}
