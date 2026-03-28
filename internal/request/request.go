package request

import (
	"bytes"
	"fmt"
	"http/internal/headers"
	"io"
	"strconv"
)

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

type parserState string

const (
	StateError          parserState = "error"
	StateInit           parserState = "init"
	StateDone           parserState = "done"
	StateParsingHeaders parserState = "parsing headers"
	StateParsingBody    parserState = "parsing body"
)

type Request struct {
	RequestLine RequestLine
	Headers     headers.Headers
	Body        []byte
	state       parserState
}

func newRequest() *Request {
	return &Request{
		state: StateInit,
	}
}

var ERROR_MALFORMED_REQUEST_LINE = fmt.Errorf("malformed request-line")
var ERROR_REQUEST_ERROR_STATE = fmt.Errorf(("request in error state"))
var SEPARATOR = []byte("\r\n")

func parseRequestLine(b []byte) (*RequestLine, int, error) {
	idx := bytes.Index(b, SEPARATOR)
	if idx == -1 {
		return nil, 0, nil
	}

	startLine := b[:idx]
	read := idx + len(SEPARATOR)

	parts := bytes.Split(startLine, []byte(" "))

	if len(parts) != 3 {
		return nil, 0, ERROR_MALFORMED_REQUEST_LINE
	}

	httpParts := bytes.Split(parts[2], []byte("/"))

	if len(httpParts) != 2 ||
		string(httpParts[0]) != "HTTP" ||
		string(httpParts[1]) != "1.1" ||
		string(bytes.Split(parts[1], []byte(""))[0]) != "/" {
		return nil, 0, ERROR_MALFORMED_REQUEST_LINE
	}

	rl := &RequestLine{
		Method:        string(parts[0]),
		RequestTarget: string(parts[1]),
		HttpVersion:   string(httpParts[1]),
	}

	return rl, read, nil
}

func (r *Request) parse(data []byte) (int, error) {
	read := 0
outer:
	for {
		switch r.state {
		case StateError:
			return 0, ERROR_REQUEST_ERROR_STATE

		case StateInit:
			rl, n, err := parseRequestLine(data)
			if err != nil {
				r.state = StateError
				return 0, err
			}
			if n == 0 {
				break outer
			}
			r.RequestLine = *rl
			read += n

			r.state = StateParsingHeaders

		case StateParsingHeaders:
			h := headers.NewHeaders()
			n, done, err := h.Parse(data[read:])
			if err != nil {
				r.state = StateError
				return read, err
			}
			if n == 0 {
				break outer
			}

			if !done {
				break outer
			}

			read += n + len(SEPARATOR)
			r.Headers = h
			r.state = StateParsingBody

		case StateParsingBody:
			contentLength, found := r.Headers.Get("content-length")
			if !found {
				r.state = StateDone
				break outer
			}

			body := data[read:]
			fmt.Println(string(body), len(string(body)))
			length, err := strconv.Atoi(contentLength)

			if len(body) != length {
				break outer
			}

			if err != nil {
				r.state = StateError
				return read, fmt.Errorf("Malformed content length")
			}

			if len(body) != length {
				r.state = StateError
				return read, fmt.Errorf("Body doesn't match content length header")
			}
			r.Body = body

			r.state = StateDone

		case StateDone:
			break outer
		}
	}
	return read, nil
}

func (r *Request) done() bool {
	return r.state == StateDone || r.state == StateError
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	request := newRequest()

	// NOTE: buffer could get overrun
	buf := make([]byte, 1024)
	bufLen := 0
	for !request.done() {
		n, err := reader.Read(buf[bufLen:])
		if err != nil {
			request.state = StateDone
			return nil, err
		}

		bufLen += n

		readN, err := request.parse(buf[:bufLen])
		if err != nil {
			return nil, err
		}

		copy(buf, buf[readN:bufLen])
		bufLen -= readN
	}
	return request, nil
}
