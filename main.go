package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
)

var backendAddrs = []string{"127.0.0.1:6969", "127.0.0.1:6970", "127.0.0.1:6971"}

const virtualNodes = 100

func main() {
	listener, err := net.Listen("tcp", "127.0.0.1:7000")
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Server is running on port: 7000")
	ring := NewRing(len(backendAddrs), virtualNodes)
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println(err)
			continue
		}
		go handle(conn, ring)

	}

}

func handle(connection net.Conn, ring Ring) {
	defer connection.Close()
	clientConnection := bufio.NewReader(connection)
	backends := make([]net.Conn, len(backendAddrs))
	readers := make([]*bufio.Reader, len(backendAddrs))
	for i, addr := range backendAddrs {
		conn, err := net.Dial("tcp", addr)
		if err != nil {
			log.Printf("dial %s: %v", addr, err)
			continue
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
		cmd := command(request)
		switch cmd {
		case "keys", "save":
			replies, err := scatter(request, backends, readers)
			if err != nil {
				writeError(connection, errUnknown, fmt.Errorf("%s failed: %w", cmd, err))
				if errors.Is(err, errShardUnavailable) {
					continue
				}
				return
			}
			if cmd == "keys" {
				err = responseKeys(connection, replies)
			} else {
				err = responseSave(connection, replies)
			}
			if err != nil {
				writeError(connection, errUnknown, err)
			}
			continue
		}
		shard := 0
		if key, ok := requestKey(request); ok {
			shard = ring.Get(key)
		}
		if backends[shard] == nil {
			writeError(connection, errUnknown, fmt.Errorf("shard: %d is not available", shard))
			continue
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
