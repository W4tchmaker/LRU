package LRU

import (
	"strconv"
	"testing"

	"github.com/hashicorp/golang-lru/v2"
)

// LRU 容量，用于所有测试
const cacheCapacity = 1000

// 一个简单的自定义数据结构，用于测试
type testStruct struct {
	val int
}

// -----------------------------------------------------------------------------
// 自定义 LRU 缓存的基准测试
// -----------------------------------------------------------------------------

// BenchmarkMyLRU_Put 测试自定义 LRU 的 Put 操作性能
func BenchmarkMyLRU_Put(b *testing.B) {
	cache, _ := CreateLRUcache[string, testStruct](cacheCapacity)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cache.Put(strconv.Itoa(i), testStruct{val: i})
	}
}

// BenchmarkMyLRU_Get 测试自定义 LRU 的 Get 操作性能
func BenchmarkMyLRU_Get(b *testing.B) {
	cache, _ := CreateLRUcache[string, testStruct](cacheCapacity)
	// 预先填充缓存以达到满容量
	for i := 0; i < cacheCapacity; i++ {
		cache.Put(strconv.Itoa(i), testStruct{val: i})
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cache.Get(strconv.Itoa(i % cacheCapacity))
	}
}

// -----------------------------------------------------------------------------
// golang-lru 库的基准测试
// -----------------------------------------------------------------------------

// BenchmarkGolangLRU_Put 测试 golang-lru 的 Put 操作性能
func BenchmarkGolangLRU_Put(b *testing.B) {
	cache, _ := lru.New[string, testStruct](cacheCapacity)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cache.Add(strconv.Itoa(i), testStruct{val: i})
	}
}

// BenchmarkGolangLRU_Get 测试 golang-lru 的 Get 操作性能
func BenchmarkGolangLRU_Get(b *testing.B) {
	cache, _ := lru.New[string, testStruct](cacheCapacity)
	// 预先填充缓存以达到满容量
	for i := 0; i < cacheCapacity; i++ {
		cache.Add(strconv.Itoa(i), testStruct{val: i})
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cache.Get(strconv.Itoa(i % cacheCapacity))
	}
}

// -----------------------------------------------------------------------------
// 使用示例 (可选)
// -----------------------------------------------------------------------------

// TestLRUUsage 是一个功能测试，用于验证两种缓存的基本操作
func TestLRUUsage(t *testing.T) {
	// 自定义 LRU 缓存
	myCache, err := CreateLRUcache[string, string](2)
	if err != nil {
		t.Fatalf("Failed to create myCache: %v", err)
	}

	myCache.Put("a", "1")
	myCache.Put("b", "2")
	if v, ok := myCache.Get("a"); !ok || v != "1" {
		t.Errorf("myCache Get failed, expected '1', got '%s'", v)
	}

	myCache.Put("c", "3") // "b" 被淘汰
	if _, ok := myCache.Get("b"); ok {
		t.Errorf("myCache failed to evict 'b'")
	}

	// golang-lru 缓存
	golangLRU, err := lru.New[string, string](2)
	if err != nil {
		t.Fatalf("Failed to create golangLRU: %v", err)
	}
	golangLRU.Add("a", "1")
	golangLRU.Add("b", "2")
	if v, ok := golangLRU.Get("a"); !ok || v != "1" {
		t.Errorf("golangLRU Get failed, expected '1', got '%s'", v)
	}
	golangLRU.Add("c", "3") // "b" 被淘汰
	if _, ok := golangLRU.Get("b"); ok {
		t.Errorf("golangLRU failed to evict 'b'")
	}
}
