package main

import (
	"bufio"
	"errors"
	"io"
	"log"
	"net"
)

func main() {
	listener, err := net.Listen("tcp", "127.0.0.1:7000")
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Server is running on port: 7000")
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println(err)
			continue
		}
		go handle(conn)

	}

}

func handle(connection net.Conn) {
	defer connection.Close()
	conn := bufio.NewReader(connection)
	ln, err := net.Dial("tcp", "127.0.0.1:6969")
	if err != nil {
		log.Println(err)
		return
	}
	defer ln.Close()
	listener := bufio.NewReader(ln)
	for {
		request, err := readFrame(conn)
		if err != nil {
			if !errors.Is(err, io.EOF) {
				log.Printf("read from client: %v", err)
			}
			return
		}
		_, err = ln.Write(request)
		if err != nil {
			log.Println(err)
			return
		}
		resp, err := readFrame(listener)
		if err != nil {
			log.Println(err)
			return
		}
		_, err = connection.Write(resp)
		if err != nil {
			log.Println(err)
			return
		}

	}
}
