# cm-go-web-function

## ビルド

### Go の server のビルド

```sh
GOOS=linux GOARCH=arm64 go build -o ../entry/main ./cmd/server/main.go
```

### Go の server のビルド (CGO)

```sh
docker run --rm -v "$PWD/..":/src -w /src/handler golang:1.27 sh -c 'CGO_ENABLED=1 GOOS=linux go build -tags netcgo -o ../event/bootstrap ./cmd/event'
```

### Go の apache のビルド

```sh
GOOS=linux GOARCH=arm64 go build -o ../apache/main ./cmd/apache/main.go
```

## httpd.img の生成

`handler/cmd/apache` は、Apache httpd の OCI イメージ `handler/cmd/apache/httpd.img` をバイナリに埋め込みます。このファイルは容量が大きいため Git で管理していません。clone 後、`apache/main` をビルドする前に `handler/` で次のコマンドを実行して生成してください。

```sh
cd handler
go tool golinux save -o cmd/apache/httpd.img httpd:2.4-alpine
```

`golinux save` が書いたファイルは、同じバージョンの go-linux でしか読めません。golinux は `go.mod` の `tool` ディレクティブに登録しているため、`go tool golinux` は `go.mod` に記載されたバージョンを使います。go-linux のバージョンを上げたときは、httpd.img を生成し直してください。
