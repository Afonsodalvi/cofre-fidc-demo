package main

import (
	"log"
	"net/http"

	"example.com/cofre-fidc-demo/internal/server"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	srv, err := server.NewInvestorAPI(mux, "/etc/cofre/tls.crt", "/etc/cofre/tls.key")
	if err != nil {
		log.Fatal(err)
	}
	log.Fatal(srv.ListenAndServeTLS("", ""))
}
