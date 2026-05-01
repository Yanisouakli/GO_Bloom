package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
)

type BloomFilter struct {
	m    uint64   // number of bits
	k    uint64   // number of hash functions
	n    uint64   // number of inserted elements
	bits []uint64 // bitset 64 bits per slot
}

func NewBloomFilter(n uint64, p float64) *BloomFilter {
	if n == 0 {
		n = 1
	}
	if p <= 0 || p >= 1 {
		p = 0.01
	}

	m := uint64(math.Ceil(-float64(n) * math.Log(p) / (math.Ln2 * math.Ln2)))

	k := uint64(math.Ceil((float64(m) / float64(n)) * math.Ln2))
	if k == 0 {
		k = 1
	}

	size := (m + 63) / 64

	return &BloomFilter{
		m:    m,
		k:    k,
		n:    0,
		bits: make([]uint64, size),
	}
}

func (bf *BloomFilter) Add(s string) {
	h1, h2 := bf.hashes(s)

	for i := uint64(0); i < bf.k; i++ {
		idx := (h1 + i*h2) % bf.m
		bf.setBit(idx)
	}
	bf.n++
}

func (bf *BloomFilter) Contains(s string) bool {
	h1, h2 := bf.hashes(s)

	for i := uint64(0); i < bf.k; i++ {
		idx := (h1 + i*h2) % bf.m
		if !bf.getBit(idx) {
			return false
		}
	}
	return true
}

func (bf *BloomFilter) setBit(i uint64) {
	word := i / 64
	bit := i % 64
	bf.bits[word] |= 1 << bit
}

func (bf *BloomFilter) getBit(i uint64) bool {
	word := i / 64
	bit := i % 64
	return (bf.bits[word] & (1 << bit)) != 0
}

func (bf *BloomFilter) hashes(s string) (uint64, uint64) {
	hash := sha256.Sum256([]byte(s))

	h1 := binary.BigEndian.Uint64(hash[0:8])
	h2 := binary.BigEndian.Uint64(hash[8:16])

	if h2 == 0 {
		h2 = 0x9e3779b97f4a7c15 // golden ratio constant
	}

	return h1 % bf.m, h2 % bf.m
}

func (bf *BloomFilter) FalsePositiveRate() float64 {
	return math.Pow(1-math.Exp(-float64(bf.k)*float64(bf.n)/float64(bf.m)), float64(bf.k))
}

func main() {
	bf := NewBloomFilter(1000, 0.01)

	bf.Add("yanis")
	bf.Add("john")

	fmt.Println("yanis:", bf.Contains("yanis"))
	fmt.Println("mike:", bf.Contains("mike"))

	fmt.Printf("Estimated FP rate: %.5f\n", bf.FalsePositiveRate())
}
