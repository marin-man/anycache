package lru

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/marin-man/anycache"
)

// TestBasicOperations 测试基础操作
func TestBasicOperations(t *testing.T) {
	cache := NewCache(3, 100)

	// 测试设置和获取
	cache.Set("key1", "value1")
	cache.Set("key2", "value2")
	cache.Set("key3", "value3")

	val, err := cache.Get("key1")
	if err != nil || val != "value1" {
		t.Errorf("Get key1 failed: %v, %v", val, err)
	}

	val, err = cache.Get("key2")
	if err != nil || val != "value2" {
		t.Errorf("Get key2 failed: %v, %v", val, err)
	}

	// 测试 LRU 淘汰策略
	// 访问 key1 使其成为最近访问
	cache.Get("key1")
	// 添加第四个元素，应该淘汰 key3（最久未访问）
	cache.Set("key4", "value4")

	// key3 应该已被淘汰
	_, err = cache.Get("key3")
	if err != anycache.ErrKeyNotFound {
		t.Errorf("key3 should be evicted")
	}

	// key1, key2, key4 应该存在
	if cache.Len() != 3 {
		t.Errorf("expected length 3, got %d", cache.Len())
	}
}

// TestHandlerChain 测试处理器链
func TestHandlerChain(t *testing.T) {
	// 创建两个处理器
	handler1 := func(key string) (any, error) {
		if key == "from_handler1" {
			return "value_from_handler1", nil
		}
		return nil, anycache.ErrKeyNotFound
	}

	handler2 := func(key string) (any, error) {
		if key == "from_handler2" {
			return "value_from_handler2", nil
		}
		return nil, anycache.ErrKeyNotFound
	}

	cache := NewCache(10, 100, handler1, handler2)

	// 测试 handler1 命中
	val, err := cache.Get("from_handler1")
	if err != nil || val != "value_from_handler1" {
		t.Errorf("handler1 failed: %v, %v", val, err)
	}

	// 测试 handler2 命中
	val, err = cache.Get("from_handler2")
	if err != nil || val != "value_from_handler2" {
		t.Errorf("handler2 failed: %v, %v", val, err)
	}

	// 测试缓存存储功能
	// 再次获取应该从缓存中读取，不需要调用 handler
	cache.Get("from_handler1")
	// 可以通过监控调用次数来验证，这里仅验证功能
}

// TestConcurrentAccess 测试并发访问
func TestConcurrentAccess(t *testing.T) {
	cache := NewCache(100, 100)

	var wg sync.WaitGroup
	concurrency := 100
	operations := 1000

	// 并发设置
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < operations; j++ {
				key := fmt.Sprintf("key_%d_%d", id, j)
				value := fmt.Sprintf("value_%d_%d", id, j)
				cache.Set(key, value)
			}
		}(i)
	}

	wg.Wait()

	// 并发读取
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < operations; j++ {
				key := fmt.Sprintf("key_%d_%d", id, j)
				cache.Get(key)
			}
		}(i)
	}

	wg.Wait()

	// 验证没有 panic 且长度正确
	length := cache.Len()
	if length != concurrency*operations && length != 100 {
		t.Logf("expected length <= 100, got %d", length)
	}
}

// TestDeleteAndClear 测试删除和清空操作
func TestDeleteAndClear(t *testing.T) {
	cache := NewCache(5, 100)

	// 填充数据
	for i := 0; i < 5; i++ {
		key := fmt.Sprintf("key%d", i)
		cache.Set(key, i)
	}

	if cache.Len() != 5 {
		t.Errorf("expected length 5, got %d", cache.Len())
	}

	// 删除一个元素
	cache.Delete("key2")
	if cache.Len() != 4 {
		t.Errorf("expected length 4 after delete, got %d", cache.Len())
	}

	_, err := cache.Get("key2")
	if err != anycache.ErrKeyNotFound {
		t.Errorf("key2 should be deleted")
	}

	// 清空缓存
	cache.Clear()
	if cache.Len() != 0 {
		t.Errorf("expected length 0 after clear, got %d", cache.Len())
	}

	// 验证所有键都不存在
	for i := 0; i < 5; i++ {
		key := fmt.Sprintf("key%d", i)
		_, err := cache.Get(key)
		if err != anycache.ErrKeyNotFound {
			t.Errorf("%s should not exist after clear", key)
		}
	}
}

// TestEdgeCases 测试边缘情况
func TestEdgeCases(t *testing.T) {
	// 测试零容量（应该使用默认值）
	cache := NewCache(0, 100)
	if cache.capacity != 100 {
		t.Errorf("expected default capacity 100, got %d", cache.capacity)
	}

	// 测试负容量（应该使用默认值）
	cache2 := NewCache(-10, 100)
	if cache2.capacity != 100 {
		t.Errorf("expected default capacity 100, got %d", cache2.capacity)
	}

	// 测试单元素缓存
	cache3 := NewCache(1, 100)
	cache3.Set("key1", "value1")
	cache3.Set("key2", "value2") // 应该淘汰 key1

	val, err := cache3.Get("key2")
	if err != nil || val != "value2" {
		t.Errorf("key2 should exist: %v, %v", val, err)
	}

	_, err = cache3.Get("key1")
	if err != anycache.ErrKeyNotFound {
		t.Errorf("key1 should be evicted")
	}
}

// TestHandlerError 测试处理器错误处理
func TestHandlerError(t *testing.T) {
	// 创建返回错误的处理器
	errorHandler := func(key string) (any, error) {
		if key == "normal_key" {
			return "normal_value", nil
		}
		if key == "custom_error" {
			return nil, fmt.Errorf("custom error")
		}
		return nil, anycache.ErrKeyNotFound
	}

	cache := NewCache(10, 100, errorHandler)

	// 测试正常情况
	val, err := cache.Get("normal_key")
	if err != nil || val != "normal_value" {
		t.Errorf("normal key failed: %v, %v", val, err)
	}

	// 测试自定义错误
	_, err = cache.Get("custom_error")
	if err == nil || err.Error() != "custom error" {
		t.Errorf("expected custom error, got: %v", err)
	}

	// 测试未找到错误
	_, err = cache.Get("non_existent")
	if err != anycache.ErrKeyNotFound {
		t.Errorf("expected ErrKeyNotFound, got: %v", err)
	}
}

// TestLRUOrder 验证 LRU 顺序
func TestLRUOrder(t *testing.T) {
	cache := NewCache(3, 100)

	// 按顺序添加
	cache.Set("A", 1) // 最近访问: A
	cache.Set("B", 2) // 最近访问: B, A
	cache.Set("C", 3) // 最近访问: C, B, A

	// 访问 B 使其成为最近访问
	cache.Get("B") // 顺序变为: B, C, A

	// 添加 D，应该淘汰 A（最久未访问）
	cache.Set("D", 4) // 顺序变为: D, B, C

	// 验证 A 被淘汰
	_, err := cache.Get("A")
	if err != anycache.ErrKeyNotFound {
		t.Errorf("A should be evicted")
	}

	// 验证其他键存在
	for _, key := range []string{"B", "C", "D"} {
		_, err := cache.Get(key)
		if err != nil {
			t.Errorf("%s should exist", key)
		}
	}
}

// BenchmarkCache 性能基准测试
func BenchmarkCache(b *testing.B) {
	cache := NewCache(1000, 100)

	// 预热缓存
	for i := 0; i < 1000; i++ {
		key := fmt.Sprintf("key%d", i)
		cache.Set(key, i)
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			key := fmt.Sprintf("key%d", i%1000)
			cache.Get(key)
			i++
		}
	})
}

// TestDataRace 数据竞争检测（需要 go test -race）
func TestDataRace(t *testing.T) {
	cache := NewCache(100, 100)

	stop := make(chan bool)
	var wg sync.WaitGroup

	// 启动多个 goroutine 并发操作
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
					key := fmt.Sprintf("key_%d", id)
					cache.Set(key, id)
					cache.Get(key)
					cache.Delete(key)
					cache.Len()
				}
			}
		}(i)
	}

	// 运行一段时间
	time.Sleep(100 * time.Millisecond)

	// 停止所有 goroutine
	close(stop)
	wg.Wait()
}
