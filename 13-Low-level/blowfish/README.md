# blowfish

Бонусная задача. Напишите обёртку на cgo для блочного шифра Blowfish
из OpenSSL. Тип `*Blowfish` должен реализовать [`cipher.Block`].

- `New(key []byte) *Blowfish` готовит ключ. Допустимая длина — от 1 до 56
  байт. При другой длине вызовите `panic`.
- `BlockSize()` возвращает 8. `Encrypt(dst, src)` и `Decrypt(dst, src)`
  читают первые 8 байт `src` и записывают результат в первые 8 байт
  `dst`. Остальные байты остаются прежними.
- Операции поддерживают передачу одного буфера как `src` и `dst`.
  При частичном пересечении первых блоков или нехватке байтов вызовите
  `panic`. Сами операции над блоком не должны выделять память.

Для подготовки ключа используйте `BF_set_key`, а для обработки блока —
`BF_ecb_encrypt` с режимом `BF_ENCRYPT` или `BF_DECRYPT`.
OpenSSL помечает эти функции устаревшими с версии 3.0. Здесь они нужны
для практики вызовов C из Go. [Документация OpenSSL].

## Сборка

Нужны C-компилятор, `pkg-config` и заголовки OpenSSL.
На Debian или Ubuntu установите `build-essential`, `pkg-config`
и `libssl-dev`. На macOS с Homebrew выполните:

```sh
brew install openssl@3 pkgconf
export PKG_CONFIG_PATH="$(brew --prefix openssl@3)/lib/pkgconfig"
```

Из корня репозитория запустите:

```sh
pkg-config --modversion libcrypto
CGO_ENABLED=1 go test ./13-Low-level/blowfish
```

[`cipher.Block`]: https://pkg.go.dev/crypto/cipher#Block
[Документация OpenSSL]: https://docs.openssl.org/3.0/man3/BF_encrypt/
