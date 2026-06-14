package main

import (
	"bytes"
	"strconv"
)

type HttpRequest struct {
	Method   string
	Path     string
	Protocol string
	Headers  map[string]string
	Body     []byte
	raw      []byte
}

type IHttpRequest interface {
	read_method() int
	read_path(offset int) int
	read_protocol(offset int) int
	read_headers(offset int) int
	read_body(offset int) int
}

func (req *HttpRequest) read_method() int {
	index := bytes.Index(req.raw, []byte(" "))

	if index == -1 {
		return 0
	}

	req.Method = string(req.raw[0:index])
	return index + 1
}

func (req *HttpRequest) read_path(offset int) int {
	index := bytes.Index(req.raw[offset:], []byte(" "))

	if index == -1 {
		return 0
	}

	req.Path = string(req.raw[offset : offset+index])
	return offset + index + 1
}

func (req *HttpRequest) read_protocol(offset int) int {
	index := bytes.Index(req.raw[offset:], []byte("\r\n"))

	if index == -1 {
		return 0
	}

	req.Protocol = string(req.raw[offset : offset+index])
	return offset + index + 2
}

func (req *HttpRequest) read_headers(offset int) int {
	index_devider := bytes.Index(req.raw[offset:], []byte(": "))
	index_eof := bytes.Index(req.raw[offset:], []byte("\r\n"))
	req.Headers[string(req.raw[offset:index_devider])] = string(req.raw[offset+2 : index_eof])

	if !bytes.Equal(req.raw[index_eof:index_eof+2], []byte("\r\n")) {
		req.read_headers(count)
	}

	return count
}

func (req *HttpRequest) read_body(offset int) int {
	length_s, test := req.Headers["Content-Length"]

	if !test {
		panic("No content lnegth, hui znaet dlinu")
	}

	length, err := strconv.ParseInt(length_s, 10, 32)

	if err != nil {
		panic("Length is not a number")
	}

	if len(req.raw[offset:]) < len(req.raw[offset:offset+int(length)]) {
		panic("Length out of bounce")
	}

	req.Body = req.raw[offset : offset+int(length)]
	return offset + int(length)
}
