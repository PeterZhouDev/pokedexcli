package pokecache

import (
	"fmt"
	"testing"
	"time"
)

func TestAddGet(t *testing.T) {
	const interval = 5 * time.Second
	cases := []struct {
		key string
		val []byte
	}{
		{
			key: "https://api.example.com",
			val: []byte("testdata"),
		},
		{
			key: "https://api.example.com/path",
			val: []byte("moretestdata"),
		},
	}

	for i, c := range cases {
		t.Run(fmt.Sprintf("Case %d", i), func(t *testing.T) {
			cache := NewCache(interval)
			cache.Add(c.key, c.val)

			actual, ok := cache.Get(c.key)
			if !ok {
				t.Errorf("expected to find key %s", c.key)
				return
			}
			if string(actual) != string(c.val) {
				t.Errorf("expected value %s, got %s", string(c.val), string(actual))
			}
		})
	}
}

func TestReapLoop(t *testing.T) {
	const baseTime = 5 * time.Millisecond
	const waitTime = baseTime * 3

	cache := NewCache(baseTime)
	cache.Add("https://api.example.com", []byte("val1"))

	_, ok := cache.Get("https://api.example.com")
	if !ok {
		t.Errorf("expected to find key")
		return
	}

	time.Sleep(waitTime)

	_, ok = cache.Get("https://api.example.com")
	if ok {
		t.Errorf("expected key to be reaped")
	}
}
