package lru

import (
	"fmt"
	"sync"

	"github.com/marin-man/anycache"
)

type Handler func(key string) (any, error)

type listNode struct {
	item *anycache.Item
	prev *listNode
	next *listNode
}

type Cache struct {
	capacity   int
	timeout    int64
	data       map[string]*listNode
	head, tail *listNode
	mutex      sync.RWMutex
	handlers   []Handler
}

func NewCache(capacity int, timeout int64, handlers ...Handler) *Cache {
	if capacity <= 0 {
		capacity = 100
	}
	return &Cache{
		capacity: capacity,
		timeout:  timeout,
		data:     make(map[string]*listNode),
		handlers: handlers,
	}
}

func (c *Cache) Get(key string) (any, error) {
	c.mutex.RLock()
	node, ok := c.data[key]
	c.mutex.RUnlock()
	if ok && !node.item.Expired() {
		c.moveToFront(node)
		return node.item.Value(), nil
	}

	var val any
	var err error
	for _, handler := range c.handlers {
		val, err = handler(key)
		if err == nil {
			c.Set(key, val)
			return val, err
		} else if err == anycache.ErrKeyNotFound {
			continue
		} else {
			return val, err
		}
	}
	return val, anycache.ErrKeyNotFound
}

func (c *Cache) Set(key string, val any) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if node, ok := c.data[key]; ok {
		node.item.Update(val)
		c.moveToFront(node)
		return nil
	}

	node := &listNode{
		item: anycache.NewItem(key, val, c.timeout),
	}

	if len(c.data) >= c.capacity {
		c.evict()
	}

	c.addToFront(node)

	c.data[key] = node

	return nil
}

func (c *Cache) Delete(key string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if node, ok := c.data[key]; ok {
		c.removeNode(node)
		delete(c.data, key)
	}
}

func (c *Cache) Len() int {
	c.mutex.RLock()
	defer c.mutex.RUnlock()
	return len(c.data)
}

func (c *Cache) Clear() {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.data = make(map[string]*listNode)
	c.head = nil
	c.tail = nil
}

func (c *Cache) addToFront(node *listNode) {
	node.next = c.head
	node.prev = nil

	if c.head != nil {
		c.head.prev = node
	}

	c.head = node

	if c.tail == nil {
		c.tail = node
	}
}

func (c *Cache) removeNode(node *listNode) {
	if node.prev != nil {
		node.prev.next = node.next
	} else {
		c.head = node.next
	}
	if node.next != nil {
		node.next.prev = node.prev
	} else {
		c.tail = node.prev
	}
	node.next = nil
	node.prev = nil
}

func (c *Cache) moveToFront(node *listNode) {
	if node == c.head {
		return
	}
	c.removeNode(node)
	c.addToFront(node)
}

func (c *Cache) evict() {
	if c.tail == nil {
		return
	}

	delete(c.data, c.tail.item.Key())

	if c.tail.prev != nil {
		c.tail.prev.next = nil
		c.tail = c.tail.prev
	} else {
		c.head = nil
		c.tail = nil
	}
}

func (c *Cache) Test() {
	fmt.Println()
	for n := c.head; n != nil; n = n.next {
		fmt.Printf("%+v\n", n.item)
	}
}
