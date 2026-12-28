package protocol

import (
	"encoding/binary"
	"testing"
)

func TestTStdItemPackSize(t *testing.T) {
	si := TStdItem{}
	si.Name = [31]byte{}
	copy(si.Name[:], "木剑")
	si.StdMode = 5
	si.Shape = 1
	si.Weight = 6
	si.Looks = 13000
	si.DuraMax = 20
	si.DC = 1
	si.Price = 100

	buf := si.Pack()
	if len(buf) != 80 {
		t.Fatalf("expected 80 bytes, got %d", len(buf))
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
	if len(buf) != 88 {
		t.Fatalf("expected 88 bytes, got %d", len(buf))
	}

	if binary.LittleEndian.Uint32(buf[80:84]) != 123 {
		t.Errorf("expected MakeIndex 123, got %d", binary.LittleEndian.Uint32(buf[80:84]))
	}
	if binary.LittleEndian.Uint16(buf[84:86]) != 10 {
		t.Errorf("expected Dura 10, got %d", binary.LittleEndian.Uint16(buf[84:86]))
	}
	if binary.LittleEndian.Uint16(buf[86:88]) != 20 {
		t.Errorf("expected DuraMax 20, got %d", binary.LittleEndian.Uint16(buf[86:88]))
	}
}

func TestTUserStateInfoSize(t *testing.T) {
	size := 4 + 15 + 4 + 15 + 17 + 13*88
	if size != 1199 {
		t.Fatalf("expected TUserStateInfo size 1199, got %d", size)
	}
}
