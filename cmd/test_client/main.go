package main

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"net"
	"os"
	"time"
)

func main() {
	fmt.Println("=== Mir2 客户端测试工具 ===")
	fmt.Println("连接到: 127.0.0.1:7000 (LoginGate)")
	fmt.Println()

	conn, err := net.Dial("tcp", "127.0.0.1:7000")
	if err != nil {
		fmt.Println("连接失败:", err)
		return
	}
	defer conn.Close()

	fmt.Println("已连接到 LoginGate")

	reader := bufio.NewReader(os.Stdin)

	fmt.Println("\n[步骤1] 发送新连接消息 %N...")
	sendNewConnection(conn)

	time.Sleep(500 * time.Millisecond)

	fmt.Println("\n[步骤2] 查询服务器列表 (CM_QUERYSERVERNAME 107)...")
	sendMessage(conn, 107, "")

	time.Sleep(500 * time.Millisecond)

	fmt.Println("\n[步骤3] 等待服务器响应...")
	processResponses(conn)

	fmt.Println("\n按回车继续...")
	reader.ReadLine()

	fmt.Println("\n[步骤4] 选择服务器 (CM_SELECTSERVER 104)...")
	sendSelectServer(conn, 0)

	time.Sleep(500 * time.Millisecond)

	fmt.Println("\n[步骤5] 等待服务器响应...")
	processResponses(conn)

	fmt.Println("\n按回车继续...")
	reader.ReadLine()

	fmt.Println("\n[步骤6] 发送登录 (CM_IDPASSWORD 2001)...")
	sendLogin(conn, "testuser", "testpass")

	time.Sleep(1 * time.Second)

	fmt.Println("\n[步骤7] 等待服务器响应...")
	processResponses(conn)

	fmt.Println("\n=== 测试完成 ===")
	fmt.Println("\n提示: 如果登录成功，服务器会返回 SM_SELECTSERVER_OK (530)")
	fmt.Println("然后客户端可以连接到游戏服务器进行后续测试")
}

func sendNewConnection(conn net.Conn) {
	packet := "%N1/127.0.0.1$"
	n, err := conn.Write([]byte(packet))
	if err != nil {
		fmt.Printf("发送失败: %v\n", err)
		return
	}
	fmt.Printf("发送: %s (%d bytes)\n", packet, n)
}

func sendMessage(conn net.Conn, ident int, body string) {
	msg := make([]byte, 12)
	binary.LittleEndian.PutUint32(msg[0:4], 0)
	binary.LittleEndian.PutUint16(msg[4:6], uint16(ident))
	binary.LittleEndian.PutUint16(msg[10:12], 0)

	data := msg
	if body != "" {
		data = make([]byte, 12+len(body))
		copy(data, msg)
		copy(data[12:], body)
	}

	encoded := encode6Bit(data)
	packet := fmt.Sprintf("#1%s!", encoded)
	n, err := conn.Write([]byte(packet))
	if err != nil {
		fmt.Printf("发送失败: %v\n", err)
		return
	}
	fmt.Printf("发送: ident=%d, body='%s' (%d bytes)\n", ident, body, n)
}

func sendSelectServer(conn net.Conn, serverIndex int) {
	body := fmt.Sprintf("%d", serverIndex)
	msg := make([]byte, 12)
	binary.LittleEndian.PutUint32(msg[0:4], 0)
	binary.LittleEndian.PutUint16(msg[4:6], 104)
	binary.LittleEndian.PutUint16(msg[10:12], 4)

	data := make([]byte, 12+len(body))
	copy(data, msg)
	copy(data[12:], body)

	encoded := encode6Bit(data)
	packet := fmt.Sprintf("#1%s!", encoded)
	n, err := conn.Write([]byte(packet))
	if err != nil {
		fmt.Printf("发送失败: %v\n", err)
		return
	}
	fmt.Printf("发送: CM_SELECTSERVER, serverIndex=%d (%d bytes)\n", serverIndex, n)
}

func sendLogin(conn net.Conn, account, password string) {
	body := account + "/" + password
	msg := make([]byte, 12)
	binary.LittleEndian.PutUint32(msg[0:4], 0)
	binary.LittleEndian.PutUint16(msg[4:6], 2001)
	binary.LittleEndian.PutUint16(msg[10:12], uint16(len(body)))

	data := make([]byte, 12+len(body))
	copy(data, msg)
	copy(data[12:], body)

	encoded := encode6Bit(data)
	packet := fmt.Sprintf("#1%s!", encoded)
	n, err := conn.Write([]byte(packet))
	if err != nil {
		fmt.Printf("发送失败: %v\n", err)
		return
	}
	fmt.Printf("发送: CM_IDPASSWORD, account=%s (%d bytes)\n", account, n)
}

func processResponses(conn net.Conn) {
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	buf := make([]byte, 8192)

	for {
		n, err := conn.Read(buf)
		if err != nil {
			break
		}

		data := string(buf[:n])
		fmt.Printf("收到原始数据 (%d bytes): %x\n", n, buf[:n])

		for len(data) > 0 {
			idx := -1
			for i := 0; i < len(data); i++ {
				if data[i] == '!' {
					idx = i
					break
				}
			}
			if idx < 0 {
				break
			}

			packet := data[:idx+1]
			data = data[idx+1:]

			if len(packet) < 2 || packet[0] != '#' {
				continue
			}

			decoded := decode6Bit(packet[2 : len(packet)-1])
			if len(decoded) >= 12 {
				ident := binary.LittleEndian.Uint16(decoded[4:6])
				recog := binary.LittleEndian.Uint32(decoded[0:4])
				param := binary.LittleEndian.Uint16(decoded[6:8])
				tag := binary.LittleEndian.Uint16(decoded[8:10])
				series := binary.LittleEndian.Uint16(decoded[10:12])

				var body string
				if len(decoded) > 12 {
					body = string(decoded[12:])
				}

				fmt.Printf("  -> Ident=%d (0x%x), Recog=%d, Param=%d, Tag=%d, Series=%d\n",
					ident, ident, recog, param, tag, series)
				if body != "" {
					fmt.Printf("    Body: '%s'\n", body)
				}

				switch ident {
				case 537:
					if len(decoded) > 14 {
						fmt.Printf("  [SM_SERVERNAME] 服务器列表: %s\n", string(decoded[14:]))
					} else {
						fmt.Println("  [SM_SERVERNAME] 服务器列表")
					}
				case 529:
					fmt.Println("  [SM_PASSOK_SELECTSERVER] 密码验证成功")
				case 119:
					if len(decoded) > 14 {
						result := decoded[14]
						switch result {
						case 0:
							fmt.Println("  [SM_LOGIN_SUCCESS] 登录成功")
						case 1:
							fmt.Println("  [SM_LOGIN_FAIL] 登录失败 - 数据库错误")
						case 2:
							fmt.Println("  [SM_LOGIN_FAIL] 登录失败 - 账号不存在")
						case 3:
							fmt.Println("  [SM_LOGIN_FAIL] 登录失败 - 密码错误")
						case 4:
							fmt.Println("  [SM_LOGIN_FAIL] 登录失败 - 账号已在线")
						default:
							fmt.Printf("  [SM_LOGIN_FAIL] 登录失败, code=%d\n", result)
						}
					} else {
						fmt.Println("  [SM_LOGIN_SUCCESS] 登录成功")
					}
				case 530:
					if len(decoded) > 12 {
						fmt.Printf("  [SM_SELECTSERVER_OK] 服务器地址: %s\n", string(decoded[12:]))
					} else {
						fmt.Println("  [SM_SELECTSERVER_OK] 服务器选择成功")
					}
				default:
					fmt.Printf("  [未知消息 %d]\n", ident)
				}
			}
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
