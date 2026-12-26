// mini_redis: Your own Redis (one possible solution)

package miniredis

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Server struct {
	Now func() time.Time

	mu   sync.Mutex
	data map[string]item
}

type item struct {
	value   string
	expires time.Time // zero means never
}

const (
	maxParts = 1024
	maxSize  = 1 << 20
)

var errProtocol = errors.New("protocol error")

func New() *Server {
	return &Server{Now: time.Now, data: map[string]item{}}
}

// Serve accepts connections until ln is closed. Then it returns nil.
func (s *Server) Serve(ln net.Listener) error {
	for {
		conn, err := ln.Accept()
		if errors.Is(err, net.ErrClosed) {
			return nil
		}
		if err != nil {
			return err
		}
		go s.serve(conn)
	}
}

func (s *Server) serve(conn net.Conn) {
	defer conn.Close()
	r, w := bufio.NewReader(conn), bufio.NewWriter(conn)
	for {
		args, err := readCommand(r)
		if err != nil {
			if errors.Is(err, errProtocol) {
				fmt.Fprintf(w, "-ERR %v\r\n", err)
				w.Flush()
			}
			return
		}
		io.WriteString(w, s.run(args))
		if r.Buffered() == 0 { // no more commands waiting, so send the answers
			if w.Flush() != nil {
				return
			}
		}
	}
}

func readCommand(r *bufio.Reader) ([]string, error) {
	n, err := readNumber(r, '*', maxParts)
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, errProtocol
	}
	args := make([]string, n)
	for i := range args {
		size, err := readNumber(r, '$', maxSize)
		if err != nil {
			return nil, err
		}
		buf := make([]byte, size+2)
		if _, err := io.ReadFull(r, buf); err != nil {
			return nil, err
		}
		if string(buf[size:]) != "\r\n" {
			return nil, errProtocol
		}
		args[i] = string(buf[:size])
	}
	return args, nil
}

// readNumber reads a line like "*3\r\n".
func readNumber(r *bufio.Reader, kind byte, limit int) (int, error) {
	line, err := r.ReadSlice('\n') // fails if the line is longer than the buffer
	if errors.Is(err, bufio.ErrBufferFull) {
		return 0, errProtocol
	}
	if err != nil {
		return 0, err
	}
	text, ok := strings.CutSuffix(string(line), "\r\n")
	if !ok || text == "" || text[0] != kind {
		return 0, errProtocol
	}
	n, err := strconv.Atoi(text[1:])
	if err != nil || n < 0 || n > limit {
		return 0, errProtocol
	}
	return n, nil
}

func fail(text string) string { return "-ERR " + text + "\r\n" }

func (s *Server) run(args []string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	cmd := strings.ToUpper(args[0])
	args = args[1:]
	wrong := fail("wrong number of arguments for " + cmd)
	switch cmd {
	case "PING":
		return "+PONG\r\n"
	case "GET":
		if len(args) != 1 {
			return wrong
		}
		it, ok := s.get(args[0])
		if !ok {
			return "$-1\r\n"
		}
		return fmt.Sprintf("$%d\r\n%s\r\n", len(it.value), it.value)
	case "SET":
		if len(args) != 2 && len(args) != 4 {
			return wrong
		}
		it := item{value: args[1]}
		if len(args) == 4 {
			ms, err := strconv.Atoi(args[3])
			if strings.ToUpper(args[2]) != "PX" || err != nil || ms <= 0 {
				return fail("syntax error")
			}
			it.expires = s.Now().Add(time.Duration(ms) * time.Millisecond)
		}
		s.data[args[0]] = it
		return "+OK\r\n"
	case "DEL":
		if len(args) == 0 {
			return wrong
		}
		n := 0
		for _, k := range args {
			if _, ok := s.get(k); ok {
				delete(s.data, k)
				n++
			}
		}
		return fmt.Sprintf(":%d\r\n", n)
	case "INCR":
		if len(args) != 1 {
			return wrong
		}
		it, ok := s.get(args[0])
		if !ok {
			it = item{value: "0"}
		}
		n, err := strconv.ParseInt(it.value, 10, 64)
		if err != nil {
			return fail("value is not an integer")
		}
		it.value = strconv.FormatInt(n+1, 10)
		s.data[args[0]] = it
		return ":" + it.value + "\r\n"
	}
	return fail("unknown command")
}

// get returns an item that hasn't expired. The caller holds the lock.
func (s *Server) get(key string) (item, bool) {
	it, ok := s.data[key]
	if ok && !it.expires.IsZero() && !s.Now().Before(it.expires) {
		delete(s.data, key)
		return item{}, false
	}
	return it, ok
}
