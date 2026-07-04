package httpx

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

type Request struct {
	Method        string
	URL           string
	Proto         string
	ContentLength int64
	Header        Header
	Body          io.ReadCloser
}

type ParseRequestConfig struct {
	MaxHeaderSize int64
	MaxBodySize   int64
}

func ParseRequest(c io.Reader, cfg ParseRequestConfig) (Request, error) {
	headerBuf := make([]byte, 0, cfg.MaxHeaderSize)
	separatorIDX := -1
	buf := make([]byte, 4<<10)
	initialBody := make([]byte, 0, 4<<10)

	separator := []byte("\r\n\r\n")

	for {
		// leemos 4kib
		n, err := c.Read(buf)
		if err != nil {
			return Request{}, err
		}
		headerBuf = append(headerBuf, buf[:n]...)

		if idx := bytes.Index(headerBuf, separator); idx != -1 {
			initialBody = append(initialBody, headerBuf[idx+len(separator):]...)
			separatorIDX = idx
			break
		}
		if len(headerBuf) > int(cfg.MaxHeaderSize) {
			return Request{}, fmt.Errorf("headers too large")
		}
	}

	// header en buf y initialBody ya configurados. Construimos Request.

	var request Request
	request.Header = make(Header)

	headerBytes := headerBuf[:separatorIDX]
	lines := bytes.Split(headerBytes, []byte("\r\n"))

	for i, line := range lines {
		if i == 0 {
			// linea de method url y status
			sections := strings.Split(string(line), " ")
			if len(sections) != 3 {
				return Request{}, errors.New("Invalid request line")
			}
			request.Method = sections[0]
			request.URL = sections[1]
			request.Proto = sections[2]

			continue
		}

		sections := strings.SplitN(string(line), ":", 2)
		if len(sections) != 2 {
			return Request{}, errors.New("Invalid header")
		}

		key := strings.TrimSpace(sections[0])
		value := strings.TrimSpace(sections[1])

		request.Header.Add(key, value)

		if key == "Content-Length" {
			contentLengthValue, err := strconv.ParseInt(value, 10, 64)
			if err != nil {
				return Request{}, err
			}
			request.ContentLength = contentLengthValue
		}

	}

	request.Body = io.NopCloser(io.LimitReader(
		io.MultiReader(
			bytes.NewReader(initialBody),
			c,
		),
		request.ContentLength,
	))

	return request, nil
}
