package main

import (
	"fmt"
	"net"
)

func main() {
	tcp_listener, err := net.Listen("tcp", "localhost:2000")

	if err != nil {
		fmt.Println("Listener did not start")
		panic("Listener did not start")
	}
	fmt.Println("Listener has started")

	for tcp_listener != nil {
		cleint, err := tcp_listener.Accept()

		if err != nil {
			fmt.Println("Client did not start")
			panic("Client did not start")
		}
		fmt.Println("Client has connected")

		go process_client(cleint)
	}
}

func process_client(client net.Conn) {
	req := read_req(client)
	defer client.Close()

	fmt.Println(req.Method)
	fmt.Println(req.Path)
	fmt.Println(req.Protocol)
	fmt.Println(req.Headers)
	fmt.Println(string(req.Body))

	fmt.Println("--------------------------")

	response := HttpResponse{
		Headers: make(map[string]string),
	}

	// response.set_path(req.Path)
	response.set_protocol(req.Protocol)
	response.set_statuCode(200)
	response.set_header("Content-Type", "text/plain")
	response.set_header("Connection", "close")

	response.set_body([]byte("Hello from the server!"))

	byte_res, _ := response.prepare_to_send()

	write, err := client.Write(byte_res)

	if err != nil {
		fmt.Println("Could not send response", write)
		panic("Could not send response")
	}

}

func read_req(client net.Conn) HttpRequest {
	read_buff := make([]byte, 512)

	read, err := client.Read(read_buff)

	if err != nil {
		fmt.Println("Coud not read buffer")
		panic("Coud not read buffer")
	}
	fmt.Printf("Read %v bytes \n", read)

	req := HttpRequest{
		Headers: make(map[string]string),
		raw:     read_buff[:read],
	}

	// headerEnd := bytes.Index(req.raw, []byte("\r\n\r\n"))
	// if headerEnd == -1 {
	// 	return error
	// }

	// head := string(req.raw[:headerEnd])
	// body := req.raw[headerEnd+4:]

	// lines := strings.Split(head, "\r\n")
	// requestLine := lines[0]
	// headers := lines[1:]
	//
	// Parse request using bytes.Index, strings.Split, strings.SplitN
	// This will make your parser much more stable.
	// Support GET and POST differently
	// if req.Method == "GET" {
	// 	// return hello
	// }

	// if req.Method == "POST" {
	// 	// echo body
	// }
	// Add simple routing
	// GET /           -> "Home"
	// GET /hello      -> "Hello"
	// POST /echo      -> returns request body
	// Return 404 Not Found
	// HTTP/1.1 404 Not Found
	// Add JSON response
	// Content-Type: application/json
	// Read bigger requests properly

	// Loop over client.Read() until headers and body are complete.

	// Replace panics with errors

	// This will teach idiomatic Go error handling.

	offset := req.read_method()
	offset = req.read_path(offset)
	offset = req.read_protocol(offset)
	offset = req.read_headers(offset)
	offset = req.read_body(offset)

	return req
}
