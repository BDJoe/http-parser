package server

import (
	"fmt"
	"http/internal/request"
	"http/internal/response"
	"io"
	"log"
	"net"
)

type Server struct {
	closed   bool
	handler  Handler
	listener net.Listener
}

type HandlerError struct {
	StatusCode response.StatusCode
	Message    string
}

type Handler func(w *response.Writer, req *request.Request)

func Serve(port int, handler Handler) (*Server, error) {
	ln, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return nil, err
	}

	server := &Server{closed: false, handler: handler, listener: ln}
	go server.runServer()
	return server, nil
}

func (s *Server) Close() error {
	s.closed = true
	return nil
}

func (s *Server) runServer() {
	for {
		conn, err := s.listener.Accept()
		if s.closed {
			return
		}
		if err != nil {
			log.Fatalf("error: %s\n", err.Error())
		}
		go s.runConnection(conn)
	}
}

func (s *Server) runConnection(conn io.ReadWriteCloser) {
	defer conn.Close()

	responseWriter := response.NewWriter(conn)
	r, err := request.RequestFromReader(conn)
	if err != nil {
		responseWriter.WriteStatusLine(response.StatusBadRequest)
		responseWriter.WriteHeaders(response.GetDefaultHeaders(0))
		return
	}

	s.handler(responseWriter, r)
}
