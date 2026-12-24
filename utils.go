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
	tagNil = 0
)

var errShardUnavailable = errors.New("shard unavailable")

func isKeys(request []byte) bool {
	args, err := parseArgs(request)
	return err == nil && len(args) > 0 && bytes.Equal(args[0], []byte("keys"))
}

func scatter(request []byte, backends []net.Conn, readers []*bufio.Reader) ([][]byte, error) {
	n := len(backends)
	elements := make([][]byte, n)
	errs := make([]error, n)
	wg := sync.WaitGroup{}
	for i := range n {
		if backends[i] == nil {
			return nil, fmt.Errorf("shard %d: %w", i, errShardUnavailable)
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
			data, err := readFrame(readers[i])
			if err != nil {
				errs[i] = err
				return
			}
			elements[i] = data
		}()
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			return nil, fmt.Errorf("keys failed on shard %d: %w", i, err)
		}
	}
	return elements, nil
}

func responseKeys(client net.Conn, elements [][]byte) error {
	keys := []byte{}
	totalCount := uint32(0)
	for _, element := range elements {
		data, count, err := parseKeyResponse(bytes.NewReader(element))
		if err != nil {
			return err
		}
		totalCount += count
		keys = append(keys, data...)

	}
	return writeArrayWithFramedKeys(client, totalCount, keys)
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

func responseSave(client net.Conn, replies [][]byte) error {
	for i, r := range replies {
		if len(r) < 5 || r[4] != tagNil {
			return fmt.Errorf("save failed on shard %d", i)
		}
	}
	_, err := client.Write(replies[0])
	return err
}

func command(request []byte) string {
	args, err := parseArgs(request)
	if err != nil || len(args) == 0 {
		return ""
	}
	return string(args[0])
}
