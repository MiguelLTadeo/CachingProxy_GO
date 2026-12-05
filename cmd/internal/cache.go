package internal

import (
	"io"
	"net/http"
	"slices"
	"sync"
	"time"
)

type Cache struct {
	Mu         sync.RWMutex
	Data       map[string]Response `json:"data"`
	Order      []string            `json:"order"`
	MaxEntries int                 `json:"max_entries"`
}

func NewCache(maxEntries int) *Cache {
	return &Cache{
		Data:       make(map[string]Response),
		MaxEntries: maxEntries,
	}
}

type Response struct {
	Url        string
	Header     http.Header
	Body       []byte
	StatusCode int
	UsedAt     time.Time
}

func (c *Cache) LRU() string {
	var max Response
	var maxUrl string

	if len(c.Order) > 0 {
		maxUrl = c.Order[0]
		max = c.Data[maxUrl]
	}

	for i := range c.Data {
		if c.Data[i].UsedAt.Before(max.UsedAt) {
			max.UsedAt = c.Data[i].UsedAt
			maxUrl = i
		}
	}

	return maxUrl
}

func (c *Cache) Set(url string, resp *http.Response) *Response {
	c.Mu.Lock()
	defer c.Mu.Unlock()

	if _, exists := c.Data[url]; exists {
		data, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil
		}

		c.Data[url] = Response{
			Url:        url,
			Header:     resp.Header,
			Body:       data,
			StatusCode: resp.StatusCode,
			UsedAt:     time.Now(),
		}

		r := c.Data[url]

		return &r
	}

	if c.MaxEntries > 0 && len(c.Data) >= c.MaxEntries {
		c.remove(c.LRU())
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil
	}

	c.Data[url] = Response{
		Url:        url,
		Header:     resp.Header,
		Body:       data,
		StatusCode: resp.StatusCode,
		UsedAt:     time.Now(),
	}

	r := c.Data[url]

	c.Order = append(c.Order, url)
	return &r
}

func (c *Cache) remove(url string) {
	delete(c.Data, url)
	c.Order = slices.DeleteFunc(c.Order, func(u string) bool { return u == url })
}

func (c *Cache) Get(url string) (Response, bool) {
	c.Mu.Lock()
	defer c.Mu.Unlock()

	resp, ok := c.Data[url]
	if ok {
		resp.UsedAt = time.Now()
		c.Data[url] = resp
	}
	return resp, ok
}

func (c *Cache) ClearCache() {
	clear(c.Data)
	c.Order = nil
	c.MaxEntries = 0
}
