package response

import (
	"fmt"
	"http/internal/headers"
	"io"
	"strconv"
	"strings"
)

type StatusCode int

const (
	OK                    StatusCode = 200
	BAD_REQUEST           StatusCode = 400
	INTERNAL_SERVER_ERROR StatusCode = 500
)

var status = map[StatusCode]string{
	OK:                    "HTTP/1.1 200 OK",
	BAD_REQUEST:           "HTTP/1.1 400 Bad Request",
	INTERNAL_SERVER_ERROR: "HTTP/1.1 500 Internal Server Error",
}

func WriteStatusLine(w io.Writer, statusCode StatusCode) error {
	s := status[statusCode]
	out := fmt.Sprintf("%s\r\n", s)
	_, err := w.Write([]byte(out))
	return err
}

func GetDefaultHeaders(contentLen int) headers.Headers {
	headers := headers.NewHeaders()
	length := strconv.Itoa(contentLen)
	out := fmt.Sprintf("Content-Length: %s\r\nConnection: close\r\nContent-Type: text/plain\r\n\r\n", length)
	headers.Parse([]byte(out))
	return headers
}

func WriteHeaders(w io.Writer, headers headers.Headers) error {
	var out strings.Builder
	for key, value := range headers {
		fmt.Fprintf(&out, "%s: %s\r\n", key, value)
	}
	_, err := w.Write([]byte(out.String()))
	return err
}
