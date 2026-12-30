## Ubuntu — одной командой

Откройте «Терминал» (Ctrl+Alt+T), вставьте строку и нажмите Enter. Ubuntu один раз спросит ваш пароль.

```bash
wget -O /tmp/star-typing.deb https://github.com/Teslyar75/Star_Typing_GO_Version/releases/latest/download/star-typing-ubuntu-amd64.deb && sudo apt update && sudo apt install -y /tmp/star-typing.deb && star-typing
```

Дальше программа есть в меню приложений: **Star Typing**.

## Fedora — одной командой

Откройте «Терминал», вставьте строку и нажмите Enter. Fedora один раз спросит ваш пароль.

```bash
curl -fL -o /tmp/star-typing.rpm https://github.com/Teslyar75/Star_Typing_GO_Version/releases/latest/download/star-typing-fedora-x86_64.rpm && sudo dnf install -y /tmp/star-typing.rpm && star-typing
```

Дальше программа есть в меню приложений: **Star Typing**.

## Windows

Скачайте `star-typing-windows.exe` и запустите. Если Windows предупредит о неизвестном издателе: «Подробнее» → «Выполнить в любом случае».

[Полная инструкция: установка, обновление, если что-то не работает](https://github.com/Teslyar75/Star_Typing_GO_Version#readme)
