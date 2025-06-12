package memcache

import (
	"fmt"
	"testing"
	"time"
)

func TestCache(t *testing.T) {
	c := New[int](1 * time.Second)
	c.Set("1", 1)
	c.Set("2", 2)
	c.Set("3", 3)
	fmt.Println(c.Keys())
	time.Sleep(1 * time.Second)
	fmt.Println(c.Keys())
}
