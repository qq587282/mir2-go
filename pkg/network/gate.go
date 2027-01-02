package network

import (
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"sync"
	"time"

	"github.com/mir2go/mir2/pkg/protocol"
	"go.uber.org/zap"
)

type GateSession struct {
	Conn         net.Conn
	Addr         string
	SessionID    int32
	Buffer       []byte
	ReceiveTick  time.Time
	SendTick     time.Time
	Alive        bool
	UserData     interface{}
	SendChan     chan []byte
	ReceiveMutex sync.Mutex
	SendMutex    sync.Mutex
}

type GateServer struct {
	Addr          string
	Listener      net.Listener
	SessionList   map[int32]*GateSession
	SessionMutex  sync.RWMutex
	NextSessionID int32
	MaxSessions   int
	Logger        *zap.Logger
	OnConnect     func(*GateSession)
	OnDisconnect  func(*GateSession)
	OnMessage     func(*GateSession, []byte)
	Running       bool
}

func NewGateServer(addr string, logger *zap.Logger) *GateServer {
	return &GateServer{
		Addr:          addr,
		SessionList:   make(map[int32]*GateSession),
		NextSessionID: 1,
		MaxSessions:   10000,
		Logger:        logger,
	}
}

func (g *GateServer) Start() error {
	var err error
	g.Listener, err = net.Listen("tcp", g.Addr)
	if err != nil {
		return fmt.Errorf("failed to listen: %w", err)
	}
	g.Running = true
	g.Logger.Info("Gate server started", zap.String("addr", g.Addr))

	go g.acceptLoop()
	return nil
}

func (g *GateServer) Stop() {
	g.Running = false
	if g.Listener != nil {
		g.Listener.Close()
	}

	g.SessionMutex.Lock()
	defer g.SessionMutex.Unlock()
	for _, sess := range g.SessionList {
		if sess.Conn != nil {
			sess.Conn.Close()
		}
	}
	g.SessionList = make(map[int32]*GateSession)
	g.Logger.Info("Gate server stopped")
}

func (g *GateServer) acceptLoop() {
	for g.Running {
		conn, err := g.Listener.Accept()
		if err != nil {
			if g.Running {
				g.Logger.Error("accept error", zap.Error(err))
			}
			continue
		}

		g.SessionMutex.Lock()
		if len(g.SessionList) >= g.MaxSessions {
			g.SessionMutex.Unlock()
			conn.Close()
			continue
		}

		sess := &GateSession{
			Conn:        conn,
			Addr:        conn.RemoteAddr().String(),
			SessionID:   g.NextSessionID,
			Buffer:      make([]byte, 0, 16384),
			ReceiveTick: time.Now(),
			SendTick:    time.Now(),
			Alive:       true,
			SendChan:    make(chan []byte, 100),
		}
		g.NextSessionID++
		g.SessionList[sess.SessionID] = sess
		g.SessionMutex.Unlock()

		g.Logger.Info("new connection", zap.String("addr", sess.Addr), zap.Int32("session", sess.SessionID))

		if g.OnConnect != nil {
			g.OnConnect(sess)
		}

		go g.sessionLoop(sess)
	}
}

func (g *GateServer) sessionLoop(sess *GateSession) {
	defer func() {
		if r := recover(); r != nil {
			g.Logger.Error("session panic", zap.Any("error", r), zap.Int32("session", sess.SessionID))
		}

		g.SessionMutex.Lock()
		delete(g.SessionList, sess.SessionID)
		g.SessionMutex.Unlock()

		if sess.Conn != nil {
			sess.Conn.Close()
		}

		if g.OnDisconnect != nil {
			g.OnDisconnect(sess)
		}
		g.Logger.Info("session closed", zap.String("addr", sess.Addr), zap.Int32("session", sess.SessionID))
	}()

	conn := sess.Conn
	conn.SetReadDeadline(time.Now().Add(time.Minute * 30))

	go sess.sendLoop()

	buf := make([]byte, 8192)
	for sess.Alive {
		n, err := conn.Read(buf)
		if err != nil {
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				continue
			}
			if err != io.EOF {
				g.Logger.Error("read error", zap.Error(err))
			}
			break
		}

		sess.ReceiveMutex.Lock()
		sess.Buffer = append(sess.Buffer, buf[:n]...)
		sess.ReceiveTick = time.Now()
		sess.ReceiveMutex.Unlock()

		g.processBuffer(sess)
	}
}

func (g *GateServer) processBuffer(sess *GateSession) {
	sess.ReceiveMutex.Lock()
	defer sess.ReceiveMutex.Unlock()

	buf := sess.Buffer
	g.Logger.Info("processBuffer", zap.Int("bufLen", len(buf)), zap.String("data", fmt.Sprintf("%x", buf[:min(len(buf), 100)])))

	for len(buf) >= 6 {
		if buf[0] == '#' {
			endIdx := -1
			for i := 1; i < len(buf); i++ {
				if buf[i] == '!' {
					endIdx = i
					break
				}
			}
			if endIdx == -1 {
				break
			}

			packet := make([]byte, endIdx+1)
			copy(packet, buf[:endIdx+1])

			if g.OnMessage != nil {
				g.OnMessage(sess, packet)
			}

			buf = buf[endIdx+1:]
			sess.Buffer = buf
			continue
		}

		header := binary.LittleEndian.Uint32(buf[0:4])
		g.Logger.Info("Checking header", zap.Uint32("header", header), zap.Uint32("expected", protocol.RUNGATECODE))

		if header != protocol.RUNGATECODE {
			if len(buf) > 1 {
				buf = buf[1:]
				sess.Buffer = buf
			}
			continue
		}

		msgHeader := binary.LittleEndian.Uint16(buf[10:12])
		g.Logger.Info("Checking msg type", zap.Uint16("msgHeader", msgHeader), zap.Uint16("GM_DATA", protocol.GM_DATA))

		if msgHeader == protocol.GM_DATA || msgHeader == protocol.GM_OPEN || msgHeader == protocol.GM_CLOSE {
			length := binary.LittleEndian.Uint32(buf[16:20])
			totalLen := 20 + int(length)

			if len(buf) < totalLen {
				break
			}

			packet := make([]byte, totalLen)
			copy(packet, buf[:totalLen])

			if g.OnMessage != nil {
				g.OnMessage(sess, packet)
			}

			buf = buf[totalLen:]
			sess.Buffer = buf
			continue
		}

		length := binary.LittleEndian.Uint16(buf[4:6])
		totalLen := 6 + int(length)

		if len(buf) < totalLen {
			break
		}

		packet := make([]byte, length)
		copy(packet, buf[6:totalLen])

		if g.OnMessage != nil {
			g.OnMessage(sess, packet)
		}

		buf = buf[totalLen:]
	}

	sess.Buffer = buf
}

func (s *GateSession) sendLoop() {
	defer s.Conn.Close()

	for data := range s.SendChan {
		s.SendMutex.Lock()
		s.Conn.SetWriteDeadline(time.Now().Add(30 * time.Second))
		_, err := s.Conn.Write(data)
		s.SendMutex.Unlock()

		if err != nil {
			s.Alive = false
			return
		}
		s.SendTick = time.Now()
	}
}

func (s *GateSession) Send(packet []byte) {
	if !s.Alive {
		return
	}

	select {
	case s.SendChan <- packet:
	default:
	}
}

func (s *GateSession) Close() {
	s.Alive = false
	close(s.SendChan)
	if s.Conn != nil {
		s.Conn.Close()
	}
}

func (g *GateServer) Broadcast(packet []byte) {
	g.SessionMutex.RLock()
	defer g.SessionMutex.RUnlock()

	for _, sess := range g.SessionList {
		if sess.Alive {
			sess.Send(packet)
		}
	}
}

func (g *GateServer) GetSessionCount() int {
	g.SessionMutex.RLock()
	defer g.SessionMutex.RUnlock()
	return len(g.SessionList)
}

func EncodePacket(data []byte) []byte {
	length := uint16(len(data))
	packet := make([]byte, 6+length)
	binary.LittleEndian.PutUint32(packet[0:4], protocol.RUNGATECODE)
	binary.LittleEndian.PutUint16(packet[4:6], length)
	copy(packet[6:], data)
	return packet
}

// EncodeRawPacket 发送不经过 TDefaultMessage 编码的原始文本帧（如 +GOOD/<tick>）。
func EncodeRawPacket(data []byte) []byte {
	length := uint16(len(data)) | 0x8000
	packet := make([]byte, 6+len(data))
	binary.LittleEndian.PutUint32(packet[0:4], protocol.RUNGATECODE)
	binary.LittleEndian.PutUint16(packet[4:6], length)
	copy(packet[6:], data)
	return packet
}

func DecodeMessages(buffer []byte) [][]byte {
	var messages [][]byte
	pos := 0

	for pos+protocol.SizeDefaultMessage <= len(buffer) {
		msg := make([]byte, protocol.SizeDefaultMessage)
		copy(msg, buffer[pos:pos+protocol.SizeDefaultMessage])
		messages = append(messages, msg)
		pos += protocol.SizeDefaultMessage
	}

	return messages
}
