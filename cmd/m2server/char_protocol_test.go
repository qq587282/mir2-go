package main

import (
	"strings"
	"testing"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/db"
	"github.com/mir2go/mir2/pkg/protocol"
)

func TestParseCharName(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"testuser/Hero", "Hero"},
		{"Hero", "Hero"},
		{"testuser/Hero\x00\x00", "Hero"},
		{"Hero\x00\x00\x00\x00", "Hero"},
		{"", ""},
	}

	for _, c := range cases {
		if got := parseCharName(encodeTextBody(c.in)); got != c.want {
			t.Fatalf("parseCharName(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestParseNewCharBody(t *testing.T) {
	name, job, gender, hair, ok := parseNewCharBody(encodeTextBody("testuser/NewHero/1/2/0"))
	if !ok {
		t.Fatal("official client body should parse")
	}
	if name != "NewHero" || hair != 1 || job != 2 || gender != 0 {
		t.Fatalf("unexpected parse: name=%q job=%d gender=%d hair=%d", name, job, gender, hair)
	}

	body := make([]byte, 62)
	copy(body, []byte("LegacyHero"))
	body[30] = 1
	body[31] = 0
	body[32] = 3
	name, job, gender, hair, ok = parseNewCharBody(body)
	if !ok {
		t.Fatal("legacy body should parse")
	}
	if name != "LegacyHero" || job != 1 || gender != 0 || hair != 3 {
		t.Fatalf("unexpected legacy parse: name=%q job=%d gender=%d hair=%d", name, job, gender, hair)
	}
}

func TestSendCharListFormat(t *testing.T) {
	if logger == nil {
		logger = zap.NewNop()
	}

	sess, ch := newTestSession()
	sendCharList(sess, []*db.Character{
		{Name: "Hero", Job: 1, Hair: 2, Level: 3, Gender: 0},
		{Name: "Hero2", Job: 0, Hair: 1, Level: 9, Gender: 1},
	})

	pkts := receivePackets(ch)
	if len(pkts) != 1 {
		t.Fatalf("expected 1 packet, got %d", len(pkts))
	}

	msg := decodeDefault(pkts[0])
	if msg == nil || msg.Ident != protocol.SM_QUERYCHR {
		t.Fatalf("unexpected message: %+v", msg)
	}
	if msg.Recog != 2 || msg.Tag != 1 {
		t.Fatalf("unexpected header: recog=%d tag=%d", msg.Recog, msg.Tag)
	}

	rawBody, err := protocol.DecodeBuffer(string(pkts[0][6+protocol.SizeDefaultMessage:]))
	if err != nil {
		t.Fatalf("decode body: %v", err)
	}
	body := string(rawBody)
	if !strings.Contains(body, "Hero/1/2/3/0/") {
		t.Fatalf("unexpected body: %q", body)
	}
	if !strings.Contains(body, "Hero2/0/1/9/1/") {
		t.Fatalf("unexpected body: %q", body)
	}
}
