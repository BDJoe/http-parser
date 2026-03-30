package headers

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
)

var VALID_CHARACTERS = "^[a-zA-Z0-9!#$%&'*+\\-.^_|~`]+$"

type Headers map[string]string

func NewHeaders() Headers {
	return map[string]string{}
}

var ERROR_MALFORMED_FIELD_LINE = fmt.Errorf("malformed field line")
var ERROR_MALFORMED_FIELD_NAME = fmt.Errorf("malformed field name")
var rn = []byte("\r\n")

func parseHeader(fieldLine []byte) (string, string, error) {
	parts := bytes.SplitN(fieldLine, []byte(":"), 2)

	if len(parts) != 2 {
		return "", "", ERROR_MALFORMED_FIELD_LINE
	}

	fieldName := parts[0]
	fieldValue := bytes.TrimSpace(parts[1])

	if bytes.HasSuffix(fieldName, []byte(" ")) ||
		bytes.HasPrefix(fieldName, []byte(" ")) {
		return "", "", ERROR_MALFORMED_FIELD_NAME
	}

	return string(fieldName), string(fieldValue), nil
}

func (h Headers) Parse(data []byte) (int, bool, error) {
	read := 0
	done := false

	for {
		idx := bytes.Index(data[read:], rn)

		if idx == -1 {
			break
		}

		if idx == 0 {
			done = true
			break
		}

		fieldName, fieldValue, err := parseHeader(data[read : read+idx])
		if err != nil {
			return 0, false, err
		}

		valid, _ := regexp.MatchString(VALID_CHARACTERS, fieldName)

		if !valid {
			return 0, false, ERROR_MALFORMED_FIELD_NAME
		}

		read += idx + len(rn)

		h.Set(fieldName, fieldValue)
	}

	return read, done, nil
}

func (h Headers) Get(key string) (string, bool) {
	value, found := h[strings.ToLower(key)]
	return value, found
}

func (h Headers) Set(key string, value string) {
	oldValue, found := h.Get(key)
	if found {
		oldValue += ", " + value
		h[strings.ToLower(key)] = oldValue
	} else {
		h[strings.ToLower(key)] = value
	}
}

func (h Headers) Replace(key string, value string) {
	h[strings.ToLower(key)] = value
}

func (h Headers) Delete(key string) {
	delete(h, strings.ToLower(key))
}
