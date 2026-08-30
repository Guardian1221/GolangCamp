package cache

import (
	"sync"
)

func getNode[V any](list *Cache[V], key string) (V, bool) {
	store, ok := list.storage[key]
	if ok {
		moveToHead(list, store)
		return store.value, ok
	}

	var zeroValue V
	return zeroValue, ok
}

func moveToHead[V any](list *Cache[V], store *Node[V]) {
	if store.prevNode != list.head {
		prev := store.prevNode
		prev.nextNode = store.nextNode
		if store.nextNode != nil {
			store.nextNode.prevNode = prev
		} else {
			list.tail = prev
		}
		store.prevNode = list.head
		store.nextNode = list.head.nextNode
		list.head.nextNode.prevNode = store
		list.head.nextNode = store
	}
}

func addNode[V any](list *Cache[V], newNode *Node[V]) {
	if list.size == 0 {
		list.tail = newNode
	} else {
		if newNode.nextNode != nil {
			newNode.nextNode.prevNode = newNode
		}
	}

	list.head.nextNode = newNode

	list.storage[newNode.key] = newNode

	if list.size < list.capacity {
		list.size++
	}
}

type Cache[V any] struct {
	mu		 sync.Mutex
	head     *Node[V]
	tail     *Node[V]
	storage  map[string]*Node[V]
	size     int
	capacity int
}

type Node[V any] struct {
	key      string
	value    V
	nextNode *Node[V]
	prevNode *Node[V]
}

func NewCache[V any](capacity int) *Cache[V] { //capacity <= 0 return nil
	if capacity <= 0 {
		return nil
	}

	CacheValue := Cache[V]{
		head:     &Node[V]{},
		tail:     nil,
		storage:  make(map[string]*Node[V], capacity),
		size:     0,
		capacity: capacity,
	}

	return &CacheValue
}

func (c *Cache[V]) Set(key string, value V) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := getNode(c, key); ok {
		c.storage[key].value = value
	} else {
		newNode := &Node[V]{
			key:      key,
			value:    value,
			nextNode: c.head.nextNode,
			prevNode: c.head,
		}

		if c.size >= c.capacity {
			delete(c.storage, c.tail.key)
			if c.tail.prevNode == c.head {
				c.tail.prevNode = nil
				c.tail = nil
				c.head.nextNode = nil
				c.size--
				addNode(c, newNode)
			} else {
				c.tail = c.tail.prevNode
				c.tail.nextNode.prevNode = nil
				c.tail.nextNode = nil

				addNode(c, newNode)
			}
		} else {
			addNode(c, newNode)
		}
	}
}

func (c *Cache[V]) Get(key string) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	result, ok := getNode(c, key)

	return result, ok
}

func (c *Cache[V]) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.head.nextNode = nil
	c.tail = nil
	c.size = 0

	c.storage = make(map[string]*Node[V], c.capacity)
}
