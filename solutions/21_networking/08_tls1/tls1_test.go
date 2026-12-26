package tls1

import (
	"crypto/tls"
	"io"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// talk sends a greeting through TLS and returns what the server received.
func talk(t *testing.T, server, client *tls.Config, name string) (string, error) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer ln.Close()
	type result struct {
		text string
		err  error
	}
	got := make(chan result, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			got <- result{"", err}
			return
		}
		defer conn.Close()
		conn.SetDeadline(time.Now().Add(3 * time.Second))
		data, err := io.ReadAll(tls.Server(conn, server))
		got <- result{string(data), err}
	}()

	cfg := client.Clone()
	cfg.ServerName = name
	conn, err := tls.DialWithDialer(&net.Dialer{Timeout: 3 * time.Second}, "tcp", ln.Addr().String(), cfg)
	if err != nil {
		return "", err
	}
	io.WriteString(conn, "hello")
	conn.Close()
	r := <-got
	return r.text, r.err
}

func TestFriends(t *testing.T) {
	ca := newAuthority(t)
	text, err := talk(t, ServerConfig(ca.issue(t, "shop"), ca.pool()), ClientConfig(ca.issue(t, "ada"), ca.pool()), "shop")
	require.NoError(t, err)
	assert.Equal(t, "hello", text)
}

func TestFalseServer(t *testing.T) {
	ca, evil := newAuthority(t), newAuthority(t)
	client := ClientConfig(ca.issue(t, "ada"), ca.pool())
	_, err := talk(t, &tls.Config{Certificates: []tls.Certificate{evil.issue(t, "shop")}}, client, "shop")
	assert.Error(t, err, "the client trusts a server with a certificate from an unknown CA")
	_, err = talk(t, &tls.Config{Certificates: []tls.Certificate{ca.issue(t, "blog")}}, client, "shop")
	assert.Error(t, err, "the client wanted shop, but accepts the certificate of blog")
}

func TestFalseClient(t *testing.T) {
	ca, evil := newAuthority(t), newAuthority(t)
	server := ServerConfig(ca.issue(t, "shop"), ca.pool())
	_, err := talk(t, server, &tls.Config{RootCAs: ca.pool()}, "shop")
	assert.Error(t, err, "the server accepts a client without a certificate")
	_, err = talk(t, server, &tls.Config{RootCAs: ca.pool(), Certificates: []tls.Certificate{evil.issue(t, "ada")}}, "shop")
	assert.Error(t, err, "the server accepts a client certificate from an unknown CA")
}

func TestOldVersions(t *testing.T) {
	ca := newAuthority(t)
	_, err := talk(t, ServerConfig(ca.issue(t, "shop"), ca.pool()),
		&tls.Config{RootCAs: ca.pool(), Certificates: []tls.Certificate{ca.issue(t, "ada")}, MaxVersion: tls.VersionTLS12}, "shop")
	assert.Error(t, err, "the server still speaks TLS 1.2")
}
