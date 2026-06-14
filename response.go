package main

import (
	"strconv"
	"strings"
)

type HttpResponse struct {
	Protocol   string
	StatusCode string
	// Path       string
	Headers map[string]string
	Body    []byte
}

type IHttpResponse interface {
	set_path(path string) (int, error)
	set_statuCode(status int) (int, error)
	set_protocol(prot string) (int, error)
	set_header(key, value string) (int, error)
	set_body(body []byte) (int, error)
	prepare_to_send() ([]byte, error)
}

// func (res *HttpResponse) set_path(path string) (int, error) {
// 	res.Path = path
// 	return 0, nil
// }

func (res *HttpResponse) set_statuCode(status int) (int, error) {
	switch status {
	case 200:
		{
			res.StatusCode = "200 OK"
		}
	}

	return 0, nil
}

func (res *HttpResponse) set_protocol(prot string) (int, error) {
	res.Protocol = prot
	return 0, nil
}

func (res *HttpResponse) set_header(key, value string) (int, error) {
	res.Headers[key] = value
	return 0, nil
}

func (res *HttpResponse) set_body(value []byte) (int, error) {
	res.Body = value
	return 0, nil
}

func (res *HttpResponse) prepare_to_send() ([]byte, error) {
	builder := strings.Builder{}

	res.set_header("Content-Length", strconv.Itoa(len(res.Body)))

	builder.WriteString(res.Protocol)
	builder.WriteString(" ")
	builder.WriteString(res.StatusCode)
	builder.WriteString("\r\n")

	for k, v := range res.Headers {
		builder.WriteString(k)
		builder.WriteString(": ")
		builder.WriteString(v)
		builder.WriteString("\r\n")
	}

	builder.WriteString("\r\n")

	builder.Write(res.Body)

	return []byte(builder.String()), nil
}
