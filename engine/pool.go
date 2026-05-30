/*
Реализация пула для хранения активных соединений
*/
package engine

import (
	"context"
	"sync"
	"time"
)

type Item struct {
	Value      any
	LastAccess time.Time
}

type Pool struct {
	mu         sync.RWMutex
	store      map[string]*Item
	ttl        time.Duration
	ctx        context.Context
	cancelFunc context.CancelFunc
}

func NewPool(ttl time.Duration) *Pool {
	ctx, cancel := context.WithCancel(context.Background())
	p := &Pool{
		store:      make(map[string]*Item),
		ttl:        ttl,
		ctx:        ctx,
		cancelFunc: cancel,
	}
	if ttl > 0 {
		go p.startEvictionWorker(ttl / 2)
	}
	return p
}

func (p *Pool) Add(name string, data any) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.store[name] = &Item{
		Value:      data,
		LastAccess: time.Now(),
	}
}

func (p *Pool) Pick(name string) any {
	p.mu.Lock() // Lock, так как обновляем LastAccess внутри item
	defer p.mu.Unlock()

	item, exists := p.store[name]
	if !exists {
		return nil
	}

	item.LastAccess = time.Now()
	return item.Value
}

func (p *Pool) Remove(name string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	delete(p.store, name)
}

// List возвращает срез со всеми именами (ключами) сохраненных данных.
// Метод потокобезопасен и оптимизирован для параллельного чтения.
func (p *Pool) List() []string {
	p.mu.RLock()
	defer p.mu.RUnlock()

	// Инициализируем слайс сразу нужной длины, чтобы избежать
	// лишних аллокаций памяти при перемещении элементов (append)
	keys := make([]string, 0, len(p.store))

	for key := range p.store {
		keys = append(keys, key)
	}

	return keys
}

func (p *Pool) Close() {
	p.cancelFunc()
	p.mu.Lock()
	defer p.mu.Unlock()
	p.store = make(map[string]*Item)
}

func (p *Pool) startEvictionWorker(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-p.ctx.Done():
			return
		case <-ticker.C:
			p.evictExpired()
		}
	}
}

func (p *Pool) evictExpired() {
	p.mu.Lock()
	defer p.mu.Unlock()

	now := time.Now()
	for key, item := range p.store {
		if now.Sub(item.LastAccess) > p.ttl {
			delete(p.store, key)
		}
	}
}
