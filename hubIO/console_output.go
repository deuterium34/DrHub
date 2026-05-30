package hubIO

import (
	"bufio"
	"fmt"
	"os"
	"runtime"
	"strings"
	"sync"
	"syscall"
)

// Константы для удобного использования цветов в коде
const (
	ColorReset  = "\033[0m"
	ColorRed    = "\033[31m"
	ColorGreen  = "\033[32m"
	ColorYellow = "\033[33m"
	ColorBlue   = "\033[34m"
	ColorPurple = "\033[35m"
	ColorCyan   = "\033[36m"
	ColorWhite  = "\033[37m"
)

type ConsoleIO struct {
	reader *bufio.Reader
	mu     sync.Mutex
	prefix string
}

func initWindowsTerminal() {
	if runtime.GOOS != "windows" {
		return
	}
	var handle = syscall.Handle(os.Stdout.Fd())
	var mode uint32

	err := syscall.GetConsoleMode(handle, &mode)
	if err != nil {
		return
	}

	mode |= 0x0004
	_, _, _ = syscall.NewLazyDLL("kernel32.dll").NewProc("SetConsoleMode").Call(uintptr(handle), uintptr(mode))
}

func NewConsoleIO() *ConsoleIO {
	initWindowsTerminal()

	return &ConsoleIO{
		reader: bufio.NewReader(os.Stdin),
		prefix: "> ", // Замени на Hub + "> ", если нужно
	}
}

func (c *ConsoleIO) PrintF(prefix, s string, args ...any) {
	c.mu.Lock()
	defer c.mu.Unlock()

	var colorCode string
	if prefix == Hub {
		colorCode = ColorGreen
	} else {
		colorCode = ColorYellow
	}

	fmt.Print("\r\033[K")

	msg := fmt.Sprintf(s, args...)
	if prefix != "" {
		cleanHeader := fmt.Sprintf("[%s] ", prefix)
		spaces := strings.Repeat(" ", len(cleanHeader))
		msgWithOffsets := strings.ReplaceAll(msg, "\n", "\n"+spaces)

		if colorCode != "" {
			fmt.Printf("%s[%s]%s %s\n", colorCode, prefix, ColorReset, msgWithOffsets)
		} else {
			fmt.Printf("%s%s\n", cleanHeader, msgWithOffsets)
		}
	} else {
		fmt.Printf("%s\n", msg)
	}

	fmt.Print(c.prefix)
}

func (c *ConsoleIO) Input() string {
	text, err := c.reader.ReadString('\n')
	if err != nil {
		return ""
	}

	c.mu.Lock()
	fmt.Print(c.prefix)
	c.mu.Unlock()

	return strings.TrimRight(text, "\r\n")
}

func (c *ConsoleIO) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()

	fmt.Print("\033[H\033[2J")
	fmt.Print(c.prefix)
}
