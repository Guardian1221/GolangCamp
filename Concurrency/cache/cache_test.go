package cache

import (
	"sync"
	"testing"
)

func TestClear(t *testing.T) {
	t.Run("clean two elements", func(t *testing.T) {
		cache := NewCache[int](2)

		cache.Set("A", 1)
		cache.Set("B", 2)

		cache.Clear()

		assertAbsent(t, cache, "A")
		assertAbsent(t, cache, "B")
	})

	t.Run("clean and reuse capacity", func(t *testing.T) {
		cache := NewCache[int](2)

		cache.Set("A", 1)
		cache.Set("B", 2)

		cache.Clear()

		cache.Set("C", 3)
		cache.Set("D", 4)

		assertPresent(t, cache, "C", 3)
		assertPresent(t, cache, "D", 4)
	})

	t.Run("clean and cap overflow", func(t *testing.T) {
		cache := NewCache[int](2)

		cache.Set("A", 1)
		cache.Set("B", 2)

		cache.Clear()

		cache.Set("C", 3)
		cache.Set("D", 4)
		cache.Set("A", 10)

		assertAbsent(t, cache, "C")
		assertPresent(t, cache, "D", 4)
		assertPresent(t, cache, "A", 10)
	})
}

func TestSetUpdate(t *testing.T) {
	t.Run("update second value", func(t *testing.T) {
		cache := NewCache[int](2)

		cache.Set("A", 1)
		cache.Set("B", 2)
		cache.Set("B", 30)

		assertPresent(t, cache, "B", 30)
		assertPresent(t, cache, "A", 1)
	})

	t.Run("update one value", func(t *testing.T) {
		cache := NewCache[int](2)

		cache.Set("A", 1)
		cache.Set("A", 2)

		assertPresent(t, cache, "A", 2)
	})

	t.Run("update first value", func(t *testing.T) {
		cache := NewCache[int](2)

		cache.Set("A", 1)
		cache.Set("B", 30)
		cache.Set("A", 2)

		assertPresent(t, cache, "B", 30)
		assertPresent(t, cache, "A", 2)
	})
}
func TestCache(t *testing.T) {
	t.Run("stores and returns an element", func(t *testing.T) {
		cache := NewCache[string](3)

		want := "Three fat man"
		cache.Set("book1", want)

		assertPresent(t, cache, "book1", want)
	})

	t.Run("return zero value and false for missing key", func(t *testing.T) {
		cache := NewCache[string](3)

		assertAbsent(t, cache, "book1")
	})

	t.Run("displacement when capacity is exceeded", func(t *testing.T) {
		cache := NewCache[string](2)
		cache.Set("A", "book")
		cache.Set("B", "toy")
		cache.Set("C", "box")

		assertPresent(t, cache, "B", "toy")
		assertPresent(t, cache, "C", "box")
		assertAbsent(t, cache, "A")
	})

	t.Run("get go to start", func(t *testing.T) {
		cache := NewCache[string](2)
		cache.Set("A", "book")
		cache.Set("B", "toy")

		assertPresent(t, cache, "A", "book")

		cache.Set("C", "box")
		assertAbsent(t, cache, "B")
		assertPresent(t, cache, "A", "book")

	})

	t.Run("zero capacity cache", func(t *testing.T) {
		cache := NewCache[string](0)
		
		if cache != nil {
			t.Errorf("got %v want nil", cache)
		}
	})
}

func assertAbsent[V comparable](t *testing.T, c *Cache[V], key string) {
	t.Helper()
	var zeroValue V
	if got, ok := c.Get(key); ok != false || got != zeroValue {
		t.Errorf("key %v, got %v, want %v, flag %v", key, got, zeroValue, ok)
	}
}

func assertPresent[V comparable](t *testing.T, c *Cache[V], key string, wantValue V) {
	t.Helper()
	if got, ok := c.Get(key); ok != true || got != wantValue {
		t.Errorf("key %v, got %v, want %v, flag %v", key, got, wantValue, ok)
	}
}


func TestThreadSafeCache(t *testing.T) {
	t.Run("two set and get workers", func(t *testing.T){
		cache := NewCache[int](2)
		var workers sync.WaitGroup
		workers.Add(2)
		go func(){
			defer workers.Done()
			cache.Set("A", 1)
		}()

		go func(){
			defer workers.Done()
			cache.Get("A")
		}()

		workers.Wait()

		assertPresent(t, cache, "A", 1)
	})

	t.Run("concurrent set get clear do not race", func(t *testing.T){
		cache := NewCache[int](20)
		var workers sync.WaitGroup
		capacity := 20
		
		for i := 0; i < capacity; i++{
			workers.Add(2)
			go func() {
				defer workers.Done()
				cache.Set("A", 1)
				cache.Clear()
				cache.Get("j")
				cache.Set("B", 3)
				cache.Set("f", 60)
				cache.Set("b", 8)
				cache.Set("m", 40)
			}()

			go func ()  {
				defer workers.Done()
				cache.Clear()
				cache.Get("j")
				cache.Set("B", 3)
				cache.Set("f", 60)
			}()
		}

		workers.Wait()
	})
}