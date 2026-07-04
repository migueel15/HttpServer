package httpx

import (
	"context"
	"net"
)

type Server struct {
	Addr          string
	MaxHeaderSize int64
	MaxBodySize   int64

	Handler Handler
}

type conn struct {
	server *Server
	rwc    net.Conn
}

func NewServer(addr string, handler Handler) *Server {
	return &Server{Addr: addr, Handler: handler, MaxHeaderSize: 8 << 10, MaxBodySize: 64 << 10}
}

func (s *Server) newConn(rwc net.Conn) *conn {
	return &conn{
		server: s,
		rwc:    rwc,
	}
}

func (s *Server) ListenAndServe() error {
	ln, err := net.Listen("tcp", s.Addr)
	if err != nil {
		return err
	}

	return s.Serve(ln)
}

func (s *Server) Serve(ln net.Listener) error {

	for {
		rw, err := ln.Accept()
		if err != nil {
			return err
		}

		ctx := context.Background()
		c := s.newConn(rw)

		go c.Serve(ctx)
	}

}

func (c *conn) Serve(ctx context.Context) error {
	defer c.rwc.Close()

	// construimos request
	cfg := ParseRequestConfig{
		MaxHeaderSize: c.server.MaxHeaderSize,
		MaxBodySize:   c.server.MaxBodySize,
	}

	req, err := ParseRequest(c.rwc, cfg)
	if err != nil {
		return err
	}

	res := &response{
		conn:   c.rwc,
		header: Header{},
	}

	c.server.Handler.ServeHTTP(res, &req)

	return nil
}
