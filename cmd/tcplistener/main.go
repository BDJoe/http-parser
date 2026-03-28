package main

import (
	"fmt"
	"http/internal/request"
	"log"
	"net"
)

const port = ":42069"

func main() {
	ln, err := net.Listen("tcp", port)

	if err != nil {
		log.Fatalf("error listening for TCP traffic: %s\n", err.Error())
	}

	defer ln.Close()

	fmt.Println("Listening for TCP traffic on", port)
	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Fatalf("error: %s\n", err.Error())
		}
		fmt.Println("Accepted connection from", conn.RemoteAddr())

		request, err := request.RequestFromReader(conn)

		if err != nil {
			log.Fatalf("error: %s\n", err.Error())
		}

		fmt.Println("Request line:")
		fmt.Printf("- Method: %s\n", request.RequestLine.Method)
		fmt.Printf("- Target: %s\n", request.RequestLine.RequestTarget)
		fmt.Printf("- Version: %s\n", request.RequestLine.HttpVersion)

		fmt.Println("Headers:")
		for key, value := range request.Headers {
			fmt.Printf("- %s: %s\n", key, value)
		}

		fmt.Println("Body:")
		fmt.Println(string(request.Body))

		fmt.Println("Connection to ", conn.RemoteAddr(), "closed")
	}

}
