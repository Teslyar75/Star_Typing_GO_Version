# Star Typing — настольная Go-версия

Офлайн-приложение Star Typing для Windows 11 и Linux. Оболочка поднимает то же чистое Go-ядро, что и [Go_Web_Star_Typing](https://github.com/Teslyar75/Go_Web_Star_Typing), открывает интерфейс в окне приложения и хранит прогресс в SQLite-файле `star_typing.db`.

Это **Stage 10b**: продукт `Star_Typing_GO_Version` импортирует публичный пакет `github.com/Teslyar75/Go_Web_Star_Typing/pkg/desktop`. Сборка не требует CGO (`CGO_ENABLED=0`).

Связанные репозитории:

- ядро и веб-сервер: [Go_Web_Star_Typing](https://github.com/Teslyar75/Go_Web_Star_Typing)
- веб-оболочка: [Web_Star_Typing_GO_Version](https://github.com/Teslyar75/Web_Star_Typing_GO_Version)
- эталон рабочего стола: [My_Stamina](https://github.com/Teslyar75/My_Stamina)

Версия ядра закреплена в `go.mod`. Чтобы править ядро рядом, создайте `go.work` с папками проекта и `../Go_Web_Star_Typing`.

## Скачать и запустить

### Ubuntu — одной командой

Откройте «Терминал» (Ctrl+Alt+T), вставьте строку и нажмите Enter. Ubuntu один раз спросит ваш пароль.

```bash
wget -O /tmp/star-typing.deb https://github.com/Teslyar75/Star_Typing_GO_Version/releases/latest/download/star-typing-ubuntu-amd64.deb && sudo apt update && sudo apt install -y /tmp/star-typing.deb && star-typing
```

Дальше программа есть в меню приложений: **Star Typing**. Больше ничего искать и ставить не нужно: словари, уроки и база уже внутри, а живые голоса программа докачает сама при первом запуске.

- Откроется отдельным окном, если на компьютере есть Chrome, Chromium или Edge, иначе — вкладкой в вашем браузере.
- Закрыть программу: правый щелчок по значку → «Закрыть Star Typing».
- Прогресс хранится в папке `~/.local/share/star-typing`.
- Обновить — та же команда. Удалить — `sudo apt remove star-typing`.

### Windows

Скачайте `star-typing-windows.exe` и запустите. Если Windows предупредит о неизвестном издателе: «Подробнее» → «Выполнить в любом случае».

Ниже — для тех, кто собирает программу сам.

## Что нужно

- Go 1.27.5
- Windows 11: Microsoft Edge (есть в системе) или Google Chrome
- Linux: Chromium, Google Chrome или Microsoft Edge; если их нет, откроется системный браузер через `xdg-open`

Интернет для самой тренировки не нужен: словари, языки и API Stage 1–9 уже внутри ядра. Сеть понадобится только для необязательных внешних сервисов вроде радио и каталога Gutenberg.

## Сборка

Linux:

```bash
bash scripts/build-linux.sh
```

Windows (PowerShell):

```powershell
powershell -File scripts/build-windows.ps1
```

Оба скрипта ставят `CGO_ENABLED=0` и кладут один файл в `dist/`: `startyping-desktop` или `startyping-desktop.exe`.

Вручную:

```bash
CGO_ENABLED=0 go build -trimpath -o dist/startyping-desktop ./cmd/startyping-desktop
```

```powershell
$env:CGO_ENABLED = "0"
go build -trimpath -o dist/startyping-desktop.exe ./cmd/startyping-desktop
```

Кросс-сборка Windows с Linux:

```bash
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -o dist/startyping-desktop.exe ./cmd/startyping-desktop
```

## Запуск

Linux:

```bash
./dist/startyping-desktop
```

Windows 11:

```powershell
.\dist\startyping-desktop.exe
```

Приложение слушает `127.0.0.1:18095` (занят — любой свободный порт), печатает адрес и открывает окно. На Windows 11 сначала ищется Edge, затем Chrome: запуск идёт в режиме `--app=<url>` с отдельным профилем, поэтому окно выглядит как отдельная программа. Если Chromium-браузера нет, открывается системный браузер.

Остановка: закройте консоль или нажмите Ctrl+C. Процесс корректно гасит HTTP-сервер и закрывает базу.

Проверка без окна (тесты, сервер без монитора):

```bash
./dist/startyping-desktop --no-browser
```

## Где лежит база

По умолчанию `star_typing.db` создаётся в пользовательском каталоге данных:

| Система | Каталог |
|---|---|
| Windows | `%LOCALAPPDATA%\StarTyping` |
| Linux | `$XDG_DATA_HOME/star-typing` или `~/.local/share/star-typing` |
| macOS | `~/Library/Application Support/StarTyping` |

Рядом появляются `jwt_secret`, кэш озвучки и профиль окна браузера.

## Общая база с Go_Web_Star_Typing

Веб-сервер и настольное приложение используют одну схему SQLite. Можно указать уже существующий файл:

```bash
./dist/startyping-desktop --db /path/to/star_typing.db
```

```powershell
$env:DATABASE = "D:\StarTyping\star_typing.db"
.\dist\startyping-desktop.exe
```

Не запускайте два процесса на одном файле одновременно: сначала остановите веб-сервер `startyping serve` / `startyping desktop`, затем откройте настольную версию, или наоборот.

## Импорт профилей My_Stamina

Каталог профилей Python-эталона задаётся переменной `DESKTOP_DATA_DIR` (или флагом `--desktop-dir`). После этого вход с позывным и PIN эталона идёт через `POST /api/pilots/login-desktop`: ядро читает PIN из профиля My_Stamina и при первом успешном входе создаёт пилота в `star_typing.db`.

Linux:

```bash
DESKTOP_DATA_DIR="$HOME/My_Stamina/data" ./dist/startyping-desktop
```

Windows:

```powershell
$env:DESKTOP_DATA_DIR = "D:\My_Stamina\data"
.\dist\startyping-desktop.exe
```

Без `DESKTOP_DATA_DIR` вход `login-desktop` отвечает, что данные рабочего стола недоступны. Обычная регистрация пилота в самом приложении работает и без My_Stamina.

## Флаги и переменные

| Флаг | Переменная | Смысл |
|---|---|---|
| `--listen` | `LISTEN` | адрес HTTP; по умолчанию `127.0.0.1:0` |
| `--db` | `DATABASE` | путь к `star_typing.db` |
| `--data-dir` | `DATA_DIR` | каталог данных |
| `--web-dir` | `WEB_DIR` | готовая веб-сборка интерфейса (`frontend/dist`) |
| `--mobile-dir` | `MOBILE_MODULE_DIR` | веб-сборка модуля MyLingoStar |
| `--desktop-dir` | `DESKTOP_DATA_DIR` | профили My_Stamina |
| `--no-browser` | | не открывать окно |

Если `WEB_DIR` не задан, ядро показывает встроенную запасную страницу. Полноценный интерфейс берётся из собранного фронта веб-версии: укажите `WEB_DIR` на клон с `frontend/dist`.

## Проверка

```bash
gofmt -l .
go vet ./...
go test ./...
CGO_ENABLED=0 go build -trimpath -o dist/startyping-desktop ./cmd/startyping-desktop
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -o dist/startyping-desktop.exe ./cmd/startyping-desktop
```
