package main

import (
	"bufio"
	"errors"
	"io"
	"log"
	"net"
)

var backendAddrs = []string{"127.0.0.1:6969", "127.0.0.1:6970", "127.0.0.1:6971"}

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
	clientConnection := bufio.NewReader(connection)
	backends := make([]net.Conn, len(backendAddrs))
	readers := make([]*bufio.Reader, len(backendAddrs))
	for i, addr := range backendAddrs {
		conn, err := net.Dial("tcp", addr)
		if err != nil {
			log.Printf("dial %s: %v", addr, err)
			return
		}
		defer conn.Close()
		backends[i] = conn
		readers[i] = bufio.NewReader(conn)
	}
	for {
		request, err := readFrame(clientConnection)
		if err != nil {
			if !errors.Is(err, io.EOF) {
				log.Println(err)
			}
			return
		}
		shard := 0
		if key, ok := requestKey(request); ok {
			log.Printf("key=%s", key)
			shard = shardFor(key, len(backends))
		}
		_, err = backends[shard].Write(request)
		if err != nil {
			log.Println(err)
			return
		}
		resp, err := readFrame(readers[shard])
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
