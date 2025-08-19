package LRU

import (
	"errors"
	"sync"
)

type LRUShard[K comparable, V any] struct {
	head     *Node[K, V]
	tail     *Node[K, V]
	len      int
	capacity int
	m        map[K]*Node[K, V]
	lock     sync.Mutex
	id       int
}

type LRUShardController[K comparable, V any] struct {
	shards []*LRUShard[K, V]
	hash   func(key K) int
}

func CreateLRUShardController[K comparable, V any](numShards, capacityPerShard int, hash func(key K) int) (*LRUShardController[K, V], error) {
	if numShards <= 0 || capacityPerShard <= 0 {
		return nil, errors.New("numShards and capacityPerShard must be positive")
	}

	shards := make([]*LRUShard[K, V], numShards)

	for i := 0; i < numShards; i++ {
		head := &Node[K, V]{}
		tail := &Node[K, V]{}
		head.next = tail
		tail.prev = head

		shards[i] = &LRUShard[K, V]{
			head:     head,
			tail:     tail,
			len:      0,
			capacity: capacityPerShard,
			m:        make(map[K]*Node[K, V]),
			id:       i,
		}
	}

	return &LRUShardController[K, V]{
		shards: shards,
		hash:   hash,
	}, nil
}

func (c *LRUShardController[K, V]) getShard(key K) *LRUShard[K, V] {
	shardIndex := c.hash(key) % len(c.shards)
	if shardIndex < 0 {
		shardIndex += len(c.shards)
	}
	return c.shards[shardIndex]
}

func (s *LRUShard[K, V]) get(key K) (V, bool) {
	s.lock.Lock()
	defer s.lock.Unlock()

	if node, ok := s.m[key]; ok {
		s.moveToHead(node)
		return node.value, true
	}
	var empty V
	return empty, false
}

func (s *LRUShard[K, V]) put(key K, value V) {
	s.lock.Lock()
	defer s.lock.Unlock()

	if node, ok := s.m[key]; ok {
		node.value = value
		s.moveToHead(node)
	} else {
		if s.len == s.capacity {
			s.deleteTail()
		}
		s.createNodeToHead(key, value)
	}
}

func (s *LRUShard[K, V]) moveToHead(node *Node[K, V]) {
	node.prev.next = node.next
	node.next.prev = node.prev

	node.next = s.head.next
	node.prev = s.head

	s.head.next.prev = node
	s.head.next = node
}

func (s *LRUShard[K, V]) deleteTail() {
	if s.len == 0 {
		return
	}

	nodeToDelete := s.tail.prev

	nodeToDelete.prev.next = s.tail
	s.tail.prev = nodeToDelete.prev

	delete(s.m, nodeToDelete.key)

	s.len--
}

func (s *LRUShard[K, V]) createNodeToHead(key K, value V) {
	newNode := &Node[K, V]{
		value: value,
		key:   key,
		prev:  s.head,
		next:  s.head.next,
	}

	s.head.next.prev = newNode
	s.head.next = newNode
	s.len++
	s.m[key] = newNode
}

func (c *LRUShardController[K, V]) Get(key K) (V, bool) {
	shard := c.getShard(key)
	return shard.get(key)
}

func (c *LRUShardController[K, V]) Put(key K, value V) {
	shard := c.getShard(key)
	shard.put(key, value)
}
