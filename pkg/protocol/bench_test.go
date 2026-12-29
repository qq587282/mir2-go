package protocol

import "testing"

var benchMessage = &TDefaultMessage{Recog: 1, Ident: 3011, Param: 100, Tag: 200, Series: 3}

func BenchmarkDefaultMessagePack(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = benchMessage.Pack()
	}
}

func BenchmarkDefaultMessageUnpack(b *testing.B) {
	data := benchMessage.Pack()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = UnpackDefaultMessage(data)
	}
}

func BenchmarkEncode6BitBuf(b *testing.B) {
	src := []byte("0123456789abcdef0123456789abcdef")
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = Encode6BitBuf(src)
	}
}

func BenchmarkDecode6BitBuf(b *testing.B) {
	src := Encode6BitBuf([]byte("0123456789abcdef0123456789abcdef"))
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, _ = Decode6BitBuf(src)
	}
}

func BenchmarkTUserItemPack(b *testing.B) {
	item := &TUserItem{MakeIndex: 1, Index: 2, Dura: 3, DuraMax: 4}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = item.Pack()
	}
}

func BenchmarkTClientItemPack(b *testing.B) {
	item := NewClientItem(TStdItem{}, 1, 2, 3)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = item.Pack()
	}
}
