package mocknet

import (
	"bufio"
	"bytes"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"time"
)

func (s *Server) serveProxy(ln net.Listener) {
	for {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		go s.handleConn(c)
	}
}

func (s *Server) handleConn(conn net.Conn) {
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(30 * time.Second))
	br := bufio.NewReader(conn)
	req, err := http.ReadRequest(br)
	if err != nil {
		return
	}
	if req.Method != http.MethodConnect {
		s.logReq(req.Host, req.Method, req.URL.RequestURI(), 400, "not-connect", nil)
		_, _ = io.WriteString(conn, "HTTP/1.1 400 Bad Request\r\nContent-Length: 0\r\n\r\n")
		return
	}
	host := hostOnly(req.Host)
	if !allowedHost(host) {
		s.logReq(host, "CONNECT", req.Host, 403, "blocked", nil)
		_, _ = io.WriteString(conn, "HTTP/1.1 403 Forbidden\r\nContent-Length: 0\r\n\r\n")
		return
	}
	if _, err := io.WriteString(conn, "HTTP/1.1 200 Connection Established\r\n\r\n"); err != nil {
		return
	}
	leaf, err := s.ca.leaf(host)
	if err != nil {
		return
	}
	// br already holds bytes read past the CONNECT headers.
	raw := &prefixConn{Conn: conn, r: br}
	tlsConn := tls.Server(raw, &tls.Config{
		Certificates: []tls.Certificate{*leaf},
		NextProtos:   []string{"http/1.1"},
	})
	if err := tlsConn.Handshake(); err != nil {
		return
	}
	_ = tlsConn.SetDeadline(time.Time{})
	serveHTTP(tlsConn, http.HandlerFunc(s.route))
}

func allowedHost(host string) bool {
	switch host {
	case "gmail.googleapis.com", "tasks.googleapis.com", "www.googleapis.com",
		"api.github.com", "github.com":
		return true
	default:
		return false
	}
}

func hostOnly(hostport string) string {
	host, _, err := net.SplitHostPort(hostport)
	if err != nil {
		return hostport
	}
	return host
}

type prefixConn struct {
	net.Conn
	r io.Reader
}

func (p *prefixConn) Read(b []byte) (int, error) { return p.r.Read(b) }

func serveHTTP(conn net.Conn, h http.Handler) {
	br := bufio.NewReader(conn)
	for {
		req, err := http.ReadRequest(br)
		if err != nil {
			return
		}
		rw := &respWriter{conn: conn, header: make(http.Header)}
		h.ServeHTTP(rw, req)
		if err := rw.flush(); err != nil {
			return
		}
		if req.Close {
			return
		}
	}
}

type respWriter struct {
	conn   net.Conn
	header http.Header
	code   int
	buf    bytes.Buffer
}

func (w *respWriter) Header() http.Header { return w.header }

func (w *respWriter) WriteHeader(code int) {
	if w.code == 0 {
		w.code = code
	}
}

func (w *respWriter) Write(b []byte) (int, error) {
	if w.code == 0 {
		w.code = http.StatusOK
	}
	return w.buf.Write(b)
}

func (w *respWriter) flush() error {
	if w.code == 0 {
		w.code = http.StatusOK
	}
	if w.header.Get("Content-Length") == "" {
		w.header.Set("Content-Length", strconv.Itoa(w.buf.Len()))
	}
	var out bytes.Buffer
	fmt.Fprintf(&out, "HTTP/1.1 %d %s\r\n", w.code, http.StatusText(w.code))
	_ = w.header.Write(&out)
	out.WriteString("\r\n")
	out.Write(w.buf.Bytes())
	_, err := w.conn.Write(out.Bytes())
	return err
}
