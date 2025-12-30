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
	certFile := flag.String("cert", "./cert.pem", "TLS certificate file for server")
	keyFile := flag.String("key", "./priv.key", "TLS private key file for server")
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
		if err := runServer(*addr, *certFile, *keyFile); err != nil {
			log.Fatal(err)
		}
	case "client":
		log.Printf("starting HTTP/3 client, url=%s", *url)
		if err := runClient(*url, *attempts, *timeout); err != nil {
			log.Fatal(err)
		}
	default:
		log.Fatal(fmt.Errorf("unknown -mode %q (expected server or client)", *mode))
	}
}
