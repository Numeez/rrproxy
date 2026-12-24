package main

import (
	"encoding/binary"
	"errors"
	"net"
)

const errUnknown uint32 = 1
const errTooBig uint32 = 2

func writeError(conn net.Conn, errTag uint32, err error) error {
	errorData := []byte(err.Error())
	length := len(errorData)
	totalLength := 13 + length
	response := make([]byte, 0, totalLength)
	response = binary.LittleEndian.AppendUint32(response, uint32(totalLength-4))
	response = append(response, tagErr)
	response = binary.LittleEndian.AppendUint32(response, errTag)
	response = binary.LittleEndian.AppendUint32(response, uint32(length))
	response = append(response, errorData...)
	_, e := conn.Write(response)
	if e != nil {
		return e
	}
	return nil

}

func writeArrayWithFramedKeys(conn net.Conn, count uint32, framedKeys []byte) error {
	totalLength := 9 + len(framedKeys)
	if totalLength-4 > maxFrame {
		return writeError(conn, errTooBig, errors.New("response is too big"))
	}
	response := make([]byte, 0, totalLength)
	response = binary.LittleEndian.AppendUint32(response, uint32(totalLength-4))
	response = append(response, tagArr)
	response = binary.LittleEndian.AppendUint32(response, count)
	response = append(response, framedKeys...)
	_, e := conn.Write(response)
	if e != nil {
		return e
	}
	return nil

}
