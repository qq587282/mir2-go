package main

import (
	"testing"

	"github.com/mir2go/mir2/pkg/protocol"
)

func putShortString(buf []byte, offset, size int, value string) {
	if offset < 0 || offset+size > len(buf) {
		return
	}
	if len(value) > size-1 {
		value = value[:size-1]
	}
	buf[offset] = byte(len(value))
	copy(buf[offset+1:offset+1+len(value)], value)
}

func TestDecodeUserEntry(t *testing.T) {
	raw := make([]byte, 174)
	putShortString(raw, 0, 31, "newaccount")
	putShortString(raw, 31, 17, "secret")
	putShortString(raw, 48, 21, "New Account")
	putShortString(raw, 69, 15, "110101-1234567")
	putShortString(raw, 84, 15, "01012345678")
	putShortString(raw, 99, 21, "quiz?")
	putShortString(raw, 120, 13, "answer")
	putShortString(raw, 133, 41, "user@example.com")

	entry, ok := decodeUserEntry(protocol.EncodeBuffer(raw))
	if !ok {
		t.Fatal("decodeUserEntry should succeed")
	}
	if entry.LoginID != "newaccount" || entry.LoginPW != "secret" {
		t.Fatalf("unexpected credentials: %+v", entry)
	}
	if entry.UserName != "New Account" || entry.EMail != "user@example.com" {
		t.Fatalf("unexpected profile: %+v", entry)
	}
	if entry.SSNo != "110101-1234567" || entry.PhoneNum != "01012345678" {
		t.Fatalf("unexpected contact info: %+v", entry)
	}
}
