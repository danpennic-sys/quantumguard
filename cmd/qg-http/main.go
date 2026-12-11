// SPDX-License-Identifier: MIT OR Apache-2.0
// Copyright (c) 2026 danpennic-sys

// Command qg-http runs the QuantumGuard HTTP verifier.
// It binds to localhost by default; set QG_HTTP_ADDR to expose it
// deliberately (put authentication and TLS in front of it if you do —
// the verifier endpoint itself has neither).
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	qghttp "quantumguard/http"
)

func main() {
	addr := "127.0.0.1:8080"
	if v := os.Getenv("QG_HTTP_ADDR"); v != "" {
		addr = v
	}

	srv := &http.Server{
		Addr:              addr,
		Handler:           qghttp.NewServer().Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}
	fmt.Printf("QuantumGuard /verify listening on %s\n", addr)
	log.Fatal(srv.ListenAndServe())
}
