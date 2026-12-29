package protocol

import (
	"encoding/binary"
	"testing"
)

func TestTDefaultMessageSize(t *testing.T) {
	msg := &TDefaultMessage{Recog: 7, Ident: 3011, Param: 100, Tag: 200, Series: 3}
	buf := msg.Pack()

	if len(buf) != SizeDefaultMessage {
		t.Fatalf("expected %d bytes, got %d", SizeDefaultMessage, len(buf))
	}
	if SizeDefaultMessage != 12 {
		t.Fatalf("TDefaultMessage must be 12 bytes like Grobal2.pas, got %d", SizeDefaultMessage)
	}

	got := UnpackDefaultMessage(buf)
	if got == nil {
		t.Fatal("unpack failed")
	}
	if got.Recog != 7 || got.Ident != 3011 || got.Param != 100 || got.Tag != 200 || got.Series != 3 {
		t.Fatalf("unexpected round-trip: %+v", got)
	}

	if UnpackDefaultMessage(buf[:SizeDefaultMessage-1]) != nil {
		t.Fatal("short buffer should not decode")
	}
}

func TestTDefaultMessageSixBitRoundTrip(t *testing.T) {
	msg := &TDefaultMessage{Ident: 2001, Param: 1, Tag: 2, Series: 3}
	encoded := EncodeBuffer(msg.Pack())

	decoded, err := DecodeBuffer(encoded)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}

	got := UnpackDefaultMessage(decoded)
	if got == nil || got.Ident != 2001 {
		t.Fatalf("unexpected message after 6-bit round-trip: %+v", got)
	}
}

func TestTStdItemPackSize(t *testing.T) {
	si := TStdItem{}
	copy(si.Name[:], "木剑")
	si.StdMode = 5
	si.Shape = 1
	si.Weight = 6
	si.Looks = 13000
	si.DuraMax = 20
	si.DC = 1
	si.Price = 100

	buf := si.Pack()
	if len(buf) != SizeTStdItem {
		t.Fatalf("expected %d bytes, got %d", SizeTStdItem, len(buf))
	}

	if binary.LittleEndian.Uint16(buf[38:40]) != 13000 {
		t.Errorf("expected Looks 13000, got %d", binary.LittleEndian.Uint16(buf[38:40]))
	}
	if binary.LittleEndian.Uint32(buf[52:56]) != 1 {
		t.Errorf("expected DC 1, got %d", binary.LittleEndian.Uint32(buf[52:56]))
	}
	if binary.LittleEndian.Uint32(buf[76:80]) != 100 {
		t.Errorf("expected Price 100, got %d", binary.LittleEndian.Uint32(buf[76:80]))
	}
}

func TestTClientItemPackSize(t *testing.T) {
	ci := NewClientItem(TStdItem{}, 123, 10, 20)
	buf := ci.Pack()
	if len(buf) != SizeTClientItem {
		t.Fatalf("expected %d bytes, got %d", SizeTClientItem, len(buf))
	}

	if binary.LittleEndian.Uint32(buf[SizeTStdItem:SizeTStdItem+4]) != 123 {
		t.Errorf("expected MakeIndex 123, got %d", binary.LittleEndian.Uint32(buf[SizeTStdItem:SizeTStdItem+4]))
	}
	if binary.LittleEndian.Uint16(buf[SizeTStdItem+4:SizeTStdItem+6]) != 10 {
		t.Errorf("expected Dura 10, got %d", binary.LittleEndian.Uint16(buf[SizeTStdItem+4:SizeTStdItem+6]))
	}
	if binary.LittleEndian.Uint16(buf[SizeTStdItem+6:SizeTStdItem+8]) != 20 {
		t.Errorf("expected DuraMax 20, got %d", binary.LittleEndian.Uint16(buf[SizeTStdItem+6:SizeTStdItem+8]))
	}
}

func TestTUserItemPackSize(t *testing.T) {
	ui := &TUserItem{MakeIndex: 7, Index: 3, Dura: 5, DuraMax: 9}
	ui.AddValue2[0] = 1

	buf := ui.Pack()
	if len(buf) != SizeTUserItem {
		t.Fatalf("expected %d bytes, got %d", SizeTUserItem, len(buf))
	}

	got := UnpackTUserItem(buf)
	if got.MakeIndex != 7 || got.Index != 3 || got.Dura != 5 || got.DuraMax != 9 {
		t.Fatalf("unexpected round-trip result: %+v", got)
	}
	if got.AddValue2[0] != 1 {
		t.Fatalf("expected AddValue2[0]=1, got %d", got.AddValue2[0])
	}
}

func TestTClientSellItemPackSize(t *testing.T) {
	cs := &TClientSellItem{SellDateTime: 45000}
	copy(cs.CharName[:], "hero")
	cs.SellItem.MakeIndex = 11

	buf := cs.Pack()
	if len(buf) != ActorNameLen+1+8+SizeTClientItem {
		t.Fatalf("unexpected size %d", len(buf))
	}
	if binary.LittleEndian.Uint32(buf[ActorNameLen+9+SizeTStdItem:ActorNameLen+9+SizeTStdItem+4]) != 11 {
		t.Fatalf("unexpected MakeIndex offset")
	}
}

func TestTUserStateInfoSize(t *testing.T) {
	size := 4 + 15 + 4 + 15 + 17 + 13*SizeTClientItem
	if size != 1992 {
		t.Fatalf("expected TUserStateInfo size 1992, got %d", size)
	}
}

func TestEncode6BitRoundTrip(t *testing.T) {
	for _, src := range [][]byte{
		[]byte("hello world"),
		[]byte("木剑"),
		{0, 1, 2, 3, 250, 251, 252, 253, 254, 255},
		{},
	} {
		enc := Encode6BitBuf(src)
		dec, err := Decode6BitBuf(enc)
		if err != nil {
			t.Fatalf("decode %q: %v", src, err)
		}
		if string(dec) != string(src) {
			t.Fatalf("round-trip mismatch: %q -> %q -> %q", src, enc, dec)
		}
	}
}

func TestEncode6BitBufPadding(t *testing.T) {
	src := []byte{0x01}
	enc := Encode6BitBuf(src)
	if len(enc) != 2 {
		t.Fatalf("expected 2 bytes for 1 input byte, got %d", len(enc))
	}
	if enc[0] < sixBitBase || enc[1] < sixBitBase {
		t.Fatalf("encoded bytes must be above base: %v", enc)
	}
}

func TestDateTimeConversions(t *testing.T) {
	const want = 45000.5
	got := DoubleToDateTime(want)
	if DateTimeToDouble(got) != want {
		t.Fatalf("round-trip mismatch: %v", DateTimeToDouble(got))
	}
}
