package skill

import (
	"testing"

	"github.com/mir2go/mir2/pkg/protocol"
)

func TestLoadExtendedMagics(t *testing.T) {
	mm := NewMagicManager()
	mm.LoadDefaultMagics()

	ids := []uint16{
		protocol.SKILL_SINSU,
		protocol.SKILL_BIGHEALLING,
		protocol.SKILL_CLOAK,
		protocol.SKILL_LIONROAR,
		protocol.SKILL_MOOTEBO,
		protocol.SKILL_RAGE,
		protocol.SKILL_AEGISSHIELD,
		protocol.SKILL_METEORSTRIKE,
	}

	for _, id := range ids {
		if mm.GetMagic(id) == nil {
			t.Fatalf("magic %d should be registered", id)
		}
	}
}

func TestLoadExtendedMagicsKeepsExisting(t *testing.T) {
	mm := NewMagicManager()
	mm.LoadDefaultMagics()

	// 内置表中的火球术不应被扩展表覆盖
	fireball := mm.GetMagic(protocol.SKILL_FIREBALL)
	if fireball == nil {
		t.Fatal("fireball should exist")
	}
	if fireball.Spell != 15 {
		t.Fatalf("unexpected fireball spell: %d", fireball.Spell)
	}
}

func TestLoadExtendedMagicsNilManager(t *testing.T) {
	var mm *MagicManager
	mm.LoadExtendedMagics()
}

func TestAllDefaultMagicsHaveNames(t *testing.T) {
	mm := NewMagicManager()
	mm.LoadDefaultMagics()

	for id, magic := range mm.GetAllMagics() {
		if magic == nil {
			t.Fatalf("magic %d is nil", id)
		}
		if magic.MagicName == "" {
			t.Fatalf("magic %d has no name", id)
		}
	}
}
