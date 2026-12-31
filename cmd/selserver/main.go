package main

import (
	"encoding/binary"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/config"
	"github.com/mir2go/mir2/pkg/protocol"
)

var (
	logger     *zap.Logger
	configFile string
	cfg        *config.ServerConfig
)

func init() {
	flag.StringVar(&configFile, "config", "config.yaml", "config file path")
}

func main() {
	flag.Parse()

	zapConfig := zap.NewProductionConfig()
	zapConfig.OutputPaths = []string{"stdout", "selgate.log"}
	zapConfig.ErrorOutputPaths = []string{"stderr", "selgate.log"}
	logger, _ = zapConfig.Build()
	defer logger.Sync()

	var err error
	cfg, err = config.LoadConfig(configFile)
	if err != nil || cfg == nil {
		logger.Warn("Failed to load config, using defaults", zap.Error(err))
		cfg = config.GetDefaultConfig()
	}

	addr := fmt.Sprintf("%s:%d", cfg.SelGate.IP, cfg.SelGate.Port)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		logger.Error("Failed to listen", zap.String("addr", addr), zap.Error(err))
		os.Exit(1)
	}

	logger.Info("SelGate started", zap.String("addr", addr))

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				logger.Warn("Accept failed", zap.Error(err))
				continue
			}
			go handleSelClient(conn)
		}
	}()

	<-sigChan
	_ = listener.Close()
}

func m2ServerAddr() string {
	ip := "127.0.0.1"
	port := 6000
	if cfg != nil {
		if cfg.M2Server.IP != "" && cfg.M2Server.IP != "0.0.0.0" {
			ip = cfg.M2Server.IP
		}
		if cfg.M2Server.Port > 0 {
			port = cfg.M2Server.Port
		}
	}
	return fmt.Sprintf("%s:%d", ip, port)
}

func encode6Bit(data []byte) string {
	return protocol.EncodeBuffer(data)
}

func decode6Bit(s string) []byte {
	data, err := protocol.DecodeBuffer(s)
	if err != nil {
		return nil
	}
	return data
}

// handleSelClient 桥接官方 SelGate 客户端协议到 M2Server 角色查询/选择接口。
func handleSelClient(client net.Conn) {
	defer client.Close()
	logger.Info("SelGate client connected", zap.String("addr", client.RemoteAddr().String()))

	m2Conn, err := net.Dial("tcp", m2ServerAddr())
	if err != nil {
		logger.Warn("Failed to connect M2Server for SelGate client", zap.Error(err))
		return
	}
	defer m2Conn.Close()

	done := make(chan struct{}, 2)

	go func() {
		defer func() { done <- struct{}{} }()
		readClient(client, m2Conn)
	}()

	go func() {
		defer func() { done <- struct{}{} }()
		readM2(m2Conn, client)
	}()

	<-done
	_ = client.Close()
	_ = m2Conn.Close()
}

func readClient(client net.Conn, m2Conn net.Conn) {
	buf := make([]byte, 4096)
	leftover := ""
	for {
		n, err := client.Read(buf)
		if err != nil {
			return
		}
		leftover += string(buf[:n])
		for {
			idx := strings.Index(leftover, "!")
			if idx < 0 {
				break
			}
			line := leftover[:idx+1]
			leftover = leftover[idx+1:]
			if len(line) < 3 || line[0] != '#' {
				continue
			}
			// line = '#' + client code digit + encoded header(16) + encoded body + '!'
			encoded := line[2 : len(line)-1]
			if len(encoded) < protocol.DEFBLOCKSIZE {
				continue
			}
			header := decode6Bit(encoded[:protocol.DEFBLOCKSIZE])
			if len(header) < protocol.SizeDefaultMessage {
				continue
			}
			ident := binary.LittleEndian.Uint16(header[4:6])
			if ident == 108 { // CM_QUERYRANDOMCODE：未启用验证码，回应 Recog=1 表示不打开验证码框
				msg := &protocol.TDefaultMessage{Ident: protocol.SM_SENDRANDOMCODE, Recog: 1}
				if _, err := client.Write([]byte("#" + encode6Bit(msg.Pack()) + "!")); err != nil {
					return
				}
				continue
			}
			if ident == 109 { // CM_SENDRANDOMCODE
				continue
			}
			payload := make([]byte, 0, len(header)+len(encoded)-protocol.DEFBLOCKSIZE)
			payload = append(payload, header...)
			payload = append(payload, []byte(encoded[protocol.DEFBLOCKSIZE:])...)
			frame := make([]byte, 6+len(payload))
			binary.LittleEndian.PutUint32(frame[0:4], protocol.RUNGATECODE)
			binary.LittleEndian.PutUint16(frame[4:6], uint16(len(payload)))
			copy(frame[6:], payload)
			if _, err := m2Conn.Write(frame); err != nil {
				return
			}
		}
	}
}

func readM2(m2Conn net.Conn, client net.Conn) {
	buf := make([]byte, 8192)
	partial := make([]byte, 0)
	for {
		n, err := m2Conn.Read(buf)
		if err != nil {
			if err != io.EOF {
				logger.Warn("M2Server read error for SelGate client", zap.Error(err))
			}
			return
		}
		partial = append(partial, buf[:n]...)
		for len(partial) >= 6 {
			if binary.LittleEndian.Uint32(partial[0:4]) != protocol.RUNGATECODE {
				partial = partial[1:]
				continue
			}
			msgLen := int(binary.LittleEndian.Uint16(partial[4:6]))
			totalLen := 6 + msgLen
			if len(partial) < totalLen {
				break
			}
			data := partial[6:totalLen]
			partial = partial[totalLen:]
			if len(data) < protocol.SizeDefaultMessage {
				continue
			}
			out := "#" + encode6Bit(data[:protocol.SizeDefaultMessage]) + string(data[protocol.SizeDefaultMessage:]) + "!"
			if _, err := client.Write([]byte(out)); err != nil {
				return
			}
		}
	}
}
