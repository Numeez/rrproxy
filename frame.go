package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"hash/fnv"
	"io"
)

const maxFrame = 32 << 20
const maxNArgs = 1024

var keyless = map[string]bool{"ping": true, "save": true, "keys": true}

func readFrame(reader io.Reader) ([]byte, error) {
	var length [4]byte
	_, err := io.ReadFull(reader, length[:])
	if err != nil {
		return nil, err
	}
	requestLength := binary.LittleEndian.Uint32(length[:])
	if requestLength > maxFrame {
		return nil, fmt.Errorf("frame of %d bytes exceeds limit %d", requestLength, maxFrame)
	}
	result := make([]byte, 4+requestLength)
	copy(result[:4], length[:])
	_, err = io.ReadFull(reader, result[4:])
	if err != nil {
		return nil, err
	}

	return result, nil

}

func parseArgs(frame []byte) ([][]byte, error) {
	if len(frame) < 8 {
		return nil, errors.New("frame too short")
	}
	pos := 4
	args := frame[pos : pos+4]
	nargs := binary.LittleEndian.Uint32(args)
	if nargs > maxNArgs {
		return nil, errors.New("maximum limit for nargs reached")
	}
	result := make([][]byte, 0, nargs)
	pos += 4
	for range nargs {
		if pos+4 > len(frame) {
			return nil, errors.New("truncated argument length")
		}
		length := frame[pos : pos+4]
		dataLength := binary.LittleEndian.Uint32(length)
		pos += 4
		if pos+int(dataLength) > len(frame) {
			return nil, errors.New("argument longer than frame")
		}
		data := frame[pos : pos+int(dataLength)]
		pos += int(dataLength)
		result = append(result, data)
	}
	if pos != len(frame) {
		return nil, errors.New("extra bytes remaining after the parsing of the frame")
	}
	return result, nil
}

func requestKey(frame []byte) ([]byte, bool) {
	args, err := parseArgs(frame)
	if err != nil || len(args) < 2 || keyless[string(args[0])] {
		return nil, false
	}
	return args[1], true
}

func shardFor(key []byte, n int) int {
	h := fnv.New64a()
	h.Write(key)
	return int(h.Sum64() % uint64(n))
}
