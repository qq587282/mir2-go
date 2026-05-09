package main

import (
	"encoding/binary"
	"fmt"
	"net"
	"time"
)

func main() {
	fmt.Println("=== Simple RunGate Test ===")

	conn, err := net.DialTimeout("tcp", "127.0.0.1:7000", 5*time.Second)
	if err != nil {
		fmt.Printf("Connection failed: %v\n", err)
		return
	}
	defer conn.Close()

	fmt.Println("Connected to RunGate (7000)")

	// Wait for SM_SERVERCONFIG first
	fmt.Println("Waiting for SM_SERVERCONFIG...")
	time.Sleep(1 * time.Second)

	conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	buf := make([]byte, 4096)
	n, _ := conn.Read(buf)
	if n > 0 {
		fmt.Printf("Received %d bytes during handshake\n", n)
	}

	// CM_SELCHR (103) - select character
	// Body: 30 bytes character name, padded with 0
	name := "TestPlayer"
	nameBytes := []byte(name)
	nameLen := 30
	if len(nameBytes) > nameLen {
		nameBytes = nameBytes[:nameLen]
	}

	msg2 := make([]byte, 14+nameLen)
	binary.LittleEndian.PutUint32(msg2[0:4], 0)                 // Recog=0
	binary.LittleEndian.PutUint16(msg2[4:6], 103)               // Ident=CM_SELCHR=103
	binary.LittleEndian.PutUint16(msg2[6:8], 0)                 // Param=0
	binary.LittleEndian.PutUint16(msg2[8:10], 0)                // Tag=0
	binary.LittleEndian.PutUint16(msg2[10:12], 0)               // Series=0
	binary.LittleEndian.PutUint16(msg2[12:14], uint16(nameLen)) // Length of body
	copy(msg2[14:], nameBytes)

	encoded2 := encode6Bit(msg2)
	packet2 := fmt.Sprintf("#1%s!", encoded2)

	fmt.Printf("Sending CM_SELCHR: %s\n", packet2)
	conn.Write([]byte(packet2))

	// Wait for multiple responses
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))

	for i := 0; i < 5; i++ {
		buf2 := make([]byte, 4096)
		n, err = conn.Read(buf2)
		if err != nil {
			if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
				break
			}
			fmt.Printf("Read %d failed: %v\n", i, err)
			break
		}

		data := buf2[:n]
		fmt.Printf("Read %d: %d bytes: %x\n", i, n, data)

		// Parse all messages
		pos := 0
		for pos < n {
			if data[pos] != '#' {
				pos++
				continue
			}

			// Find end of message
			endIdx := -1
			for j := pos + 1; j < n; j++ {
				if data[j] == '!' {
					endIdx = j
					break
				}
			}
			if endIdx == -1 {
				break
			}

			encoded := string(data[pos+2 : endIdx])
			decoded := decode6Bit(encoded)
			fmt.Printf("  Message: decoded %d bytes: %x\n", len(decoded), decoded)

			if len(decoded) >= 6 {
				ident := binary.LittleEndian.Uint16(decoded[4:6])
				recog := binary.LittleEndian.Uint32(decoded[0:4])
				fmt.Printf("    Ident: %d, Recog: %d\n", ident, recog)
				switch ident {
				case 525:
					fmt.Println("    SM_STARTPLAY - Character selection success")
				case 50:
					fmt.Println("    SM_LOGON - Login success")
				case 51:
					fmt.Println("    SM_NEWMAP - New map loaded")
				default:
					fmt.Printf("    Unknown message ID: %d\n", ident)
				}
			}

			pos = endIdx + 1
		}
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
