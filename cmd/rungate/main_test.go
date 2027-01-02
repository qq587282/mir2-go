package main

import (
	"strings"
	"testing"

	"github.com/mir2go/mir2/pkg/protocol"
)

func TestEncodeM2FrameForClientRawStatus(t *testing.T) {
	got, ok := encodeM2FrameForClient([]byte("+GOOD/12345"), true)
	if !ok || got != "#+GOOD/12345!" {
		t.Fatalf("raw frame = %q ok=%v", got, ok)
	}
}

func TestEncodeM2FrameForClientDefaultMessage(t *testing.T) {
	msg := &protocol.TDefaultMessage{
		Recog:  7,
		Ident:  protocol.SM_HIT,
		Param:  11,
		Tag:    12,
		Series: 2,
	}
	data := append(msg.Pack(), []byte("body")...)
	got, ok := encodeM2FrameForClient(data, false)
	if !ok || !strings.HasSuffix(got, "body!") || !strings.HasPrefix(got, "#") {
		t.Fatalf("normal frame = %q ok=%v", got, ok)
	}
	if strings.HasPrefix(got, "#+") {
		t.Fatalf("normal frame wrongly looks raw: %q", got)
	}
}
