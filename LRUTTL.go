package LRU

import (
	"errors"
	"sync"
	"time"
)

type NodeTTL[K comparable, V any] struct {
	value      V
	key        K
	prev       *NodeTTL[K, V]
	next       *NodeTTL[K, V]
	expiration time.Time
}

type LRUcacheTTL[K comparable, V any] struct {
	head       *NodeTTL[K, V]
	tail       *NodeTTL[K, V]
	len        int
	capacity   int
	m          map[K]*NodeTTL[K, V]
	lock       sync.Mutex
	defaultTTL time.Duration
}

func CreateLRUcacheTTL[K comparable, V any](capacity int, ttl time.Duration) (*LRUcacheTTL[K, V], error) {
	if capacity <= 0 {
		return nil, errors.New("capacity must be positive")
	}
	head := new(NodeTTL[K, V])
	tail := new(NodeTTL[K, V])

	head.next = tail
	tail.prev = head

	newCache := LRUcacheTTL[K, V]{
		head:       head,
		tail:       tail,
		len:        0,
		capacity:   capacity,
		m:          map[K]*NodeTTL[K, V]{},
		defaultTTL: ttl,
	}

	go func() {
		ticker := time.NewTicker(newCache.defaultTTL / 2)
		defer ticker.Stop()
		for range ticker.C {
			newCache.cleanExpired()
		}
	}()

	return &newCache, nil
}

func (cache *LRUcacheTTL[K, V]) moveToHead(node *NodeTTL[K, V]) {
	node.prev.next = node.next
	node.next.prev = node.prev

	node.next = cache.head.next
	node.prev = cache.head

	cache.head.next.prev = node
	cache.head.next = node
}

func (cache *LRUcacheTTL[K, V]) deleteNode(node *NodeTTL[K, V]) {
	delete(cache.m, node.key)
	node.prev.next = node.next
	node.next.prev = node.prev

	cache.len = cache.len - 1
}

func (cache *LRUcacheTTL[K, V]) createNodeToHead(key K, value V) {
	newNode := &NodeTTL[K, V]{
		value:      value,
		key:        key,
		prev:       cache.head,
		next:       cache.head.next,
		expiration: time.Now().Add(cache.defaultTTL),
	}

	cache.head.next.prev = newNode
	cache.head.next = newNode

	cache.len = cache.len + 1

	cache.m[key] = newNode

}

func (cache *LRUcacheTTL[K, V]) Get(key K) (value V, ok bool) {
	cache.lock.Lock()
	defer cache.lock.Unlock()

	if node, ok := cache.m[key]; ok {
		if time.Now().After(node.expiration) {
			cache.deleteNode(node) // Delete the expired node
			return value, false
		}
		cache.moveToHead(node)
		return node.value, true
	} else {
		return value, false
	}
}

func (cache *LRUcacheTTL[K, V]) Put(key K, value V) {
	cache.lock.Lock()
	defer cache.lock.Unlock()

	if node, ok := cache.m[key]; ok {
		node.value = value
		node.expiration = time.Now().Add(cache.defaultTTL)
		cache.moveToHead(node)
	} else {
		if cache.len == cache.capacity {
			cache.deleteNode(cache.tail.prev)
		}
		cache.createNodeToHead(key, value)
	}
	return
}

func (cache *LRUcacheTTL[K, V]) cleanExpired() {
	cache.lock.Lock()
	defer cache.lock.Unlock()

	node := cache.tail.prev
	for node != cache.head {
		if time.Now().After(node.expiration) {
			cache.deleteNode(node)
			node = node.prev
		} else {
			break
		}
	}
}
