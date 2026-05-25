package loader

import "container/list"

// lruCache 基于双向链表 + map 的 LRU 缓存
type lruCache struct {
	capacity int
	items    map[string]*list.Element
	order    *list.List
}

type cacheEntry struct {
	key   string
	value *LoadResult
}

func newLRUCache(capacity int) *lruCache {
	return &lruCache{
		capacity: capacity,
		items:    make(map[string]*list.Element),
		order:    list.New(),
	}
}

// Get 获取缓存项
func (c *lruCache) Get(key string) (*LoadResult, bool) {
	if elem, ok := c.items[key]; ok {
		c.order.MoveToFront(elem)
		return elem.Value.(*cacheEntry).value, true
	}
	return nil, false
}

// Put 放入缓存
func (c *lruCache) Put(key string, value *LoadResult) {
	if elem, ok := c.items[key]; ok {
		c.order.MoveToFront(elem)
		elem.Value.(*cacheEntry).value = value
		return
	}

	// 淘汰最久未使用的
	if c.order.Len() >= c.capacity {
		oldest := c.order.Back()
		if oldest != nil {
			c.order.Remove(oldest)
			delete(c.items, oldest.Value.(*cacheEntry).key)
		}
	}

	entry := &cacheEntry{key: key, value: value}
	elem := c.order.PushFront(entry)
	c.items[key] = elem
}

// Len 当前缓存大小
func (c *lruCache) Len() int {
	return c.order.Len()
}

// Cap 缓存容量
func (c *lruCache) Cap() int {
	return c.capacity
}
