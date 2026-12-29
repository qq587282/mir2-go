package main

import (
	"encoding/binary"
	"testing"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/protocol"
)

func ensureTestLogger() {
	if logger == nil {
		logger = zap.NewNop()
	}
}

func encodeServerMessage(ident uint16, body string) []byte {
	buf := make([]byte, 6+len(body))
	binary.LittleEndian.PutUint32(buf[0:4], protocol.RUNGATECODE)
	binary.LittleEndian.PutUint16(buf[4:6], ident)
	copy(buf[6:], body)
	return buf
}

func TestProcessLoginServerMessageOpenSession(t *testing.T) {
	ensureTestLogger()

	prev := SessionMap
	SessionMap = make(map[int]string)
	t.Cleanup(func() { SessionMap = prev })

	processLoginServerMessage(encodeServerMessage(protocol.SS_OPENSESSION, "testuser/42"))

	if got := SessionMap[42]; got != "testuser" {
		t.Fatalf("expected session 42 bound to testuser, got %q", got)
	}
}

func TestProcessLoginServerMessageCloseSession(t *testing.T) {
	ensureTestLogger()

	prev := SessionMap
	SessionMap = map[int]string{42: "testuser"}
	t.Cleanup(func() { SessionMap = prev })

	processLoginServerMessage(encodeServerMessage(protocol.SS_CLOSESESSION, "testuser/42"))

	if _, ok := SessionMap[42]; ok {
		t.Fatal("session 42 should be removed")
	}
}

func TestProcessLoginServerMessageInvalidHeader(t *testing.T) {
	ensureTestLogger()

	prev := SessionMap
	SessionMap = make(map[int]string)
	t.Cleanup(func() { SessionMap = prev })

	buf := make([]byte, 10)
	binary.LittleEndian.PutUint32(buf[0:4], 0x12345678)

	processLoginServerMessage(buf)

	if len(SessionMap) != 0 {
		t.Fatal("invalid header should be ignored")
	}
}

func TestProcessLoginServerMessageShortPacket(t *testing.T) {
	ensureTestLogger()

	prev := SessionMap
	SessionMap = make(map[int]string)
	t.Cleanup(func() { SessionMap = prev })

	processLoginServerMessage([]byte{0x55, 0xAA})

	if len(SessionMap) != 0 {
		t.Fatal("short packet should be ignored")
	}
}
