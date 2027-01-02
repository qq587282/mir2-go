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
	"sync"
	"syscall"
	"time"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/config"
	"github.com/mir2go/mir2/pkg/network"
	"github.com/mir2go/mir2/pkg/protocol"
)

var (
	logger     *zap.Logger
	server     *network.GateServer
	configFile string
	m2Addr     string
)

func init() {
	flag.StringVar(&configFile, "config", "config.yaml", "config file path")
}

func main() {
	flag.Parse()

	zapConfig := zap.NewDevelopmentConfig()
	zapConfig.OutputPaths = []string{"stdout", "rungate.log"}
	zapConfig.ErrorOutputPaths = []string{"stderr", "rungate.log"}
	zapLogger, _ := zapConfig.Build()
	logger = zapLogger
	defer zapLogger.Sync()

	fmt.Println("!!! Starting RunGate !!!")
	logger.Info("Starting RunGate...")

	cfg, err := config.LoadConfig(configFile)
	if err != nil {
		logger.Warn("Failed to load config, using default", zap.Error(err))
		cfg = config.GetDefaultConfig()
	}

	m2Addr = fmt.Sprintf("127.0.0.1:%d", cfg.M2Server.Port)

	addr := fmt.Sprintf("%s:%d", cfg.RunGate.IP, cfg.RunGate.Port)
	server = network.NewGateServer(addr, logger)
	server.MaxSessions = cfg.RunGate.MaxConn
	server.OnConnect = onConnect
	server.OnDisconnect = onDisconnect
	server.OnMessage = onRunMessage

	if err := server.Start(); err != nil {
		logger.Error("Failed to start RunGate", zap.Error(err))
		os.Exit(1)
	}

	fmt.Println("!!! RunGate started on", addr, "!!!")
	logger.Info("RunGate started",
		zap.String("addr", addr),
		zap.Int("maxconn", cfg.RunGate.MaxConn),
		zap.String("m2server", m2Addr),
	)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	logger.Info("Shutting down RunGate...")
	server.Stop()
}

type ClientSession struct {
	m2Conn   net.Conn
	pending  [][]byte
	gotFirst bool
}

var (
	clientSessions = make(map[int32]*ClientSession)
	sessionsMutex  sync.RWMutex
)

func onConnect(sess *network.GateSession) {
	logger.Info("Player connected to RunGate",
		zap.String("addr", sess.Addr),
		zap.Int32("session", sess.SessionID),
	)

	cs := &ClientSession{}
	sessionsMutex.Lock()
	clientSessions[sess.SessionID] = cs
	sessionsMutex.Unlock()

	logger.Info("Launching goroutine to connect to M2Server",
		zap.Int32("session", sess.SessionID),
		zap.String("m2Addr", m2Addr),
	)

	go func() {
		connectM2ForClient(sess, cs)
		logger.Info("M2Server goroutine completed",
			zap.Int32("session", sess.SessionID),
		)
	}()
}

func connectM2ForClient(sess *network.GateSession, cs *ClientSession) {
	for {
		logger.Info("Connecting to M2Server",
			zap.Int32("session", sess.SessionID),
			zap.String("addr", m2Addr),
		)
		conn, err := net.DialTimeout("tcp", m2Addr, 10*time.Second)
		if err != nil {
			logger.Warn("M2Server connection failed",
				zap.Int32("session", sess.SessionID),
				zap.Error(err),
			)
			time.Sleep(3 * time.Second)
			continue
		}

		sessionsMutex.Lock()
		cs.m2Conn = conn
		sessionsMutex.Unlock()

		logger.Info("Connected to M2Server",
			zap.Int32("session", sess.SessionID),
		)

		sendGM_OPEN(sess, conn)
		flushPending(sess, cs, conn)
		go forwardM2ToClient(sess, conn)
		return
	}
}

// flushPending 把 M2Server 连接建立前收到的客户端消息按序转发。
func flushPending(sess *network.GateSession, cs *ClientSession, conn net.Conn) {
	sessionsMutex.Lock()
	pending := cs.pending
	cs.pending = nil
	sessionsMutex.Unlock()

	for _, decoded := range pending {
		msgHeader := protocol.TMsgHeader{
			Code:          protocol.RUNGATECODE,
			Socket:        int32(sess.SessionID),
			GSocketIdx:    0,
			Ident:         protocol.GM_DATA,
			UserListIndex: 0,
			Length:        int32(len(decoded)),
		}
		headerData := msgHeader.Pack()
		packet := make([]byte, len(headerData)+len(decoded))
		copy(packet, headerData)
		copy(packet[len(headerData):], decoded)
		if _, err := conn.Write(packet); err != nil {
			return
		}
		fmt.Printf("!!! Session %d: flushed %d pending bytes to M2Server !!!\n", sess.SessionID, len(packet))
	}
}

func sendGM_OPEN(sess *network.GateSession, conn net.Conn) {
	ipAddr := sess.Addr
	if idx := strings.Index(ipAddr, ":"); idx != -1 {
		ipAddr = ipAddr[:idx]
	}

	addrData := []byte(ipAddr)
	addrLen := len(addrData) + 1

	msgHeader := protocol.TMsgHeader{
		Code:          protocol.RUNGATECODE,
		Socket:        int32(sess.SessionID),
		GSocketIdx:    uint16(sess.SessionID),
		Ident:         protocol.GM_OPEN,
		UserListIndex: 0,
		Length:        int32(addrLen),
	}

	headerData := msgHeader.Pack()
	packet := make([]byte, len(headerData)+addrLen)
	copy(packet, headerData)
	copy(packet[len(headerData):], addrData)

	fmt.Printf("!!! Session %d: Sending GM_OPEN to M2Server, len=%d, header=%x, ip=%s !!!\n",
		sess.SessionID, len(packet), headerData, ipAddr)

	_, err := conn.Write(packet)
	if err != nil {
		fmt.Printf("!!! Session %d: Failed to send GM_OPEN: %v !!!\n", sess.SessionID, err)
		return
	}

	fmt.Printf("!!! Session %d: GM_OPEN sent successfully !!!\n", sess.SessionID)
}

func forwardM2ToClient(sess *network.GateSession, conn net.Conn) {
	buf := make([]byte, 8192)
	partialData := make([]byte, 0)

	for {
		n, err := conn.Read(buf)
		if err != nil {
			if err != io.EOF {
				fmt.Printf("!!! M2Server read error for session %d: %v !!!\n", sess.SessionID, err)
			}
			fmt.Printf("!!! M2Server connection lost for session %d !!!\n", sess.SessionID)
			sess.Close()
			return
		}

		fmt.Printf("!!! Session %d: received %d bytes from M2Server: %x !!!\n", sess.SessionID, n, buf[:n])

		partialData = append(partialData, buf[:n]...)

		for len(partialData) >= 6 {
			if binary.LittleEndian.Uint32(partialData[0:4]) == protocol.RUNGATECODE {
				rawLen := binary.LittleEndian.Uint16(partialData[4:6])
				rawPacket := rawLen&0x8000 != 0
				msgLen := int(rawLen & 0x7FFF)
				totalLen := 6 + msgLen

				if len(partialData) < totalLen {
					break
				}

				clientData := partialData[6:totalLen]
				packet, ok := encodeM2FrameForClient(clientData, rawPacket)
				if ok {
					fmt.Printf("!!! Session %d: forwarding to client: %s !!!\n", sess.SessionID, packet)
					sess.Send([]byte(packet))
				}
				partialData = partialData[totalLen:]
			} else {
				partialData = partialData[1:]
			}
		}
	}
}

func encodeM2FrameForClient(clientData []byte, raw bool) (string, bool) {
	if raw {
		return "#" + string(clientData) + "!", true
	}
	if len(clientData) < protocol.SizeDefaultMessage {
		return "", false
	}
	encodedHeader := encode6Bit(clientData[:protocol.SizeDefaultMessage])
	return "#" + encodedHeader + string(clientData[protocol.SizeDefaultMessage:]) + "!", true
}

func onDisconnect(sess *network.GateSession) {
	fmt.Printf("!!! Player disconnected: %s session=%d !!!\n", sess.Addr, sess.SessionID)
	logger.Info("Player disconnected from RunGate",
		zap.String("addr", sess.Addr),
		zap.Int32("session", sess.SessionID),
	)

	sessionsMutex.Lock()
	if cs, ok := clientSessions[sess.SessionID]; ok {
		if cs.m2Conn != nil {
			cs.m2Conn.Close()
		}
		delete(clientSessions, sess.SessionID)
	}
	sessionsMutex.Unlock()
}

func onRunMessage(sess *network.GateSession, data []byte) {
	fmt.Printf("!!! onRunMessage: session=%d, data_len=%d, data=%x !!!\n", sess.SessionID, len(data), data)
	dataStr := string(data)

	if len(dataStr) > 0 && dataStr[0] == '#' {
		if !strings.HasSuffix(dataStr, "!") {
			fmt.Printf("!!! Session %d: message doesn't end with ! !!!\n", sess.SessionID)
			return
		}

		sessionCode := int(dataStr[1] - '0')
		if sessionCode < 1 || sessionCode > 9 {
			fmt.Printf("!!! Session %d: invalid session code %d !!!\n", sess.SessionID, sessionCode)
			return
		}

		idx := strings.Index(dataStr, "!")
		if idx < 2 {
			fmt.Printf("!!! Session %d: invalid message format !!!\n", sess.SessionID)
			return
		}

		encoded := dataStr[2:idx]

		sessionsMutex.RLock()
		cs, ok := clientSessions[sess.SessionID]
		sessionsMutex.RUnlock()
		if !ok || cs == nil {
			fmt.Printf("!!! Session %d: no client session found !!!\n", sess.SessionID)
			return
		}

		if !cs.gotFirst {
			if full := decode6Bit(encoded); len(full) >= 2 && strings.HasPrefix(string(full), "**") {
				cs.gotFirst = true
				fmt.Printf("!!! Session %d: RunLogin received: %s !!!\n", sess.SessionID, string(full))
				forwardRawToM2(sess, cs, full)
				return
			}
			cs.gotFirst = true
		}

		if len(encoded) < protocol.DEFBLOCKSIZE {
			fmt.Printf("!!! Session %d: message too short (need at least %d encoded chars) !!!\n", sess.SessionID, protocol.DEFBLOCKSIZE)
			return
		}

		headerBytes := decode6Bit(encoded[:protocol.DEFBLOCKSIZE])
		if len(headerBytes) < protocol.SizeDefaultMessage {
			fmt.Printf("!!! Session %d: header decode failed (len=%d) !!!\n", sess.SessionID, len(headerBytes))
			return
		}

		decoded := make([]byte, 0, protocol.SizeDefaultMessage+len(encoded)-protocol.DEFBLOCKSIZE)
		decoded = append(decoded, headerBytes[:protocol.SizeDefaultMessage]...)
		decoded = append(decoded, []byte(encoded[protocol.DEFBLOCKSIZE:])...)

		fmt.Printf("!!! Client message: session=%d, encoded_len=%d, decoded_len=%d, decoded=%x !!!\n",
			sess.SessionID, len(encoded), len(decoded), decoded)

		ident := binary.LittleEndian.Uint16(decoded[4:6])
		fmt.Printf("!!! Session %d: ident=%d !!!\n", sess.SessionID, ident)

		sessionsMutex.Lock()
		conn := cs.m2Conn
		if conn == nil {
			cs.pending = append(cs.pending, decoded)
			pendingCount := len(cs.pending)
			sessionsMutex.Unlock()
			fmt.Printf("!!! Session %d: M2Server not connected, queuing message (%d) !!!\n", sess.SessionID, pendingCount)
			return
		}
		sessionsMutex.Unlock()

		msgHeader := protocol.TMsgHeader{
			Code:          protocol.RUNGATECODE,
			Socket:        int32(sess.SessionID),
			GSocketIdx:    0,
			Ident:         protocol.GM_DATA,
			UserListIndex: 0,
			Length:        int32(len(decoded)),
		}

		headerData := msgHeader.Pack()
		packet := make([]byte, len(headerData)+len(decoded))
		copy(packet, headerData)
		copy(packet[len(headerData):], decoded)

		fmt.Printf("!!! Sending to M2Server: len=%d, header=%x, data=%x !!!\n", len(packet), headerData, decoded)

		if _, err := conn.Write(packet); err != nil {
			fmt.Printf("!!! Session %d: Failed to forward to M2Server: %v !!!\n", sess.SessionID, err)
			conn.Close()
			sessionsMutex.Lock()
			cs.m2Conn = nil
			sessionsMutex.Unlock()
			go connectM2ForClient(sess, cs)
			return
		}

		fmt.Printf("!!! Session %d: forwarded %d bytes to M2Server !!!\n", sess.SessionID, len(packet))
		return
	}

	fmt.Printf("!!! Session %d: non-# message, len=%d !!!\n", sess.SessionID, len(data))
}

func forwardRawToM2(sess *network.GateSession, cs *ClientSession, data []byte) {
	sessionsMutex.Lock()
	conn := cs.m2Conn
	if conn == nil {
		cs.pending = append(cs.pending, data)
		sessionsMutex.Unlock()
		fmt.Printf("!!! Session %d: M2Server not connected, queuing RunLogin (%d) !!!\n", sess.SessionID, len(cs.pending))
		return
	}
	sessionsMutex.Unlock()

	msgHeader := protocol.TMsgHeader{
		Code:          protocol.RUNGATECODE,
		Socket:        int32(sess.SessionID),
		GSocketIdx:    0,
		Ident:         protocol.GM_DATA,
		UserListIndex: 0,
		Length:        int32(len(data)),
	}
	headerData := msgHeader.Pack()
	packet := make([]byte, len(headerData)+len(data))
	copy(packet, headerData)
	copy(packet[len(headerData):], data)
	if _, err := conn.Write(packet); err != nil {
		fmt.Printf("!!! Session %d: Failed to forward RunLogin: %v !!!\n", sess.SessionID, err)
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
