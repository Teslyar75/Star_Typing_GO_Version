#!/usr/bin/env bash
# Проверка установленного пакета: запуск, интерфейс, данные, голоса, повторный запуск, остановка.
set -euo pipefail
base=http://127.0.0.1:18095
star-typing --no-browser > run.log 2>&1 &
for _ in $(seq 60); do curl -sf "$base/" -o page.html && break; sleep 1; done
grep -qi '<div id="root"' page.html || { cat run.log; echo "интерфейс не открылся"; exit 1; }

need() {   # адрес, что должно быть в ответе, наименьший размер
    curl -sf "$base$1" -o answer.json || { echo "нет ответа: $1"; exit 1; }
    grep -q "$2" answer.json && [ "$(stat -c %s answer.json)" -ge "$3" ] || { echo "мало данных: $1"; head -c 300 answer.json; exit 1; }
    echo "есть: $1 ($(stat -c %s answer.json) байт)"
}
need "/api/english/words?limit=50" '"' 2000
need "/api/lounge/courses" 'python' 500
need "/api/lounge/courses/player" 'usePlayerStore' 50000
need "/api/missions/drills?lang=en" 'title' 500
[ -s "$HOME/.local/share/star-typing/star_typing.db" ] || { echo "нет базы"; exit 1; }

echo "жду, пока программа сама поставит живые голоса"
for _ in $(seq 90); do [ -x "$HOME/.local/share/star-typing/voice/bin/edge-tts" ] && break; sleep 2; done
[ -x "$HOME/.local/share/star-typing/voice/bin/edge-tts" ] || { cat "$HOME/.local/share/star-typing/voice-install.log"; exit 1; }
sleep 2
if curl -sfG "$base/api/tts" --data-urlencode "text=Привет, пилот" -d voice=ru-RU-DmitryNeural -o voice.mp3 && [ "$(stat -c %s voice.mp3)" -gt 3000 ]; then
    echo "живой голос работает: $(stat -c %s voice.mp3) байт"
else
    echo "::warning::сервис голосов не ответил машине GitHub — программа в этом случае читает голосом браузера"
fi

timeout 20 star-typing --no-browser > second.log 2>&1 || true
grep -q "уже работает" second.log || { echo "вторая копия не узнала первую"; exit 1; }
star-typing --stop
for _ in $(seq 20); do curl -sf "$base/" -o /dev/null || { echo "остановлена"; exit 0; }; sleep 1; done
echo "не остановилась"; exit 1
