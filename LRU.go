package LRU

import (
	"errors"
	"sync"
)

type Node[K comparable, V any] struct {
	value V
	key   K
	prev  *Node[K, V]
	next  *Node[K, V]
}

type LRUcache[K comparable, V any] struct {
	head     *Node[K, V]
	tail     *Node[K, V]
	len      int
	capacity int
	m        map[K]*Node[K, V]
	lock     sync.Mutex
}

func CreateLRUcache[K comparable, V any](capacity int) (*LRUcache[K, V], error) {
	if capacity <= 0 {
		return nil, errors.New("capacity must be positive")
	}
	head := new(Node[K, V])
	tail := new(Node[K, V])

	head.next = tail
	tail.prev = head

	newCache := LRUcache[K, V]{
		head:     head,
		tail:     tail,
		len:      0,
		capacity: capacity,
		m:        map[K]*Node[K, V]{},
	}
	return &newCache, nil
}

func (cache *LRUcache[K, V]) moveToHead(node *Node[K, V]) {
	node.prev.next = node.next
	node.next.prev = node.prev

	node.next = cache.head.next
	node.prev = cache.head

	cache.head.next.prev = node
	cache.head.next = node
}

func (cache *LRUcache[K, V]) deleteTail() {
	delete(cache.m, cache.tail.prev.key)
	cache.tail.prev.prev.next = cache.tail
	cache.tail.prev = cache.tail.prev.prev

	cache.len = cache.len - 1
}

func (cache *LRUcache[K, V]) createNodeToHead(key K, value V) {
	newNode := &Node[K, V]{
		value: value,
		key:   key,
		prev:  cache.head,
		next:  cache.head.next,
	}

	cache.head.next.prev = newNode
	cache.head.next = newNode

	cache.len = cache.len + 1

	cache.m[key] = newNode

}

func (cache *LRUcache[K, V]) Get(key K) (value V, ok bool) {
	cache.lock.Lock()
	defer cache.lock.Unlock()

	if node, ok := cache.m[key]; ok {
		cache.moveToHead(node)
		return node.value, true
	} else {
		return value, false
	}
}

func (cache *LRUcache[K, V]) Put(key K, value V) {
	cache.lock.Lock()
	defer cache.lock.Unlock()

	if node, ok := cache.m[key]; ok {
		node.value = value
		cache.moveToHead(node)
	} else {
		if cache.len == cache.capacity {
			cache.deleteTail()
		}
		cache.createNodeToHead(key, value)
	}
	return
}
