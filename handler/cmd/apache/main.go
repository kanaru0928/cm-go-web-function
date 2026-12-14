package main

import (
	"bytes"
	"context"
	_ "embed"
	"log"
	"os"
	"os/signal"
	"syscall"

	linux "github.com/goccy/go-linux"
	"github.com/goccy/go-linux/oci"
)

// guestAddr は VM 内で Apache httpd が待ち受けるアドレス。
const guestAddr = "127.0.0.1:80"

// httpd.img は `golinux save -o httpd.img httpd:2.4-alpine` で生成した linux/arm64 イメージ。
//
//go:embed httpd.img
var httpdImage []byte

func main() {
	endpoint, ok := os.LookupEnv("AWS_LAMBDA_HTTP_ENDPOINT")
	if !ok {
		log.Fatal("AWS_LAMBDA_HTTP_ENDPOINT environment variable is not set")
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	image, err := oci.Read(bytes.NewReader(httpdImage))
	if err != nil {
		log.Fatalf("failed to read image: %v", err)
	}

	vm, err := linux.New(linux.Config{Image: image})
	if err != nil {
		log.Fatalf("failed to create VM: %v", err)
	}
	defer vm.Close()

	// httpd のログを標準出力・標準エラー出力へ流す（CloudWatch Logs へ送られる）
	httpd := vm.Entrypoint()
	httpd.Stdout = os.Stdout
	httpd.Stderr = os.Stderr
	if err := httpd.Start(ctx); err != nil {
		log.Fatalf("failed to start httpd: %v", err)
	}

	if err := vm.WaitFor(ctx, "tcp", guestAddr); err != nil {
		log.Fatalf("httpd did not become ready: %v", err)
	}

	if _, err := vm.Publish("tcp", endpoint, guestAddr); err != nil {
		log.Fatalf("failed to publish %s: %v", endpoint, err)
	}
	log.Printf("httpd is listening on %s", endpoint)

	// httpd が終了するか、シグナルを受けるまでブロックする
	done := make(chan error, 1)
	go func() { done <- httpd.Wait() }()

	select {
	case err := <-done:
		log.Fatalf("httpd exited: %v", err)
	case <-ctx.Done():
		log.Print("shutting down")
	}
}
