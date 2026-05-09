package main

import (
	"encoding/binary"
	"fmt"
	"net"
	"time"
)

func main() {
	fmt.Println("Testing LoginSrv direct connection")

	conn, err := net.DialTimeout("tcp", "127.0.0.1:15500", 5*time.Second)
	if err != nil {
		fmt.Println("Connect error:", err)
		return
	}
	defer conn.Close()

	fmt.Println("Connected")

	// Step 1: New connection
	fmt.Println("\n1. Sending %N1/127.0.0.1$")
	conn.Write([]byte("%N1/127.0.0.1$"))
	readResponse(conn)

	// Step 2: Query server
	fmt.Println("\n2. Sending CM_QUERYSERVERNAME")
	sendLoginSrvMsg(conn, 0, 107, "")
	readResponse(conn)

	// Step 3: Select server
	fmt.Println("\n3. Sending CM_SELECTSERVER")
	sendLoginSrvMsg(conn, 0, 104, "0")
	readResponse(conn)

	// Step 4: Login
	fmt.Println("\n4. Sending CM_IDPASSWORD")
	sendLoginSrvMsg(conn, 0, 2001, "testuser/testpass")
	readResponse(conn)
}

func sendLoginSrvMsg(conn net.Conn, sessionID int, ident int, body string) {
	msg := make([]byte, 12)
	binary.LittleEndian.PutUint16(msg[4:6], uint16(ident))
	binary.LittleEndian.PutUint16(msg[10:12], uint16(len(body)))

	encoded := encode6Bit(msg)
	packet := ""
	if body != "" {
		bodyEncoded := encode6Bit([]byte(body))
		packet = fmt.Sprintf("#%d%s%s!", sessionID, encoded, bodyEncoded)
	} else {
		packet = fmt.Sprintf("#%d%s!", sessionID, encoded)
	}

	fullPacket := fmt.Sprintf("%%%d/%s$", sessionID, packet)
	conn.Write([]byte(fullPacket))
	fmt.Println("Sent:", fullPacket)
}

func readResponse(conn net.Conn) {
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	buf := make([]byte, 4096)
	n, err := conn.Read(buf)
	if err != nil {
		fmt.Println("Read error:", err)
		return
	}
	fmt.Printf("Received (%d bytes): %x\n", n, buf[:n])

	data := string(buf[:n])
	for len(data) > 0 {
		idx := -1
		for i := 0; i < len(data); i++ {
			if data[i] == '$' {
				idx = i
				break
			}
		}
		if idx < 0 {
			break
		}

		line := data[:idx+1]
		data = data[idx+1:]

		if len(line) < 2 || line[0] != '%' {
			continue
		}

		parsePacket(line)
	}
}

func parsePacket(line string) {
	line = line[1:] // remove %
	slashIdx := -1
	for i := 0; i < len(line); i++ {
		if line[i] == '/' {
			slashIdx = i
			break
		}
	}
	if slashIdx < 0 {
		fmt.Println("Invalid packet format")
		return
	}

	sessionID := line[:slashIdx]
	packet := line[slashIdx+1:]
	packet = packet[:len(packet)-1] // remove $

	fmt.Printf("Session: %s, Packet: %s\n", sessionID, packet)

	if len(packet) < 2 || packet[0] != '#' {
		return
	}

	packet = packet[1 : len(packet)-1] // remove # and !
	decoded := decode6Bit(packet)

	if len(decoded) >= 12 {
		ident := binary.LittleEndian.Uint16(decoded[4:6])
		fmt.Printf("Ident: %d (0x%x)\n", ident, ident)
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
			result = append(result, byte((buffer>>bits)&0x3F+0x3C))
		}
	}

	if bits > 0 {
		result = append(result, byte((buffer<<(6-bits))&0x3F+0x3C))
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
