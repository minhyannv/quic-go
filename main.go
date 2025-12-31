//go:build go1.22

package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"
)

func main() {
	mode := flag.String("mode", "server", "run mode: server or client")
	addr := flag.String("addr", ":8888", "server listen address, e.g. :8888")
	url := flag.String("url", "https://127.0.0.1:8888/quic", "request URL when mode=client")
	certFile := flag.String("cert", "./certs/server.crt", "server TLS certificate file")
	keyFile := flag.String("key", "./certs/server.key", "server TLS private key file")
	caFile := flag.String("ca", "./certs/ca.crt", "CA certificate file (verify server; and verify client certs when -mtls)")
	mtls := flag.Bool("mtls", false, "enable mutual TLS (mTLS): server verifies client cert, client sends cert")
	clientCertFile := flag.String("client-cert", "./certs/client.crt", "client certificate file (for mTLS)")
	clientKeyFile := flag.String("client-key", "./certs/client.key", "client private key file (for mTLS)")
	insecure := flag.Bool("insecure", false, "skip server certificate verification (NOT recommended)")
	attempts := flag.Int("attempts", 3, "number of requests when mode=client")
	timeout := flag.Duration("timeout", 2*time.Second, "HTTP client timeout when mode=client")
	qlogDir := flag.String("qlogdir", "", "if set, write qlog to this directory (sets QLOGDIR)")
	flag.Parse()

	if *qlogDir != "" {
		if err := os.Setenv("QLOGDIR", *qlogDir); err != nil {
			log.Fatalf("failed to set QLOGDIR: %v", err)
		}
	}

	switch *mode {
	case "server":
		log.Printf("starting HTTP/3 server on %s", *addr)
		if err := runServer(*addr, *certFile, *keyFile, *caFile, *mtls); err != nil {
			log.Fatal(err)
		}
	case "client":
		log.Printf("starting HTTP/3 client, url=%s", *url)
		if err := runClient(*url, *attempts, *timeout, *caFile, *insecure, *mtls, *clientCertFile, *clientKeyFile); err != nil {
			log.Fatal(err)
		}
	default:
		log.Fatal(fmt.Errorf("unknown -mode %q (expected server or client)", *mode))
	}
}
