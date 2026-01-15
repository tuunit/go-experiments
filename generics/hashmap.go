package main

import "fmt"

type HashMap[K comparable, V any] struct {
	buckets  [][]*entry[K, V]
	capacity uint64
	size     uint64
}

type entry[K comparable, V any] struct {
	key   K
	value V
}

func NewHashMap[K comparable, V any](capacity uint64) *HashMap[K, V] {
	return &HashMap[K, V]{
		buckets:  make([][]*entry[K, V], capacity),
		capacity: capacity,
		size:     0,
	}
}

func (hm *HashMap[K, V]) Put(key K, value V) {
	hash := hm.hash(key)
	bucket := hm.buckets[hash]

	if len(bucket) == 0 {
		bucket = make([]*entry[K, V], hm.capacity)
		hm.buckets[hash] = bucket
	}

	emptyIndex := -1

	for index := range bucket {
		// Use first available empty slot
		if bucket[index] == nil {
			if emptyIndex == -1 {
				emptyIndex = index
			}
			continue
		}

		// Replace value of existing
		if bucket[index].key == key {
			bucket[index].value = value
			hm.size++
			return
		}
	}

	if emptyIndex != -1 {
		hm.buckets[hash][emptyIndex] = &entry[K, V]{
			key, value,
		}
		hm.size++
		return
	}

	// Extend bucket size if no space left
	bucketSize := uint64(len(bucket))
	newBucket := make([]*entry[K, V], bucketSize+hm.capacity)
	copy(newBucket[:], bucket[:])
	hm.buckets[hash] = newBucket

	hm.buckets[hash][bucketSize] = &entry[K, V]{
		key, value,
	}
	hm.size++
}

func (hm *HashMap[K, V]) Get(key K) (value *V, ok bool) {
	hash := hm.hash(key)

	bucket := hm.buckets[hash]

	if len(bucket) == 0 {
		return nil, false
	}

	for index := range bucket {
		if bucket[index] != nil && bucket[index].key == key {
			return &bucket[index].value, true
		}
	}

	return nil, false
}

func (hm *HashMap[K, V]) Delete(key K) {
	hash := hm.hash(key)

	bucket := hm.buckets[hash]

	if len(bucket) == 0 {
		return
	}

	for index := range bucket {
		if bucket[index] != nil && bucket[index].key == key {
			bucket[index] = nil
			hm.size--
			return
		}
	}
}

func (hm *HashMap[K, V]) Contains(key K) bool {
	hash := hm.hash(key)

	bucket := hm.buckets[hash]

	if len(bucket) == 0 {
		return false
	}

	for index := range bucket {
		if bucket[index] != nil && bucket[index].key == key {
			return true
		}
	}

	return false
}

func (hm *HashMap[K, V]) Size() uint64 {
	return hm.size
}

func (hm *HashMap[K, V]) IsEmpty() bool {
	return hm.size == 0
}

func (hm *HashMap[K, V]) Clear() {
	hm.buckets = make([][]*entry[K, V], hm.capacity)
	hm.size = 0
}

func (hm *HashMap[K, V]) hash(key K) uint64 {
	sum := uint64(len(fmt.Sprintf("%v", key)))
	return sum % hm.capacity
}
