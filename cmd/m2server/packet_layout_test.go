package main

import (
	"testing"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/protocol"
)

// TestServerPacketLayout 验证服务端下发的消息使用 12 字节 TDefaultMessage 头，
// 且消息体紧跟其后（与客户端 6bit 解码后的布局一致）。
func TestServerPacketLayout(t *testing.T) {
	if logger == nil {
		logger = zap.NewNop()
	}

	sess, ch := newTestSession()
	sendMessage(sess, protocol.SM_SYSMESSAGE, 1, 2, 3, 4)

	pkts := receivePackets(ch)
	if len(pkts) != 1 {
		t.Fatalf("expected 1 packet, got %d", len(pkts))
	}

	pkt := pkts[0]
	if len(pkt) != 6+protocol.SizeDefaultMessage {
		t.Fatalf("unexpected packet size: %d", len(pkt))
	}

	msg := protocol.UnpackDefaultMessage(pkt[6:])
	if msg == nil {
		t.Fatal("message should decode")
	}
	if msg.Ident != protocol.SM_SYSMESSAGE || msg.Param != 1 || msg.Tag != 2 || msg.Series != 3 || msg.Recog != 4 {
		t.Fatalf("unexpected message: %+v", msg)
	}
}

func TestSendPacketWithBodyLayout(t *testing.T) {
	sess, ch := newTestSession()
	sendPacket(sess, protocol.SM_MERCHANTSAY, []byte("hello"))

	pkts := receivePackets(ch)
	if len(pkts) != 1 {
		t.Fatalf("expected 1 packet, got %d", len(pkts))
	}

	pkt := pkts[0]
	body := pkt[6+protocol.SizeDefaultMessage:]
	if string(body) != "hello" {
		t.Fatalf("unexpected body: %q", body)
	}
}

func TestClientMessageBodyOffset(t *testing.T) {
	// 客户端消息：12 字节 TDefaultMessage + 内容
	msg := &protocol.TDefaultMessage{Ident: protocol.CM_SAY, Param: 9}
	data := append(msg.Pack(), []byte("hello")...)

	if len(data) < protocol.SizeDefaultMessage {
		t.Fatalf("message too short: %d", len(data))
	}

	parsed := protocol.UnpackDefaultMessage(data)
	if parsed == nil || parsed.Ident != protocol.CM_SAY || parsed.Param != 9 {
		t.Fatalf("unexpected message: %+v", parsed)
	}
	if body := string(data[protocol.SizeDefaultMessage:]); body != "hello" {
		t.Fatalf("unexpected body: %q", body)
	}
}
