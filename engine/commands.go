package engine

import (
	"fmt"
	"strings"
	"xdx-drhub/config"
	"xdx-drhub/hubIO"

	"github.com/agnivade/levenshtein"
	arcanum "github.com/deuterium34/XdX-Arcanum"
)

func (e *Engine) handleCommand(input string) {
	command, args := ParseCommand(input)
	switch command {
	case "exit", "e":
		go e.exitCmd()
	case "home", "h":
		go e.homeCmd()
	case "clear", "cls":
		go e.clearCmd()
	case "select", "s":
		go e.selectCmd(args)
	case "list", "ls", "lst":
		go e.listCmd()
	case "current", "c":
		go e.currentCmd()
	case "send":
		go e.sendFilecmd(args)
	case "global":
		go e.globalCmd(args)
	case "reload":
		go e.reloadCmd()
	default:
		go e.defaultCmd(input)
	}
}

func ParseCommand(input string) (command, args string) {
	input = strings.TrimSpace(input)
	//input = strings.TrimPrefix(input, "/")

	parts := strings.SplitN(input, " ", 2)

	if len(parts) == 0 {
		return "", ""
	}

	command = parts[0]

	if len(parts) > 1 {
		args = strings.TrimSpace(parts[1])
	}

	return command, args
}

func FindClosestCommand(input string, allowedCommands []string) string {
	const maxErrorThreshold = 0.3

	input = strings.TrimSpace(strings.ToLower(input))
	if input == "" {
		return "Неизвестная команда"
	}

	bestMatch := ""
	minDistance := -1

	for _, cmd := range allowedCommands {
		cleanedCmd := strings.TrimSpace(strings.ToLower(cmd))

		if input == cleanedCmd {
			return cmd
		}

		distance := levenshtein.ComputeDistance(input, cleanedCmd)

		if minDistance == -1 || distance < minDistance {
			minDistance = distance
			bestMatch = cmd
		}
	}

	maxLength := len(input)
	if len(bestMatch) > maxLength {
		maxLength = len(bestMatch)
	}

	allowedErrors := float64(maxLength) * maxErrorThreshold

	if float64(minDistance) <= allowedErrors {
		return fmt.Sprintf("Возможно вы имели в виду %s?", bestMatch)
	}

	return "Неизвестная команда"
}

func (e *Engine) defaultCmd(input string) {
	cmds := []string{"exit", "home", "clear", "select", "list", "current", "send", "global"}

	suggestion := FindClosestCommand(input, cmds)
	e.io.PrintF(hubIO.Hub, "%s", suggestion)
}

func (e *Engine) exitCmd() {
	if e.currentConn != nil && e.cfg.Engine.AutoKill {
		e.sendToAgent("/kill")
	}
	e.Stop(ErrStopped)
}

func (e *Engine) homeCmd() {
	e.homePage()
}

func (e *Engine) clearCmd() {
	e.io.Clear()
}

func (e *Engine) selectCmd(args string) {
	e.setCurrentConn(args)
}

func (e *Engine) listCmd() {
	e.io.PrintF(hubIO.Hub, "Список соединений:")
	conns := e.connections.List()
	for _, conn := range conns {
		e.io.PrintF("", "\t- %s", conn)
	}
}

func (e *Engine) currentCmd() {
	if e.currentConn == nil {
		e.io.PrintF(hubIO.Hub, "Нет выбранного соединения")
		return
	}

	e.io.PrintF(hubIO.Hub, "Текущее соединение: %s", e.currentConn.RemoteName())
}

func (e *Engine) sendFilecmd(args string) {
	if e.currentConn == nil {
		e.io.PrintF(hubIO.Hub, "Нет выбранного соединения")
		return
	}

	e.io.PrintF(hubIO.Hub, "Отправка файла: %s", args)
	err := e.currentConn.SendFile(args)
	if err != nil {
		e.io.PrintF(hubIO.Hub, "Ошибка при отправке файла: %s", err)
	}
}

func (e *Engine) globalCmd(args string) {
	if args == "" {
		e.io.PrintF(hubIO.Hub, "Команда не может быть пустой")
		return
	}

	conns := e.connections.List()
	if len(conns) == 0 {
		e.io.PrintF(hubIO.Hub, "Нет активных соединений для отправки команды")
		return
	}

	var err error
	for _, name := range conns {
		conn := e.connections.Pick(name)
		if conn == nil {
			continue
		}

		c, ok := conn.(arcanum.Arcanum)
		if !ok {
			continue
		}

		err = c.Send("%s", args)
		if err != nil {
			e.io.PrintF(hubIO.Hub, "Ошибка при отправке команды на %s: %s", name, err)
			continue
		}

		e.io.PrintF(hubIO.Hub, "Команда отправлена на %s", name)
	}
}

func (e *Engine) reloadCmd() {
	newCfg, err := config.LoadConfig()
	if err != nil {
		e.io.PrintF(hubIO.Hub, "Ошибка при загрузке конфигурации: %s", err)
		return
	}

	e.Reload(*newCfg)
}
