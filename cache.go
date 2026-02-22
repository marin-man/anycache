package anycache

import "time"

type Cache interface {
	Get(key string) (any, error)
	Set(key string, value any) error
	Delete(key string)
	Len() int
	Clear()
}

type Item struct {
	key     string
	value   any
	timeout int64
	expired time.Time
}

func NewItem(key string, value any, timeout int64) *Item {
	item := &Item{
		key:     key,
		value:   value,
		timeout: timeout,
	}
	if timeout > 0 {
		item.expired = time.Now().Add(time.Duration(timeout) * time.Second)
	}
	return item
}

func (i *Item) Expired() bool {
	if i.timeout == -1 {
		return false
	}
	return i.expired.Before(time.Now())
}

func (i *Item) Update(value any) {
	i.value = value
	if i.timeout > 0 {
		i.expired = time.Now().Add(time.Duration(i.timeout) * time.Second)
	}
}

func (i *Item) Key() string {
	return i.key
}

func (i *Item) Value() any {
	return i.value
}
