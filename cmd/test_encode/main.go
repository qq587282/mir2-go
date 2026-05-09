package main

import (
	"encoding/binary"
	"fmt"
	"os"
)

func main() {
	testStr := ""
	if len(os.Args) > 1 {
		testStr = os.Args[1]
	}

	if testStr != "" {
		decoded := decode6Bit(testStr)
		fmt.Printf("Input: %s\n", testStr)
		fmt.Printf("Decoded: %x (len=%d)\n", decoded, len(decoded))
		if len(decoded) >= 6 {
			ident := binary.LittleEndian.Uint16(decoded[4:6])
			fmt.Printf("Ident: %d\n", ident)
		}
		return
	}

	msg := make([]byte, 14)
	binary.LittleEndian.PutUint32(msg[0:4], 0)
	binary.LittleEndian.PutUint16(msg[4:6], 100)
	binary.LittleEndian.PutUint16(msg[6:8], 0)
	binary.LittleEndian.PutUint16(msg[8:10], 0)
	binary.LittleEndian.PutUint16(msg[10:12], 0)
	binary.LittleEndian.PutUint16(msg[12:14], 0)

	fmt.Printf("Raw msg: %x\n", msg)

	encoded := encode6Bit(msg)
	fmt.Printf("Encoded: %s\n", encoded)

	decoded := decode6Bit(encoded)
	fmt.Printf("Decoded: %x (len=%d)\n", decoded, len(decoded))

	if len(decoded) >= 14 {
		ident := binary.LittleEndian.Uint16(decoded[4:6])
		fmt.Printf("Ident: %d (expected 100)\n", ident)
	}
}

func encode6Bit(data []byte) string {
	result := make([]byte, 0, len(data)*2)
	var buffer, bits int

	for i := 0; i < len(data); i++ {
		buffer = (buffer << 8) | int(data[i])
		bits += 8

		for bits >= 6 {
			bits -= 6
			result = append(result, byte((buffer>>bits)&0x3F)+0x3C)
		}
	}

	if bits > 0 {
		result = append(result, byte((buffer<<(6-bits))&0x3F)+0x3C)
	}

	return string(result)
}

func decode6Bit(s string) []byte {
	result := make([]byte, 0, len(s)*6/8)
	var buffer, bits int

	for i := 0; i < len(s); i++ {
		ch := int(s[i])
		if ch < 0x3C {
			continue
		}
		value := ch - 0x3C
		buffer = (buffer << 6) | value
		bits += 6

		if bits >= 8 {
			bits -= 8
			result = append(result, byte(buffer>>bits))
			buffer &= (1 << bits) - 1
		}
	}
	return result
}
