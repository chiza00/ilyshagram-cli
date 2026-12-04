# Плагины igcli

Плагин igcli это папка с `plugin.json` и Python-скриптом. Клиент запускает
скрипт отдельным процессом и общается с ним через JSON Lines по stdin/stdout.
Плагин может добавить команду в меню `g p`, показать уведомление, прочитать
чаты, историю, профиль или список подарков. Отправка сообщений и работа с
подарками требуют явного разрешения в манифесте.

Веб-версия этого руководства: [site/plugins.html](../site/plugins.html).

## Где лежат плагины

По умолчанию:

```text
C:\Users\<вы>\.config\igcli\plugins\<имя-плагина>\
```

Другую папку можно указать переменной окружения `IGCLI_PLUGINS_DIR` или
флагом `--dir` у команды `igcli plugins`.

Пример структуры:

```text
~/.config/igcli/plugins/
  hello/
    plugin.json
    main.py
```

## Манифест

`plugin.json`:

```json
{
  "name": "hello",
  "version": "1.0.0",
  "description": "Минимальный плагин",
  "entry": "main.py",
  "permissions": ["ui", "read"]
}
```

Поля:

- `name` - короткое имя, попадает в меню и в имя команды;
- `version` - версия плагина, строка;
- `description` - что делает плагин;
- `entry` - файл относительно папки плагина, по умолчанию `main.py`;
- `permissions` - список разрешений: `read`, `send`, `ui`. `*` выдаёт все.

Без разрешений команда может работать только со своим контекстом, без
доступа к аккаунту. Это осознанное ограничение, а не ошибка.

## Минимальный плагин

```python
from igcli_plugin import Plugin

plugin = Plugin("hello", version="1.0.0")


@plugin.command("hello", title="Say hello", description="Показать приветствие")
def hello(ctx):
    ctx.toast("Привет из Python")
    return "Привет, %s!" % (ctx.self_name or "мир")


if __name__ == "__main__":
    plugin.run()
```

Сохраните это в `~/.config/igcli/plugins/hello/main.py`, создайте рядом
`plugin.json` с `"permissions": ["ui"]` и перезапустите `igcli`. Меню
плагинов открывается по `g p`.

## Контекст команды

В обработчик приходит `Context`:

| Поле | Значение |
| --- | --- |
| `chat_id` | ID открытого чата, `0` если чат не открыт |
| `chat_title` | название открытого чата |
| `message_id` | ID выбранного сообщения, `0` если ничего не выбрано |
| `message_text` | текст выбранного сообщения |
| `self_id` | ID вашего аккаунта |
| `self_name` | ваше имя |
| `self_username` | ваш username без `@` |

Если у команды в манифесте `"args": "text"`, клиент покажет поле ввода. В
будущих версиях текст будет приходить отдельным полем, пока используйте
`message_text` или диалог, который плагин рисует сам через уведомления.

## Python SDK

SDK лежит в `internal/plugins/sdk/igcli_plugin.py` и встраивается в бинарник.
Хост выставляет его через `PYTHONPATH`, поэтому импорт работает без установки
пакета.

### `Plugin`

```python
plugin = Plugin(name="my-plugin", version="1.0.0", description="...")
```

`@plugin.command(name, title, description, args)` регистрирует команду.
`plugin.run()` запускает цикл протокола.

### `Context`

- `ctx.toast(text)` - короткое уведомление в правом верхнем углу;
- `ctx.chats(limit=30)` - список чатов;
- `ctx.history(chat_id, before=0, limit=20)` - история сообщений;
- `ctx.send(chat_id, text)` - поставить сообщение в очередь;
- `ctx.profile(user_id)` - профиль пользователя;
- `ctx.gifts(user_id=0, offset="", limit=30)` - подарки профиля.

Методы, которым нужно разрешение, вернут ошибку, если его нет в манифесте.
`ctx.send` требует `send`, чтения требуют `read`, уведомления требуют `ui`.

## Разрешения

| Разрешение | Что открывает |
| --- | --- |
| `read` | чаты, история, профили, подарки |
| `send` | `messages.send` |
| `ui` | `ui.toast` |

Плагин работает с правами вашего пользователя Windows и не является
песочницей. Ставьте только те плагины, которым доверяете. Разрешения
ограничивают API igcli, но не файловую систему и не сеть, доступные самому
Python.

## Пример: сводка чата

```python
from collections import Counter
from igcli_plugin import Plugin

plugin = Plugin("chat_summary", version="1.0.0")


@plugin.command("summary", title="Summarize this chat")
def summary(ctx):
    if not ctx.chat_id:
        return "Сначала откройте чат."
    messages = ctx.history(ctx.chat_id, limit=50)
    senders = Counter((m.get("sender_name") or "unknown") for m in messages)
    lines = ["Сообщений: %d" % len(messages)]
    for name, count in senders.most_common(5):
        lines.append("%s: %d" % (name, count))
    return "\n".join(lines)


if __name__ == "__main__":
    plugin.run()
```

Манифест:

```json
{
  "name": "chat_summary",
  "version": "1.0.0",
  "entry": "main.py",
  "permissions": ["read", "ui"]
}
```

## Протокол

Хост и плагин обмениваются объектами JSON, по одному на строку. Запрос:

```json
{"jsonrpc":"2.0","id":2,"method":"command.run","params":{"command":"hello","context":{"chat_id":123,"chat_title":"Team","self":{"id":7,"name":"Ada","username":"ada"}}}}
```

Ответ:

```json
{"jsonrpc":"2.0","id":2,"result":"Готово"}
```

Плагин может вызвать хост, отправив запрос с тем же полем `id` и методом
`chats.list`, `messages.history`, `messages.send`, `profile.get`,
`gifts.list` или `ui.toast`. Хост ответит `result` или `error`. Идентификаторы
хоста начинаются с 1000, SDK использует отрицательные IDs, поэтому ответы не
путаются.

Стартовый обмен:

```json
{"jsonrpc":"2.0","id":1,"method":"hello","params":{"protocol":1,"host":"igcli"}}
```

Плагин отвечает именем, версией и списком команд. Хост запускает плагин один
раз и переиспользует процесс.

## Проверка

```powershell
igcli plugins
igcli plugins --dir .\plugins\examples
```

Команда загружает манифесты, запускает Python и печатает команды. Если плагин
не появился, запустите `igcli -e` и посмотрите
`~/.local/state/igcli/igcli.log`: причины пропуска пишутся туда.

## Ограничения

- Плагины запускаются только при старте окна igcli. Установка нового плагина
  требует перезапуска.
- Команды выполняются по одной, без параллельных вызовов внутри одного окна.
- Один вызов команды или хоста ограничен 20 секундами, после чего менеджер
  сообщает таймаут.
- Нет событийного API для входящих сообщений в 1.0.0. Команда получает
  контекст на момент запуска.
- Нет установки из интернета: плагин это папка, которую вы положили сами.
- Аргументы команды `"args": "text"` пока не имеют отдельного поля ввода.
  Используйте выделенное сообщение или собственный диалог.
