package actor

import "testing"

func TestPlayerCharDescAddStatus(t *testing.T) {
	p := NewPlayer(1, "tester")
	p.Job = JobWizard
	p.CastleType = 2
	p.Store = true

	desc := p.GetCharDesc()
	if desc == nil {
		t.Fatal("expected char desc")
	}
	want := int32(uint32(JobWizard) | uint32(2)<<8 | 1<<16)
	if desc.AddStatus != want {
		t.Fatalf("AddStatus = %d, want %d", desc.AddStatus, want)
	}
}
