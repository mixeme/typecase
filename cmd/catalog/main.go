package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"gitea.mixdep.ru/mix/typecase/internal/catalog"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	mux, err := catalog.Mux("")
	if err != nil {
		log.Fatal(err)
	}
	addr := ":" + port
	fmt.Fprintf(os.Stderr, "catalog listening on http://localhost%s\n", addr)
	log.Fatal((&http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 60 * time.Second, WriteTimeout: 60 * time.Second, IdleTimeout: 120 * time.Second}).ListenAndServe())
}
