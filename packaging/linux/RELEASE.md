## Ubuntu — одной командой

Откройте «Терминал» (Ctrl+Alt+T), вставьте строку и нажмите Enter. Ubuntu один раз спросит ваш пароль.

```bash
wget -O /tmp/star-typing.deb https://github.com/Teslyar75/Star_Typing_GO_Version/releases/latest/download/star-typing-ubuntu-amd64.deb && sudo apt update && sudo apt install -y /tmp/star-typing.deb && star-typing
```

Дальше программа есть в меню приложений: **Star Typing**. Больше ничего искать и ставить не нужно: словари, уроки и база уже внутри, а живые голоса программа докачает сама при первом запуске.

- Откроется отдельным окном, если на компьютере есть Chrome, Chromium или Edge, иначе — вкладкой в вашем браузере.
- Закрыть программу: правый щелчок по значку → «Закрыть Star Typing».
- Прогресс хранится в папке `~/.local/share/star-typing`.
- Обновить — та же команда. Удалить — `sudo apt remove star-typing`.

## Windows

Скачайте `star-typing-windows.exe` и запустите. Если Windows предупредит о неизвестном издателе: «Подробнее» → «Выполнить в любом случае».
