//go:build go1.22

package main

import (
	"fmt"
	"net/http"

	"github.com/quic-go/quic-go"

	"github.com/quic-go/quic-go/http3"

	"github.com/google/uuid"
)

func runServer(addr string, certFile string, keyFile string) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/quic", func(w http.ResponseWriter, r *http.Request) {
		fmt.Printf("request %+v \n", r.Header)
		_, _ = w.Write([]byte(uuid.New().String()))
	})

	server := http3.Server{
		Addr:       addr,
		Handler:    mux,
		QUICConfig: &quic.Config{},
	}
	fmt.Println("start http3 quic addr " + addr)
	return server.ListenAndServeTLS(certFile, keyFile)
}
