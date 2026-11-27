// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package codecutils

import (
	"math"
	"strings"
	"unsafe"

	"github.com/go-openapi/go-yaml/internal/nocopy"
)

// Arena holds the strings a decode hands back, copied out of the document and
// boxed in bulk.
//
// The parse never copies: nocopy.String turns the document into a string once
// and every token's Value is a slice of it, so a decoded string used to point
// into the caller's bytes. One key kept out of a 100 MB file then held all
// 100 MB, and a Decoder reading from an io.Reader held the buffer it read.
// Clone gives the caller memory the document does not own.
//
// Copying each string on its own would cost two allocations instead of one: the bytes, then the interface header.
// The Arena allocates both in chunks.
// Its owned strings therefore cost fewer allocations than the windows into the document did.
// A live string pins its chunk, 8 KB at most, and not the document.
// A string longer than 2 KB gets an allocation of its own.
type Arena struct {
	text   []byte
	strs   slab[string]
	uints  slab[uint64]
	ints   slab[int64]
	floats slab[float64]
	seqs   slab[[]any]
}

const (
	// arenaChunk sets the size of one text allocation: 8 KB.
	arenaChunk = 8 << 10
	// arenaBig sets the length above which a string gets an allocation of its own: 2 KB.
	// A longer string would leave little of a chunk free.
	arenaBig = arenaChunk / 4
	// arenaSlab sets the number of string headers boxed by one allocation.
	arenaSlab = 256
)

// Clone returns s copied into memory the arena owns.
func (a *Arena) Clone(s string) string {
	switch {
	case len(s) == 0:
		return ""
	case len(s) > arenaBig:
		return strings.Clone(s)
	}

	if cap(a.text)-len(a.text) < len(s) {
		a.text = make([]byte, 0, arenaChunk)
	}
	at := len(a.text)
	a.text = append(a.text, s...)

	// The chunk is never appended past its capacity, so the bytes just written
	// stay where they are and the string keeps reading them.
	return nocopy.String(a.text[at:len(a.text)])
}

// stringProto carries the type word of an any holding a string. Box copies that
// word rather than fabricating one.
var stringProto any = "proto"

// uint64Proto, int64Proto, float64Proto and seqProto carry the type words BoxInteger, BoxFloat and BoxSeq copy.
var (
	uint64Proto  any = uint64(0)
	int64Proto   any = int64(0)
	float64Proto any = float64(0)
	seqProto     any = []any(nil)
)

// eface mirrors the layout of an empty interface value: a pointer to the type of the held value,
// then a pointer to the value.
type eface struct {
	typ  unsafe.Pointer
	data unsafe.Pointer
}

// Box returns s as an any.
//
// Writing "any(s)" calls runtime.convTstring, which allocates 16 bytes for the
// string header every time -- 31,458 of them for citm_catalog. This appends to
// a slab of headers instead and points the interface at the one just written,
// so 256 strings are boxed by one allocation. The result is an ordinary
// interface value: it type-asserts, compares and reflects like any other.
//
// The slab is kept alive by the interfaces pointing into it, so a slab whose
// strings are all dropped is collected like anything else.
func (a *Arena) Box(s string) any {
	return a.strs.box(stringProto, s)
}

// BoxInteger returns the integer of magnitude u as an any, the way
// [token.ParseInteger] types it: a uint64 where it is not negative, an int64
// where it is. Boxing either calls runtime.convT64, which allocates 8 bytes for
// a value past 255; this takes a slab slot instead, as Box does for a string.
// A value up to 255 is boxed by the runtime, which allocates nothing for it.
func (a *Arena) BoxInteger(u uint64, negative bool) any {
	switch {
	case !negative || u == 0:
		if u <= smallInteger {
			return u
		}

		return a.uints.box(uint64Proto, u)
	case u == 1<<63:
		return a.ints.box(int64Proto, math.MinInt64)
	case u <= smallInteger:
		return -int64(u)
	default:
		return a.ints.box(int64Proto, -int64(u))
	}
}

// BoxFloat returns f as an any, from a slab slot as Box does for a string.
func (a *Arena) BoxFloat(f float64) any {
	return a.floats.box(float64Proto, f)
}

// BoxSeq returns seq as an any. Boxing a slice calls runtime.convTslice, which
// allocates its 24-byte header; this takes a slab slot instead, as Box does for a
// string. The slice's elements are not copied.
func (a *Arena) BoxSeq(seq []any) any {
	return a.seqs.box(seqProto, seq)
}

// smallInteger is the largest value the runtime boxes without allocating.
const smallInteger = 255

// slab holds values boxed in bulk: one allocation for arenaSlab of them.
type slab[T any] []T

// box appends v to the slab and returns an interface pointing at it, with the
// type word copied from proto, an any holding a T.
//
// The slab is never appended past its capacity, so a slot never moves, and the
// interfaces pointing into it keep it alive.
func (s *slab[T]) box(proto any, v T) any {
	if len(*s) == cap(*s) {
		*s = make([]T, 0, arenaSlab)
	}
	*s = append(*s, v)

	out := proto
	(*eface)(unsafe.Pointer(&out)).data = unsafe.Pointer(&(*s)[len(*s)-1])

	return out
}

// Value returns s as an any, copied out of the document.
func (a *Arena) Value(s string) any {
	return a.Box(a.Clone(s))
}
