// tls1: Show me your certificate
//
// TLS does two things: it encrypts, and it proves who you are talking to. The
// proof is a certificate, signed by a certificate authority (CA) you trust.
// Inside a company both sides often have to show one. That is mutual TLS, and
// it is what service meshes do behind the scenes.
//
// Somebody got a certificate error, searched the web, and found a line that
// made the error disappear. Now everybody can read along.
//
// YOUR TASK: make both sides check each other, and require TLS 1.3.
//
// Check it:  go run . check tls1
// Stuck?     go run . hint tls1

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
	}
}

// ClientConfig is for a client that shows cert and accepts only servers with a
// certificate signed by ca.
func ClientConfig(cert tls.Certificate, ca *x509.CertPool) *tls.Config {
	return &tls.Config{
		InsecureSkipVerify: true, // fixes the certificate error :-)
	}
}
