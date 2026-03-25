package enblock

import (
	"testing"
)

func TestNewRolling_EmptyBlock(t *testing.T) {
	r := NewRolling([]byte{})
	if r.Sum() != 0 {
		t.Errorf("empty block: expected sum 0, got %d", r.Sum())
	}
}

func TestNewRolling_SingleByte(t *testing.T) {
	r := NewRolling([]byte{0x42})
	// s1 = 0x42, s2 = 0x42
	// Sum = (s1 & 0xffff) | (s2 << 16) = 0x42 | (0x42 << 16) = 0x00420042
	want := uint32(0x00420042)
	if r.Sum() != want {
		t.Errorf("single byte: expected %#x, got %#x", want, r.Sum())
	}
}

func TestNewRolling_KnownBlock(t *testing.T) {
	// block = [1, 2, 3]
	// s1 after each: 1, 3, 6
	// s2 after each: 1, 4, 10
	// Sum = (6 & 0xffff) | (10 << 16) = 6 | 0x000a0000 = 0x000a0006
	r := NewRolling([]byte{1, 2, 3})
	want := uint32(0x000a0006)
	if r.Sum() != want {
		t.Errorf("known block: expected %#x, got %#x", want, r.Sum())
	}
}

func TestRoll_EquivalentToFreshChecksum(t *testing.T) {
	data := []byte("hello world, this is a test of the rolling checksum")
	blockSize := 8

	// Compute initial checksum for first block.
	r := NewRolling(data[:blockSize])

	// Roll through remaining bytes and compare to fresh checksums.
	for i := blockSize; i < len(data); i++ {
		rolled := r.Roll(data[i-blockSize], data[i])
		fresh := NewRolling(data[i-blockSize+1 : i+1]).Sum()
		if rolled != fresh {
			t.Errorf("position %d: rolled=%#x fresh=%#x", i, rolled, fresh)
		}
	}
}

func TestRoll_SameByteNoChange(t *testing.T) {
	block := []byte{0xAA, 0xBB, 0xCC}
	r := NewRolling(block)
	before := r.Sum()
	// Rolling out 0xAA and in 0xAA shifts the window but content changes:
	// new window is [0xBB, 0xCC, 0xAA] — sum should differ.
	after := r.Roll(0xAA, 0xAA)
	fresh := NewRolling([]byte{0xBB, 0xCC, 0xAA}).Sum()
	if after != fresh {
		t.Errorf("expected %#x, got %#x", fresh, after)
	}
	_ = before
}

func TestRoll_AllZeros(t *testing.T) {
	block := make([]byte, 16)
	r := NewRolling(block)
	if r.Sum() != 0 {
		t.Errorf("all-zero block should have sum 0, got %#x", r.Sum())
	}
	// Rolling zero out and zero in should remain zero.
	for i := 0; i < 8; i++ {
		got := r.Roll(0, 0)
		if got != 0 {
			t.Errorf("roll %d: expected 0, got %#x", i, got)
		}
	}
}

func TestSum_Overflow(t *testing.T) {
	// Use a large block of 0xFF bytes to exercise overflow paths.
	block := make([]byte, 64)
	for i := range block {
		block[i] = 0xFF
	}
	r := NewRolling(block)
	// Just verify it doesn't panic and the rolled value matches a fresh one.
	r.Roll(0xFF, 0x01)
	window := append(block[1:], 0x01)
	want := NewRolling(window).Sum()
	got := r.Sum()
	if got != want {
		t.Errorf("overflow block: expected %#x, got %#x", want, got)
	}
}

func TestFindBlockInput_ZeroValue(t *testing.T) {
	var f FindBlockInput
	if f.WeakHash != 0 {
		t.Error("zero value WeakHash should be 0")
	}
	for _, b := range f.StrongHash {
		if b != 0 {
			t.Error("zero value StrongHash should be all zeros")
			break
		}
	}
}

func TestFindBlockInput_Assignable(t *testing.T) {
	r := NewRolling([]byte("test block"))
	f := FindBlockInput{
		WeakHash:   r.Sum(),
		StrongHash: [16]byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16},
	}
	if f.WeakHash != r.Sum() {
		t.Error("WeakHash not stored correctly")
	}
}

// --- Benchmarks ---

func BenchmarkNewRolling_Small(b *testing.B) {
	block := []byte("hello world!!!!") // 15 bytes
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		NewRolling(block)
	}
}

func BenchmarkNewRolling_4KB(b *testing.B) {
	block := make([]byte, 4096)
	for i := range block {
		block[i] = byte(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		NewRolling(block)
	}
}

func BenchmarkRoll(b *testing.B) {
	block := make([]byte, 512)
	for i := range block {
		block[i] = byte(i * 3)
	}
	r := NewRolling(block)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r.Roll(byte(i), byte(i+1))
	}
}

func BenchmarkRollThroughStream(b *testing.B) {
	const blockSize = 512
	stream := make([]byte, blockSize+b.N)
	for i := range stream {
		stream[i] = byte(i * 7)
	}
	r := NewRolling(stream[:blockSize])
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r.Roll(stream[i], stream[i+blockSize])
	}
}
