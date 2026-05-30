/*
Основная логика движка DrHub
*/
package engine

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"xdx-drhub/config"
	"xdx-drhub/hubIO"

	arcanum "github.com/deuterium34/XdX-Arcanum"
)

const (
	AgentCommandPrefix = "/"
)

var (
	ErrStopped = errors.New("движок остановлен")
	ErrReload  = errors.New("движок перезагружен")
)

type Engine struct {
	listener    arcanum.ArcanumListener
	connections *Pool
	io          hubIO.HubIO
	cfg         config.Config

	mu          sync.RWMutex
	currentConn arcanum.Arcanum

	CloseCh   chan error
	isRunning atomic.Bool
}

// Примечание: всё, что начинается с AgentCommandPrefix, уйдет агенту.
// Остальное обработается локально в handleCommand.
func isCommandForAgent(input string) bool {
	return strings.HasPrefix(input, AgentCommandPrefix)
}

func NewEngine(io hubIO.HubIO, cfg config.Config) (*Engine, error) {
	eng := &Engine{
		listener:    nil,
		connections: NewPool(0), // Без TTL
		cfg:         cfg,
		CloseCh:     make(chan error, 1),
		io:          io,
	}

	return eng, nil
}

func (e *Engine) Start() error {
	if !e.isRunning.CompareAndSwap(false, true) {
		return nil
	}

	listener, err := arcanum.NewArcanumListener(
		e.cfg.Arcanum.Addr,
		e.cfg.Arcanum.ServerName,
		arcanum.GenerateKey(e.cfg.Arcanum.Secret),
	)
	if err != nil {
		return fmt.Errorf("arcanum.NewArcanumListener: %w", err)
	}

	e.listener = listener

	go e.acceptLoop()
	go e.inputLoop()

	e.homePage()
	return nil
}

func (e *Engine) Stop(reason error) {
	if !e.isRunning.CompareAndSwap(true, false) {
		return
	}

	e.io.PrintF(hubIO.Hub, "Остановка DrHub...")
	if e.listener != nil {
		e.listener.Close()
	}

	if !errors.Is(reason, ErrReload) {
		for _, conn := range e.connections.store {
			if c, ok := conn.Value.(arcanum.Arcanum); ok {
				c.Close()
			}
		}

		e.connections.Close()
	}

	select {
	case <-e.CloseCh:
	default:
	}
	e.CloseCh <- reason
}

func (e *Engine) Reload(cfg config.Config) {
	e.Stop(ErrReload)

	e.cfg = cfg

	e.Start()
}

func (e *Engine) Idle() {
	for {
		ch := e.CloseCh
		for reason := range ch {
			if reason == ErrStopped {
				return
			}

			if reason == ErrReload {
				e.mu.Lock()
				// recreate the channel only if it hasn't been changed concurrently
				if e.CloseCh == ch {
					e.CloseCh = make(chan error, 1)
				}
				e.mu.Unlock()
				break
			}
		}
	}
}

func (e *Engine) acceptHandle() {
	conn, err := e.listener.Accept()
	if err != nil {
		if e.isRunning.Load() {
			e.io.PrintF(hubIO.Hub, "Ошибка при принятии соединения: %v", err)
		}
		return
	}

	e.connections.Add(conn.RemoteName(), conn)
	e.io.PrintF(hubIO.Hub, "Новое соединение от %s", conn.RemoteName())

	if e.cfg.Engine.AutoSelect {
		e.setCurrentConn(conn.RemoteName())
	}

	go e.agentReceivingLoop(conn)
	go e.agentFileReceivingLoop(conn)
}

func (e *Engine) acceptLoop() {
	for {
		if !e.isRunning.Load() {
			return
		}
		e.acceptHandle()
	}
}

func (e *Engine) agentReceivingLoop(conn arcanum.Arcanum) {
	defer func() {
		conn.Close()
		e.connections.Remove(conn.RemoteName())

		e.mu.Lock()
		if e.currentConn == conn {
			e.currentConn = nil
		}
		e.mu.Unlock()
	}()

	for {
		if !e.isRunning.Load() {
			return
		}

		msg, err := conn.Wait()
		if err != nil {
			e.io.PrintF(hubIO.Hub, "Отключение или ошибка %s: %v", conn.RemoteName(), err)
			return
		}

		e.io.PrintF(conn.RemoteName(), "%s", msg)
	}
}

func (e *Engine) agentFileReceivingLoop(conn arcanum.Arcanum) {
	defer func() {
		conn.Close()
		e.connections.Remove(conn.RemoteName())

		e.mu.Lock()
		if e.currentConn == conn {
			e.currentConn = nil
		}
		e.mu.Unlock()
	}()

	for {
		if !e.isRunning.Load() {
			return
		}

		path, err := conn.WaitFile()
		if err != nil {
			e.io.PrintF(hubIO.Hub, "Отключение или ошибка %s: %v", conn.RemoteName(), err)
			return
		}

		e.io.PrintF(hubIO.Hub, "Получен файл от %s: %s", conn.RemoteName(), path)
	}
}

func (e *Engine) inputLoop() {
	for {
		if !e.isRunning.Load() {
			return
		}

		input := e.io.Input()
		if input == "" {
			continue
		}

		if !isCommandForAgent(input) {
			go e.handleCommand(input)
		} else {
			go e.sendToAgent(input)
		}
	}
}

func (e *Engine) sendToAgent(data string) {
	e.mu.RLock()
	conn := e.currentConn
	e.mu.RUnlock()

	if conn == nil {
		e.io.PrintF(hubIO.Hub, "Нет выбранного соединения для отправки команды")
		return
	}

	err := conn.Send("%s", data)
	if err != nil {
		e.io.PrintF(hubIO.Hub, "Не удалось отправить: %v", err)
	}
}

func (e *Engine) setCurrentConn(name string) {
	conn := e.connections.Pick(name)
	if conn == nil {
		e.io.PrintF(hubIO.Hub, "Соединение %s не найдено", name)
		return
	}

	if c, ok := conn.(arcanum.Arcanum); ok {
		e.mu.Lock()
		e.currentConn = c
		e.mu.Unlock()

		e.io.PrintF(hubIO.Hub, "Выбран агент %s", name)
	} else {
		e.io.PrintF(hubIO.Hub, "Соединение %s не является Arcanum", name)
	}
}
