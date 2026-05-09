package main

import (
	"encoding/binary"
	"fmt"
)

func main() {
	// Received: 6bd00708224e0000000000000000
	data, _ := hexDecode("6bd00708224e0000000000000000")

	fmt.Printf("Data: %x (len=%d)\n", data, len(data))

	if len(data) >= 6 {
		recog := binary.LittleEndian.Uint32(data[0:4])
		ident := binary.LittleEndian.Uint16(data[4:6])
		param := binary.LittleEndian.Uint16(data[6:8])
		tag := binary.LittleEndian.Uint16(data[8:10])
		series := binary.LittleEndian.Uint16(data[10:12])

		fmt.Printf("Recog: %d (0x%x)\n", recog, recog)
		fmt.Printf("Ident: %d (0x%x)\n", ident, ident)
		fmt.Printf("Param: %d\n", param)
		fmt.Printf("Tag: %d\n", tag)
		fmt.Printf("Series: %d\n", series)
	}
}

func hexDecode(s string) ([]byte, error) {
	result := make([]byte, 0, len(s)/2)
	for i := 0; i < len(s); i += 2 {
		var b byte
		fmt.Sscanf(s[i:i+2], "%02x", &b)
		result = append(result, b)
	}
	return result, nil
}
