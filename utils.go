package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
)

const (
	tagErr = 1
	tagArr = 5
)

func isKeys(request []byte) bool {
	args, err := parseArgs(request)
	return err == nil && len(args) > 0 && bytes.Equal(args[0], []byte("keys"))
}

func scatterKeys(client net.Conn, request []byte, backends []net.Conn, readers []*bufio.Reader) error {
	n := len(backends)
	elements := make([][]byte, n)
	counts := make([]uint32, n)
	errs := make([]error, n)
	wg := sync.WaitGroup{}
	for i := range n {
		if backends[i] == nil {
			writeError(client, errUnknown, fmt.Errorf("keys failed: shard %d unavailable", i))
			return nil
		}
	}
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := backends[i].Write(request); err != nil {
				errs[i] = err
				return
			}
			elements[i], counts[i], errs[i] = parseKeyResponse(readers[i])
		}()
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			e := fmt.Errorf("keys failed on shard %d: %w", i, err)
			writeError(client, errUnknown, e)
			return e
		}
	}
	var total uint32
	var joined []byte
	for i := range n {
		total += counts[i]
		joined = append(joined, elements[i]...)
	}
	return writeArrayWithFramedKeys(client, total, joined)
}

func parseKeyResponse(reader io.Reader) ([]byte, uint32, error) {
	length := make([]byte, 4)
	_, err := io.ReadFull(reader, length)
	if err != nil {
		return nil, 0, err
	}
	responseLength := binary.LittleEndian.Uint32(length)
	if responseLength > maxFrame {
		return nil, 0, errors.New("maximum frame length exceeded")
	}
	if responseLength < 5 {
		return nil, 0, errors.New("keys reply too short")
	}
	data := make([]byte, responseLength)
	_, err = io.ReadFull(reader, data)
	if err != nil {
		return nil, 0, err
	}

	tag := data[0]
	switch tag {
	case tagArr:
		count := binary.LittleEndian.Uint32(data[1:5])
		return data[5:], count, nil
	case tagErr:
		return nil, 0, errors.New("shard returned an error")
	default:
		return nil, 0, fmt.Errorf("unexpected reply type %d for keys", data[0])
	}

}
