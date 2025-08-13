package cache

import (
	"sync"

	"order-service/internal/models"
)

type Cache struct {
	data sync.Map
}

func New() *Cache {
	return &Cache{}
}

func (c *Cache) Store(key string, value models.Order) {
	c.data.Store(key, value)
}

func (c *Cache) Load(key string) (models.Order, bool) {
	val, ok := c.data.Load(key)
	if !ok {
		return models.Order{}, false
	}
	return val.(models.Order), true
}
