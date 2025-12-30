//go:build go1.22

package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/quic-go/quic-go/qlog"

	"github.com/quic-go/quic-go"

	"github.com/quic-go/quic-go/http3"
)

func runClient(url string, attempts int, timeout time.Duration) error {
	pool, err := x509.SystemCertPool()
	if err != nil {
		return err
	}
	transport := &http3.Transport{
		TLSClientConfig: &tls.Config{
			RootCAs:            pool,
			InsecureSkipVerify: true,
			KeyLogWriter:       os.Stdout,
			NextProtos:         []string{http3.NextProtoH3},
		},
		QUICConfig: &quic.Config{
			Tracer: qlog.DefaultConnectionTracer,
		},
	}
	defer transport.Close()
	client := &http.Client{
		Transport: transport,
		Timeout:   timeout,
	}
	for i := 0; i < attempts; i++ {
		req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
		if err != nil {
			return err
		}

		res, err := client.Do(req)
		if err != nil {
			return err
		}
		data, readErr := io.ReadAll(res.Body)
		_ = res.Body.Close()
		if readErr != nil {
			return readErr
		}
		fmt.Println("收到返回值", string(data))
	}

	return nil
}
