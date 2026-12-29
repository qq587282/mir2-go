package network

import (
	"fmt"
	"net"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.uber.org/zap"
)

func TestGateServerManySessions(t *testing.T) {
	logger := zap.NewNop()
	server := NewGateServer("127.0.0.1:0", logger)

	var received int64
	server.OnMessage = func(sess *GateSession, data []byte) {
		atomic.AddInt64(&received, 1)
	}

	if err := server.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	defer server.Stop()

	addr := server.Listener.Addr().String()

	const clients = 200
	const messagesPerClient = 5

	var wg sync.WaitGroup
	var dialErrors int64

	for i := 0; i < clients; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()

			conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
			if err != nil {
				atomic.AddInt64(&dialErrors, 1)
				return
			}
			defer conn.Close()

			payload := EncodePacket([]byte(fmt.Sprintf("client-%d", idx)))
			for j := 0; j < messagesPerClient; j++ {
				if _, err := conn.Write(payload); err != nil {
					return
				}
			}
			time.Sleep(50 * time.Millisecond)
		}(i)
	}

	wg.Wait()
	time.Sleep(300 * time.Millisecond)

	if dialErrors != 0 {
		t.Fatalf("unexpected dial errors: %d", dialErrors)
	}

	got := atomic.LoadInt64(&received)
	if got != clients*messagesPerClient {
		t.Fatalf("expected %d messages, got %d", clients*messagesPerClient, got)
	}
}

func TestGateServerMaxSessions(t *testing.T) {
	logger := zap.NewNop()
	server := NewGateServer("127.0.0.1:0", logger)
	server.MaxSessions = 2

	if err := server.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	defer server.Stop()

	addr := server.Listener.Addr().String()

	var conns []net.Conn
	for i := 0; i < 2; i++ {
		conn, err := net.DialTimeout("tcp", addr, time.Second)
		if err != nil {
			t.Fatalf("dial %d: %v", i, err)
		}
		conns = append(conns, conn)
	}
	defer func() {
		for _, c := range conns {
			c.Close()
		}
	}()

	time.Sleep(200 * time.Millisecond)
	if got := server.GetSessionCount(); got != 2 {
		t.Fatalf("expected 2 sessions, got %d", got)
	}

	// 超出上限的连接会被服务端关闭
	extra, err := net.DialTimeout("tcp", addr, time.Second)
	if err == nil {
		defer extra.Close()
		extra.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
		buf := make([]byte, 1)
		if _, err := extra.Read(buf); err == nil {
			t.Fatal("extra connection should be closed by the server")
		}
	}
}

func BenchmarkEncodePacket(b *testing.B) {
	data := []byte("0123456789abcdef")
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = EncodePacket(data)
	}
}

func BenchmarkDecodePacket(b *testing.B) {
	packet := EncodePacket([]byte("0123456789abcdef"))
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = DecodeMessages(packet)
	}
}
