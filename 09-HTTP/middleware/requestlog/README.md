# requestlog

Реализуйте middleware `Log` для логирования запросов.

Используйте [zap](https://github.com/uber-go/zap) и передавайте поля
отдельными аргументами, чтобы их можно было искать в журнале.

```go
logger.Info("failed to fetch URL",
  // Structured context as strongly typed Field values.
  zap.String("url", url),
  zap.Int("attempt", 3),
  zap.Duration("backoff", time.Second),
)
```

* До вызова следующего обработчика запишите `request started`.
* После обычного завершения запишите `request finished` с полями
  `duration` (время обработки) и `status_code` (итоговый код ответа типа `int`).
  Учитывайте первый итоговый статус. Запись тела или `Flush` без явного
  итогового статуса и обработчик без записи дают 200. Код можно получить
  через обёртку над `http.ResponseWriter` или хуки
  [httpsnoop](https://github.com/felixge/httpsnoop).
  `Flush` отправляет накопленный ответ. `httpsnoop.Wrap` сохраняет этот
  метод, если его поддерживает исходный writer, а хук `Flush` позволяет
  заметить вызов.
* Если обработчик вызвал `panic`, запишите `request panicked` с полем
  `duration` и пробросьте панику дальше.

В обеих записях должны быть `path` (`r.URL.Path`), `method` (`r.Method`)
и одинаковый `request_id`, уникальный для каждого запроса.
