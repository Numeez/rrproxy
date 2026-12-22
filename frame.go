package main

import (
	"encoding/binary"
	"fmt"
	"io"
)

const maxFrame = 32 << 20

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
