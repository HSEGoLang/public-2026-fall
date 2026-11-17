## firewall

Напишите файрвол на Go. Это обратный прокси между клиентом и одним защищаемым сервисом.

Правила загружаются при запуске. Для запроса выбирается правило с `endpoint`,
точно совпадающим с `URL.Path` запроса, который прокси отправит сервису.
Если у адреса сервиса есть префикс пути, он входит в этот путь. При отсутствии
правила запрос и ответ проходят через прокси.
Формат конфигурации показан в [example.yaml](./configs/example.yaml).
В конфигурации пути уникальны, регулярные выражения корректны, а тела запросов
и ответов помещаются в память.

1. До обращения к сервису проверьте `required_headers` (хотя бы одно непустое значение
   каждого заголовка), `forbidden_headers` (регулярное выражение на каждую строку
   `Имя: значение` отдельно), `forbidden_user_agents`, `max_request_length_bytes`
   и `forbidden_request_re`. Проверки действуют и для запросов без тела.
2. После ответа сервиса проверьте `forbidden_response_codes`,
   `max_response_length_bytes` и `forbidden_response_re`.

Лимиты измеряются в байтах тела и включают граничное значение. Если после
чтения тело должно уйти дальше, восстановите его из прочитанных байтов.
`httputil.ReverseProxy` умеет пересылать HTTP-запросы и ответы, а
`http.RoundTripper` позволяет проверить их на границе с сервисом.
Проверяйте заголовки из `Request.Header` в исходящем запросе прокси.
Прокси убирает заголовки конкретного соединения, например `Connection`.
Значение `Host` проверяйте отдельно через `Request.Host`.

При срабатывании любого правила клиент получает статус 403 и тело `Forbidden`
без перевода строки. Если тело требуется для проверки, но прочитать его
не удалось, ответьте так же. Если прокси не смог получить ответ от сервиса,
верните 502.

Сервер должен принимать следующие аргументы:
* `-service-addr` - URL защищаемого сервиса, включая схему `http://` или `https://`
* `-conf` - путь к .yaml конфигу с правилами
* `-addr` - адрес, на котором будет развёрнут файрвол

## Примеры

Из корня репозитория запустите [сервис](./cmd/service/main.go), который возвращает полученное тело.

```sh
go run ./09-HTTP/firewall/cmd/service -port 8080
```

```sh
$ curl -sS http://localhost:8080/list -d 'abcdefghijklmnopqrstuvwxyz' -w '\nHTTP %{http_code}\n'
abcdefghijklmnopqrstuvwxyz
HTTP 200
```

После реализации в другом терминале запустите файрвол.

```sh
go run ./09-HTTP/firewall/cmd/firewall \
  -service-addr http://localhost:8080 -addr localhost:8081 \
  -conf ./09-HTTP/firewall/configs/example.yaml
```

Тот же запрос через файрвол превышает лимит `max_request_length_bytes: 20`.

```sh
$ curl -sS http://localhost:8081/list -d 'abcdefghijklmnopqrstuvwxyz' -w '\nHTTP %{http_code}\n'
Forbidden
HTTP 403
```

Проверка из корня репозитория.

```sh
go test ./09-HTTP/firewall/...
```

## Документация

* [httputil.ReverseProxy](https://pkg.go.dev/net/http/httputil#ReverseProxy)
* [yaml](https://pkg.go.dev/gopkg.in/yaml.v3)
* [regexp](https://pkg.go.dev/regexp)
