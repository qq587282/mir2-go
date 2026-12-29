package main

import (
	"encoding/binary"
	"math/rand"
	"testing"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/network"
	"github.com/mir2go/mir2/pkg/protocol"
)

func TestOnMessageMalformedPackets(t *testing.T) {
	if logger == nil {
		logger = zap.NewNop()
	}

	sess, _ := newTestSession()

	inputs := [][]byte{
		nil,
		{},
		{0x00},
		[]byte("#"),
		[]byte("#1!"),
		[]byte("#1" + "<<<<"),
		[]byte("not a packet"),
		{0x55, 0xAA, 0x55, 0xAA},
		{0x55, 0xAA, 0x55, 0xAA, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF},
		make([]byte, 13),
		make([]byte, 14),
		make([]byte, 20),
	}

	for _, in := range inputs {
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("onMessage panicked for %x: %v", in, r)
				}
			}()
			onMessage(sess, in)
		}()
	}
}

func TestOnMessageRandomBytes(t *testing.T) {
	if logger == nil {
		logger = zap.NewNop()
	}

	sess, _ := newTestSession()
	rnd := rand.New(rand.NewSource(42))

	for i := 0; i < 200; i++ {
		size := rnd.Intn(64)
		buf := make([]byte, size)
		for j := range buf {
			buf[j] = byte(rnd.Intn(256))
		}

		if len(buf) >= protocol.SizeDefaultMessage {
			binary.LittleEndian.PutUint16(buf[4:6], 0xFFFE)
		}

		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("onMessage panicked for %x: %v", buf, r)
				}
			}()
			onMessage(sess, buf)
		}()
	}
}

func TestHandleMessageUnknownIdent(t *testing.T) {
	if logger == nil {
		logger = zap.NewNop()
	}

	sess, _ := newTestSession()
	player := actor.NewPlayer(9995, "tester")
	sd := &SessionData{Player: player, Session: sess}

	prevSessions := Sessions
	prevSessionMap := SessionMap
	Sessions = map[int32]*SessionData{sess.SessionID: sd}
	SessionMap = map[int]string{int(sess.SessionID): "tester"}
	t.Cleanup(func() {
		Sessions = prevSessions
		SessionMap = prevSessionMap
	})

	handleMessage(sess, 0xFFFF, 0, 0, 0, 0, nil)
}

func TestProtocolMalformedDecoding(t *testing.T) {
	cases := [][]byte{
		nil,
		{},
		{0x00},
		{0x3C},
		{0xFF, 0xFF, 0xFF},
		[]byte("invalid"),
	}

	for _, in := range cases {
		if _, err := protocol.DecodeBuffer(string(in)); err == nil && len(in) > 0 {
			// 允许合法输入，仅确保不 panic
			_ = in
		}
		if msg := protocol.UnpackDefaultMessage(in); msg != nil && len(in) < protocol.SizeDefaultMessage {
			t.Fatalf("short message should not decode: %x", in)
		}
		if item := protocol.UnpackTUserItem(in); item != nil && len(in) < protocol.SizeTUserItem {
			t.Fatalf("short user item should not decode: %x", in)
		}
	}
}

func TestEncodePacketRoundTrip(t *testing.T) {
	msg := &protocol.TDefaultMessage{Ident: protocol.SM_SYSMESSAGE, Param: 1, Tag: 2, Series: 3}
	packet := network.EncodePacket(msg.Pack())

	if len(packet) != 6+protocol.SizeDefaultMessage {
		t.Fatalf("unexpected packet size: %d", len(packet))
	}

	decoded := decodeDefault(packet)
	if decoded == nil || decoded.Ident != protocol.SM_SYSMESSAGE {
		t.Fatalf("unexpected decoded message: %+v", decoded)
	}
}
