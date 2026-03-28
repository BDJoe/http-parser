package server

import (
	"http/internal/request"
	"log"
	"net"
	"strconv"
)

type ServerState string

const (
	serverStateStarted ServerState = "started"
	serverStateClosed  ServerState = "closed"
)

type Server struct {
	state    ServerState
	listener net.Listener
}

func Serve(port int) (*Server, error) {

	ln, err := net.Listen("tcp", ":"+strconv.Itoa(port))
	if err != nil {
		return nil, err
	}

	server := &Server{state: serverStateStarted, listener: ln}
	go server.listen()
	return server, nil
}

func (s *Server) Close() error {
	err := s.listener.Close()
	s.state = serverStateClosed
	return err
}

func (s *Server) listen() {
	for s.state != serverStateClosed {
		conn, err := s.listener.Accept()
		if err != nil {
			log.Fatalf("error: %s\n", err.Error())
		}
		defer conn.Close()
		s.handle(conn)
	}
}

func (s *Server) handle(conn net.Conn) {
	defer conn.Close()
	_, err := request.RequestFromReader(conn)

	if err != nil {
		log.Fatalf("error: %s\n", err.Error())
	}

	conn.Write([]byte("HTTP/1.1 200 OK\nContent-Type: text/plain\nContent-Length: 13\n\nHello World!\n"))
}
