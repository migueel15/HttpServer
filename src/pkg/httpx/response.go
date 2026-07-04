package httpx

import (
	"fmt"
	"io"
)

type ResponseWriter interface {
	Header() Header
	WriteHeader(statusCode int)
	Write(b []byte) (int, error)
}

type response struct {
	conn        io.Writer
	header      Header
	statusCode  int
	wroteHeader bool
}

func (r *response) Header() Header {
	return r.header
}

func (r *response) WriteHeader(statusCode int) {
	if r.wroteHeader {
		return
	}
	r.statusCode = statusCode
	r.wroteHeader = true

	fmt.Fprintf(r.conn, "HTTP/1.0 %d %s\r\n", statusCode, statusText(statusCode))

	for key, values := range r.header {
		for _, value := range values {
			fmt.Fprintf(r.conn, "%s: %s\r\n", key, value)
		}
	}

	fmt.Fprintf(r.conn, "\r\n")
}

func (r *response) Write(b []byte) (int, error) {
	if !r.wroteHeader {
		r.WriteHeader(200)
	}

	return r.conn.Write(b)
}

func statusText(code int) string {
	switch code {
	case 200:
		return "OK"
	case 201:
		return "Created"
	case 400:
		return "Bad Request"
	case 404:
		return "Not Found"
	case 500:
		return "Internal Server Error"
	default:
		return "Unknown"
	}
}
