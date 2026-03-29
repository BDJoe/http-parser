package server

import (
	"http/internal/request"
	"http/internal/response"
	"io"
	"log"
	"net"
	"strconv"
)

type Server struct {
	closed bool
}

func Serve(port int) (*Server, error) {

	ln, err := net.Listen("tcp", ":"+strconv.Itoa(port))
	if err != nil {
		return nil, err
	}

	server := &Server{closed: false}
	go server.listen(ln)
	return server, nil
}

func (s *Server) Close() error {
	s.closed = true
	return nil
}

func (s *Server) listen(ln net.Listener) {
	for {
		conn, err := ln.Accept()
		if s.closed {
			return
		}
		if err != nil {
			log.Fatalf("error: %s\n", err.Error())
		}
		go s.handle(conn)
	}
}

func (s *Server) handle(conn io.ReadWriteCloser) {
	_, err := request.RequestFromReader(conn)

	if err != nil {
		log.Fatalf("error: %s\n", err.Error())
	}

	err = response.WriteStatusLine(conn, 200)
	if err != nil {
		log.Fatalf("error: %s\n", err.Error())
	}
	headers := response.GetDefaultHeaders(0)
	err = response.WriteHeaders(conn, headers)
	if err != nil {
		log.Fatalf("error: %s\n", err.Error())
	}

	conn.Close()
}
