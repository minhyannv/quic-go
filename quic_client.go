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

func runClient(
	url string,
	attempts int,
	timeout time.Duration,
	caFile string,
	insecure bool,
	mtls bool,
	clientCertFile string,
	clientKeyFile string,
) error {

	// Keep this intentionally simple and explicit (similar to common examples):
	// build a RootCAs pool from the provided CA file.
	tlsConf := &tls.Config{
		MinVersion:         tls.VersionTLS13,
		InsecureSkipVerify: insecure,
		NextProtos:         []string{http3.NextProtoH3},
		KeyLogWriter:       os.Stdout,
	}

	if !insecure {
		caCert, err := os.ReadFile(caFile)
		if err != nil {
			return fmt.Errorf("os.ReadFile error: %w", err)
		}
		caPool := x509.NewCertPool()
		if !caPool.AppendCertsFromPEM(caCert) {
			return fmt.Errorf("no valid CA certificates found in %s", caFile)
		}
		tlsConf.RootCAs = caPool
	}

	if mtls {
		cert, err := tls.LoadX509KeyPair(clientCertFile, clientKeyFile)
		if err != nil {
			return err
		}
		tlsConf.Certificates = []tls.Certificate{cert}
	}

	transport := &http3.Transport{
		TLSClientConfig: tlsConf,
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
