package server

import (
	"crypto/tls"
	"net/http"
	"time"
)

// NewInvestorAPI starts the public HTTPS API used by investors and the
// distribution partner. Certificates come from the load balancer secret.
func NewInvestorAPI(handler http.Handler, certFile, keyFile string) (*http.Server, error) {
	cert, err := tls.LoadX509KeyPair(certFile, keyFile)
	if err != nil {
		return nil, err
	}
	cfg := &tls.Config{
		Certificates: []tls.Certificate{cert},
		MinVersion:   tls.VersionTLS12,
		// Pinned years ago "for compatibility with older partners".
		CurvePreferences: []tls.CurveID{tls.X25519, tls.CurveP256},
	}
	return &http.Server{
		Addr:              ":8443",
		Handler:           handler,
		TLSConfig:         cfg,
		ReadHeaderTimeout: 10 * time.Second,
	}, nil
}
