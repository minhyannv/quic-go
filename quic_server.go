//go:build go1.22

package main

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net/http"
	"os"

	"github.com/quic-go/quic-go"
	"github.com/quic-go/quic-go/qlog"

	"github.com/quic-go/quic-go/http3"

	"github.com/google/uuid"
)

func runServer(addr string, certFile string, keyFile string, caFile string, mtls bool) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/quic", func(w http.ResponseWriter, r *http.Request) {
		fmt.Printf("request %+v \n", r.Header)
		_, _ = w.Write([]byte(uuid.New().String()))
	})

	cert, err := tls.LoadX509KeyPair(certFile, keyFile)
	if err != nil {
		return err
	}

	tlsConf := &tls.Config{
		MinVersion:   tls.VersionTLS13,
		Certificates: []tls.Certificate{cert},
		NextProtos:   []string{http3.NextProtoH3},
	}

	if mtls {
		caCert, err := os.ReadFile(caFile)
		if err != nil {
			return fmt.Errorf("os.ReadFile error: %w", err)
		}
		caPool := x509.NewCertPool()
		if ok := caPool.AppendCertsFromPEM(caCert); !ok {
			return fmt.Errorf("no valid CA certificates found in %s", caFile)
		}
		tlsConf.ClientCAs = caPool
		tlsConf.ClientAuth = tls.RequireAndVerifyClientCert
	}

	server := http3.Server{
		Addr:       addr,
		Handler:    mux,
		TLSConfig:  tlsConf,
		QUICConfig: &quic.Config{Tracer: qlog.DefaultConnectionTracer},
	}
	fmt.Println("start http3 quic addr " + addr)
	return server.ListenAndServe()
}
