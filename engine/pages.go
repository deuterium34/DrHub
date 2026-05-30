package engine

import (
	"fmt"
	"xdx-drhub/config"
	"xdx-drhub/hubIO"
)

func (e *Engine) homePage() {
	e.io.Clear()
	logo := `                        
  ▄▄▄▄▄▄        ▄▄▄  ▄▄▄             
 █▀██▀▀██      █▀██  ██         █▄   
   ██   ██ ▄     ██  ██         ██   
   ██   ██ ████▄ ██████   ██ ██ ████▄
 ▄ ██   ██ ██    ██  ██   ██ ██ ██ ██
 ▀██▀███▀ ▄█▀  ▀██▀  ▀██▄▄▀██▀█▄████▀
`
	info := `Интрумент "XdX Team" для управления всеми машинами с установленным DtRat`
	cfgstat := fmt.Sprintf(`
Текущая конфигурация:
	- Авто-выбор агента при подключении : %t
	- Авто-убийство агента при выходе   : %t
`, e.cfg.Engine.AutoSelect, e.cfg.Engine.AutoKill)

	cmds := fmt.Sprintf(`
Для отправки команды текущему агенту используйте префикс "%s":

Доступные команды для управления DrHub:
select, s <имя>  - Выбрать соединение для управления
send <путь>      - Отправить файл на текущего агента
global <команда> - Отправить команду на все соединения
reload           - Перезагрузить конфигурацию, без потери соединений
home, h          - Вернутся на эту страницу
clear, cls       - Очистка экрана
list, ls, lst    - Список соединений
current, c       - Показать текущее соединение
exit, e          - Выход`, AgentCommandPrefix)

	e.io.PrintF(hubIO.Hub, "%s%s\n%s\n%s\n%s", logo, config.HubVersion, info, cfgstat, cmds)
}
