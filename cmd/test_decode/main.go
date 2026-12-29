package main

import (
	"encoding/binary"
	"fmt"
	"github.com/mir2go/mir2/pkg/protocol"
)

func main() {
	// 发送的消息
	sent := "#1<<<<<=`><<<<<<@<PrQnYbQnHNxl!"
	_ = sent
	fmt.Println("发送:", sent)

	// 解析
	code := int(sent[1] - '0')
	_ = code
	encoded := sent[2:]

	raw := decode6Bit(encoded)
	fmt.Printf("解码 (%d bytes): %x\n", len(raw), raw)

	if len(raw) >= 12 {
		recog := binary.LittleEndian.Uint32(raw[0:4])
		ident := binary.LittleEndian.Uint16(raw[4:6])
		param := binary.LittleEndian.Uint16(raw[6:8])
		tag := binary.LittleEndian.Uint16(raw[8:10])
		series := binary.LittleEndian.Uint16(raw[10:12])

		fmt.Printf("Header: recog=%d, ident=%d, param=%d, tag=%d, series=%d\n",
			recog, ident, param, tag, series)

		if len(raw) > 12 {
			body := string(raw[12:])
			fmt.Printf("Body: '%s'\n", body)
		}
	}
}

func encode6Bit(data []byte) string {
	return protocol.EncodeBuffer(data)
}

func decode6Bit(s string) []byte {
	result, err := protocol.DecodeBuffer(s)
	if err != nil {
		return nil
	}
	return result
}

func encodeString(s string) string {
	return protocol.EncodeString(s)
}

func decodeString(s string) string {
	result, err := protocol.DecodeBuffer(s)
	if err != nil {
		return ""
	}
	return string(result)
}
