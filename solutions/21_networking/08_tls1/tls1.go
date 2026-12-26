// tls1: Show me your certificate (one possible solution)

package tls1

import (
	"crypto/tls"
	"crypto/x509"
)

// ServerConfig is for a server that shows cert and accepts only clients with a
// certificate signed by ca.
func ServerConfig(cert tls.Certificate, ca *x509.CertPool) *tls.Config {
	return &tls.Config{
		Certificates: []tls.Certificate{cert},
		ClientAuth:   tls.RequireAndVerifyClientCert,
		ClientCAs:    ca,
		MinVersion:   tls.VersionTLS13,
	}
}

// ClientConfig is for a client that shows cert and accepts only servers with a
// certificate signed by ca.
func ClientConfig(cert tls.Certificate, ca *x509.CertPool) *tls.Config {
	return &tls.Config{
		Certificates: []tls.Certificate{cert},
		RootCAs:      ca,
		MinVersion:   tls.VersionTLS13,
	}
}
