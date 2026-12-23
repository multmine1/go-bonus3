[Подсчёт строк и слов](stage-1/README.md) → [отмена по таймауту](stage-2/README.md) → [HTTP и очередь задач](stage-3/README.md).

Запуск из корня репозитория

```sh
(cd stage-1 && go run ./cmd/fileproc -workers=4 fileproc.go go.mod)
(cd stage-2 && go run ./cmd/fileproc -workers=4 -timeout=3s fileproc.go go.mod)
(cd stage-3 && go run ./cmd/server -addr=127.0.0.1:8033)
```

В другом терминале

```sh
curl -i http://127.0.0.1:8033/enqueue
```

Остановка сервера по Ctrl+C.

Проверка всех этапов

```sh
for dir in stage-1 stage-2 stage-3; do (cd "$dir" && go test -race ./...) || break; done
```
