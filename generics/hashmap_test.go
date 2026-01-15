package main

import (
	"testing"
)

func TestHashMap(t *testing.T) {
	hm := NewHashMap[string, int](3)

	t.Run("get on empty hashmap", func(t *testing.T) {
		v, ok := hm.Get("hello")
		if ok {
			t.Error("unexpected ok")
		}
		if v != nil {
			t.Errorf("unexpected content: %v", *v)
		}

		hm.Delete("invalid")
		if hm.Size() != 0 {
			t.Errorf("unexpected size: %d", hm.Size())
		}
		if !hm.IsEmpty() {
			t.Error("unexpectly not empty")
		}
	})

	t.Run("inserting data", func(t *testing.T) {
		hm.Put("hello", 123)
		hm.Put("world", 321)
		hm.Put("!", 101)
		if hm.Size() != 3 {
			t.Errorf("unexpected size: %d", hm.Size())
		}
		if hm.IsEmpty() {
			t.Error("unexpectly empty")
		}

		hm.Put("cats", 3415)
		hm.Put("want", 3471)
		hm.Put("to", 10)
		hm.Put("rule", 2413)
		hm.Put("the", 163)
		hm.Put("world", 30216)

		if hm.Size() != 9 {
			t.Errorf("unexpected size: %d", hm.Size())
		}
		if hm.IsEmpty() {
			t.Error("unexpectly empty")
		}
	})

	t.Run("retrieving keys", func(t *testing.T) {
		v, ok := hm.Get("hello")
		if !ok || v == nil {
			t.Errorf("unxpectedly not ok or no data for 'hello' key: %t | %v", ok, v)
		}
		if *v != 123 {
			t.Errorf("unexpected value for key 'hello': %d", *v)
		}

		v, ok = hm.Get("world")
		if !ok || v == nil {
			t.Errorf("unxpectedly not ok or no data for 'world' key: %t | %v", ok, v)
		}
		if *v != 30216 {
			t.Errorf("unexpected value for key 'world': %d", *v)
		}

		v, ok = hm.Get("!")
		if !ok || v == nil {
			t.Errorf("unxpectedly not ok or no data for '!' key: %t | %v", ok, v)
		}
		if *v != 101 {
			t.Errorf("unexpected value for key '!': %d", *v)
		}

	})

	t.Run("deleting keys", func(t *testing.T) {
		hm.Delete("world")

		v, ok := hm.Get("world")
		if ok {
			t.Error("unexpected ok")
		}
		if v != nil {
			t.Errorf("unexpected content: %v", *v)
		}

		if hm.Size() != 8 {
			t.Errorf("unexpected size: %d", hm.Size())
		}
		if hm.IsEmpty() {
			t.Error("unexpectly empty")
		}
	})

	t.Run("deleting and reusing bucket slots", func(t *testing.T) {
		// With the current bucket size and hash function cats and dogs
		// produce the same hash. Therefore by deleting cats and then
		// inserting dogs. dogs will be stored in the same location
		// previously occupied by cats
		hm.Delete("cats")
		hm.Put("dogs", 609)
		v, ok := hm.Get("dogs")
		if !ok || v == nil {
			t.Errorf("unxpectedly not ok or no data for 'dogs' key: %t | %v", ok, v)
		}
		if *v != 609 {
			t.Errorf("unexpected value for key 'dogs': %d", *v)
		}
	})

	t.Run("clear hashmap", func(t *testing.T) {
		hm.Clear()

		if hm.Size() != 0 {
			t.Errorf("unexpected size: %d", hm.Size())
		}
		if !hm.IsEmpty() {
			t.Error("unexpectly not empty")
		}
	})
}
