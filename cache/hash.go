package cache

import (
	"encoding/binary"
	"fmt"
	"hash/maphash"
)

// hashSeed is a random seed for consistent hashing within a process.
var hashSeed = maphash.MakeSeed()

// hashKey computes a hash for any comparable key.
// Type-switches for common types to avoid reflection/sprintf overhead.
func hashKey[K comparable](key K) uint64 {
	switch k := any(key).(type) {
	case string:
		return maphash.String(hashSeed, k)
	case int:
		var buf [8]byte
		binary.LittleEndian.PutUint64(buf[:], uint64(k))
		return maphash.Bytes(hashSeed, buf[:])
	case int64:
		var buf [8]byte
		binary.LittleEndian.PutUint64(buf[:], uint64(k))
		return maphash.Bytes(hashSeed, buf[:])
	case int32:
		var buf [4]byte
		binary.LittleEndian.PutUint32(buf[:], uint32(k))
		return maphash.Bytes(hashSeed, buf[:])
	case uint64:
		var buf [8]byte
		binary.LittleEndian.PutUint64(buf[:], k)
		return maphash.Bytes(hashSeed, buf[:])
	case uint32:
		var buf [4]byte
		binary.LittleEndian.PutUint32(buf[:], k)
		return maphash.Bytes(hashSeed, buf[:])
	case uint:
		var buf [8]byte
		binary.LittleEndian.PutUint64(buf[:], uint64(k))
		return maphash.Bytes(hashSeed, buf[:])
	default:
		return maphash.String(hashSeed, fmt.Sprintf("%v", k))
	}
}

// nextPowerOf2 returns the smallest power of 2 >= n.
func nextPowerOf2(n int) int {
	if n <= 1 {
		return 1
	}
	n--
	n |= n >> 1
	n |= n >> 2
	n |= n >> 4
	n |= n >> 8
	n |= n >> 16
	return n + 1
}
