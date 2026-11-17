## digitalclock

Напишите HTTP-сервер, который по запросу `GET /?time=hh:mm:ss` возвращает PNG
с заданным временем. Часы задаются в 24-часовом формате, в каждой части
ровно две цифры.

Сервер должен слушать порт, переданный через аргумент `-port`.

### Примеры

После реализации запустите сервер из корня репозитория.

```sh
go run ./09-HTTP/digitalclock -port 6029
```

После запуска можно открыть в браузере `http://localhost:6029/?time=15:04:05` и получить png наподобие этой:

![Image description](assets/150405.png)

Если параметр `time` не задан (или равен ""), сервер должен вернуть текущее время.
В этом случае при обновлении страницы картинка должна меняться.

Целочисленный параметр `k` от 1 до 30 задаёт масштаб. Пропущенный или
пустой `k` означает 1.

http://localhost:6029/?time=15:04:05&k=15

![Image description](assets/150405_15.png)

На невалидных `time` и `k` сервер должен возвращать произвольное сообщение об ошибке и http status 400 (Bad Request):

```
$ curl -i "http://localhost:6029/?k=100" 
HTTP/1.1 400 Bad Request
Content-Type: text/plain; charset=utf-8
X-Content-Type-Options: nosniff
Date: Fri, 14 Feb 2020 02:02:41 GMT
Content-Length: 10

invalid k
```

В случае успеха приложение должно возвращать http status 200 (OK),
а также проставлять http header `Content-Type: image/png`:

```
$ curl -i "http://localhost:6029/"                   
HTTP/1.1 200 OK
Content-Type: image/png
Date: Fri, 14 Feb 2020 02:08:19 GMT
Content-Length: 193
...
```

### Формат

`hh:mm:ss`

В [./symbols.go](./symbols.go) определены строковые константы, кодирующие цифры и двоеточие.
Один символ константы (отличный от '\n') - 1 пиксель.
'.' должны кодироваться в белый цвет, '1' - в бирюзовый (переменная **Cyan** в [./symbols.go](./symbols.go)).
Все константы имеют одинаковую высоту `h`, все цифры имеют одинаковую ширину `w`.

`k` отличный от 1 (default) превращает каждый пиксель `p` картинки в блок `k x k` пикселей `p`.
Высота результирующей картинки - `h * k`, ширина - `(6 * w + 2 * w_colon) * k`,
где `w_colon` ширина константы, соответствующей ':'.

### Проверка решения

Из корня репозитория выполните следующую команду.

```sh
go test ./09-HTTP/digitalclock
```

### Подсказки

Прочитайте параметры через `r.URL.Query()`, затем постройте изображение в памяти.
В HTTP-обработчике `png.Encode` может записать PNG прямо в `http.ResponseWriter`.
Перед вызовом `Encode` установите `Content-Type: image/png`.

Пример создания PNG размером 5×5 с записью в стандартный вывод.

```go
package main

import (
    "image"
    "image/color"
    "image/png"
    "log"
    "os"
)

func main() {
    img := image.NewRGBA(image.Rect(0, 0, 5, 5))
    img.Set(2, 2, color.RGBA{R: 255, A: 255})
    if err := png.Encode(os.Stdout, img); err != nil {
        log.Fatal(err)
    }
}
```
