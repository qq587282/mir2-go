package npc

import (
	"testing"

	"github.com/mir2go/mir2/pkg/protocol"
)

func TestNpcFeatureUsesMerchantRaceImg(t *testing.T) {
	n := NewNormNpc(1, "merchant", "0", 10, 20)
	n.Appr = 77

	feature := n.GetFeature()
	if byte(feature) != protocol.RC_ANIMAL {
		t.Fatalf("npc feature raceimg = %d, want %d", byte(feature), protocol.RC_ANIMAL)
	}
	if uint16(uint32(feature)>>16) != 77 {
		t.Fatalf("npc feature appr = %d, want 77", uint16(uint32(feature)>>16))
	}
}
