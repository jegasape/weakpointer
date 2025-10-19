package main

import (
	"fmt"
	"runtime"
	"weak"
)

type ResourceCache struct {
	item map[string]weak.Pointer[string]
}

func NewResourceCache() *ResourceCache {
	return &ResourceCache{
		item: make(map[string]weak.Pointer[string]),
	}
}

func (rc ResourceCache) Add(key string, value *string) {
	weakPtr := weak.Make(value)
	rc.item[key] = weakPtr
}

func (rc *ResourceCache) Get(key string) (*string, bool) {
	weakPtr, exists := rc.item[key]
	if !exists {
		return nil, false
	}

	if ptr := weakPtr.Value(); ptr != nil {
		return ptr, true
	}

	delete(rc.item, key)
	return nil, false
}

func printMemoryUsage() {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Printf(
		"Memory: %.2f MB\n",
		float64(m.Alloc)/1024/1024,
	)
}

func main() {

	cache := NewResourceCache()

	createBigString := func() *string {
		s := make([]byte, 10<<20)
		str := string(s)
		return &str
	}

	bigData := createBigString()
	cache.Add("big", bigData)

	if _, ok := cache.Get("big"); ok {
		fmt.Println("found value")
	}

	bigData = nil

	fmt.Print("Before GC: ")
	printMemoryUsage()

	runtime.GC()
	fmt.Print("After GC: ")
	printMemoryUsage()
}
