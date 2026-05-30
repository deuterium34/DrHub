package hubIO

const (
	// Стандартные префиксы
	Hub = "Hub"
)

type HubIO interface {
	// Выводит новую строчку, с префиксом автора, пример:
	// [Hub] New agent connected
	// [Agent #Tester] Hello
	PrintF(prefix, s string, args ...any)

	// Возвращает введенуню строку
	Input() string

	Clear()
}
