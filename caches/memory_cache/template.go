/*
Нужно написать простую библиотеку in-memory cache.
Для простоты считаем, что у нас бесконечная память и нам не нужно задумываться об
удалении ключей из него.
Реализация должна удовлетворять интерфейсу:
type Cache interface {
Set(k, v string)
Get(k string) (v string, ok bool)
}
*/

package main

import (
	"fmt"
	"sync"
)

type Cache interface {
	Get(key string) (string, bool)
	Set(key string, value string)
}

type cache struct {
	m   map[string]string
	mtx sync.RWMutex
}

func (c *cache) Get(key string) (string, bool) {
	c.mtx.RLock()
	defer c.mtx.RUnlock()
	v, ok := c.m[key]
	return v, ok
}

func (c *cache) Set(key string, value string) {
	c.mtx.Lock()
	defer c.mtx.Unlock()
	c.m[key] = value
}

func NewCache() Cache {
	return &cache{
		m: make(map[string]string),
	}
}

func main() {
	c := NewCache()
	c.Set("foo", "bar")
	v, ok := c.Get("foo")
	fmt.Println(v, ok)
}

/*
type Cache interface {
Set(k, v string)
Get(k string) (v string, ok bool)
}
*/
