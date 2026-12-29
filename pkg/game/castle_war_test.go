package game

import (
	"os"
	"testing"
	"time"

	"github.com/mir2go/mir2/pkg/game/guild"
)

func newTestCastle() *TCastle {
	return &TCastle{
		CastleID:       0,
		CastleName:     "沙巴克城",
		MapName:        "0",
		State:          CASTLE_STATE_OPEN,
		TodayDate:      time.Now(),
		WarHour:        defaultWarHour,
		WarDuration:    defaultWarDuration,
		GetCastleTime:  defaultGetCastle,
		ShowEndMsg:     defaultShowEndMsg,
		WarRangeX:      defaultWarRange,
		WarRangeY:      defaultWarRange,
		PendingAttacks: map[int32]PendingAttack{},
		AttackGuilds:   map[int32]*guild.TGuild{},
		RegUsers:       map[int32]bool{},
		Palace:         &MapPoint{MapName: "33", X: 617, Y: 274},
		SecretGate:     &MapPoint{MapName: "34", X: 600, Y: 300},
		HomeMap:        "0",
		HomeX:          300,
		HomeY:          300,
	}
}

func newTestGuild(id int32, name string) *guild.TGuild {
	return &guild.TGuild{ID: id, Name: name}
}

func TestRegisterAttack(t *testing.T) {
	c := newTestCastle()
	now := time.Now()
	attacker := newTestGuild(1, "攻击公会")

	if !c.RegisterAttack(attacker, now) {
		t.Fatal("first registration should succeed")
	}
	if c.RegisterAttack(attacker, now) {
		t.Fatal("duplicate registration should fail")
	}
	if c.PendingAttackCount() != 1 {
		t.Fatalf("expected 1 pending attack, got %d", c.PendingAttackCount())
	}

	owner := newTestGuild(2, "拥有者")
	c.Guild = owner
	if c.RegisterAttack(owner, now) {
		t.Fatal("owner should not register as attacker")
	}
}

func TestProcessStartsWarAtWarHour(t *testing.T) {
	c := newTestCastle()
	attacker := newTestGuild(1, "攻击公会")

	now := time.Date(2026, 12, 29, c.WarHour, 0, 0, 0, time.Local)
	c.RegisterAttack(attacker, now)

	var messages []string
	prev := CastleBroadcast
	CastleBroadcast = func(text string) { messages = append(messages, text) }
	t.Cleanup(func() { CastleBroadcast = prev })

	c.Process(now)

	if c.State != CASTLE_STATE_WAR {
		t.Fatalf("expected war state, got %d", c.State)
	}
	if c.WarEndTime.Sub(c.WarStartTime) != c.WarDuration {
		t.Fatalf("unexpected war duration: %v", c.WarEndTime.Sub(c.WarStartTime))
	}
	if !c.IsAttacker(attacker.ID) {
		t.Fatal("attacker should be part of the war")
	}
	if len(messages) == 0 {
		t.Fatal("war start should broadcast a message")
	}
	if c.PendingAttackCount() != 0 {
		t.Fatal("pending attacks should be consumed")
	}
}

func TestProcessDoesNotStartWithoutAttacker(t *testing.T) {
	c := newTestCastle()
	now := time.Date(2026, 12, 29, c.WarHour, 0, 0, 0, time.Local)

	c.Process(now)

	if c.State != CASTLE_STATE_OPEN {
		t.Fatalf("war should not start without attackers, state=%d", c.State)
	}
}

func TestProcessStopsWarAfterDuration(t *testing.T) {
	c := newTestCastle()
	attacker := newTestGuild(1, "攻击公会")

	start := time.Date(2026, 12, 29, c.WarHour, 0, 0, 0, time.Local)
	c.RegisterAttack(attacker, start)
	c.Process(start)

	end := start.Add(c.WarDuration + time.Minute)
	c.Process(end)

	if c.State != CASTLE_STATE_WAR_END {
		t.Fatalf("expected war end state, got %d", c.State)
	}
	if c.AttackGuildCount() != 0 {
		t.Fatal("attackers should be cleared after war")
	}
}

func TestProcessShowsEndWarning(t *testing.T) {
	c := newTestCastle()
	attacker := newTestGuild(1, "攻击公会")

	start := time.Date(2026, 12, 29, c.WarHour, 0, 0, 0, time.Local)
	c.RegisterAttack(attacker, start)
	c.Process(start)

	var messages []string
	prev := CastleBroadcast
	CastleBroadcast = func(text string) { messages = append(messages, text) }
	t.Cleanup(func() { CastleBroadcast = prev })

	c.Process(start.Add(c.WarDuration - c.ShowEndMsg/2))

	if !c.ShowOverMsg {
		t.Fatal("end warning should be shown")
	}
	if len(messages) == 0 {
		t.Fatal("warning should broadcast a message")
	}
}

func TestCanGetCastleRequiresTimeAndPalace(t *testing.T) {
	c := newTestCastle()
	attacker := newTestGuild(1, "攻击公会")

	start := time.Date(2026, 12, 29, c.WarHour, 0, 0, 0, time.Local)
	c.RegisterAttack(attacker, start)
	c.Process(start)

	if c.CanGetCastle(start, attacker.ID, nil) {
		t.Fatal("cannot capture before GetCastleTime")
	}

	after := start.Add(c.GetCastleTime + time.Minute)
	if c.CanGetCastle(after, attacker.ID, []int32{99}) {
		t.Fatal("cannot capture while other guild holds the palace")
	}
	if !c.CanGetCastle(after, attacker.ID, []int32{attacker.ID}) {
		t.Fatal("should capture with clear palace")
	}
	if !c.CanGetCastle(after, attacker.ID, nil) {
		t.Fatal("should capture with empty palace")
	}
}

func TestCaptureCastleTransfersOwner(t *testing.T) {
	c := newTestCastle()
	attacker := newTestGuild(1, "攻击公会")

	start := time.Date(2026, 12, 29, c.WarHour, 0, 0, 0, time.Local)
	c.RegisterAttack(attacker, start)
	c.Process(start)

	var messages []string
	prev := CastleBroadcast
	CastleBroadcast = func(text string) { messages = append(messages, text) }
	t.Cleanup(func() { CastleBroadcast = prev })

	if !c.CaptureCastle(attacker, start.Add(c.GetCastleTime)) {
		t.Fatal("capture failed")
	}

	if c.Guild == nil || c.Guild.ID != attacker.ID {
		t.Fatalf("owner not transferred: %+v", c.Guild)
	}
	if c.GuildName != attacker.Name {
		t.Fatalf("owner name not updated: %q", c.GuildName)
	}
	if c.State != CASTLE_STATE_OPEN {
		t.Fatalf("state should return to open, got %d", c.State)
	}
	if len(messages) == 0 {
		t.Fatal("capture should broadcast a message")
	}
}

func TestInWarArea(t *testing.T) {
	c := newTestCastle()

	if !c.InWarArea("0", 300, 300) {
		t.Fatal("castle home should be inside the war area")
	}
	if c.InWarArea("0", 10, 10) {
		t.Fatal("far position should be outside the war area")
	}
	if c.InWarArea("0", 617, 274) {
		t.Fatal("palace coordinates on castle map should be outside the palace area")
	}
	if !c.InWarArea("33", 10, 10) {
		t.Fatal("palace map should always be inside the war area")
	}
	if !c.InWarArea("34", 10, 10) {
		t.Fatal("secret map should always be inside the war area")
	}
}

func TestCastleSaveLoad(t *testing.T) {
	dir := t.TempDir()
	c := newTestCastle()
	owner := newTestGuild(7, "测试公会")
	c.Guild = owner
	c.GuildName = owner.Name
	c.Tax = 1234
	c.IncomeToday = 99
	c.WarDate = time.Now().Add(24 * time.Hour)

	if err := c.SaveTo(dir); err != nil {
		t.Fatalf("save: %v", err)
	}

	loaded := newTestCastle()
	loaded.Tax = 0
	if err := loaded.LoadFrom(dir); err != nil {
		t.Fatalf("load: %v", err)
	}

	if loaded.GuildName != owner.Name {
		t.Fatalf("owner not restored: %q", loaded.GuildName)
	}
	if loaded.Tax != 1234 || loaded.IncomeToday != 99 {
		t.Fatalf("tax not restored: %d/%d", loaded.Tax, loaded.IncomeToday)
	}
	if loaded.State == CASTLE_STATE_WAR {
		t.Fatal("loaded castle should not resume war")
	}
}

func TestLoadCastleConfigFile(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/CastleConfig.txt"
	content := `[0]
Name=沙巴克城
Map=0
PalaceMap=0
PalaceX=617
PalaceY=274
HomeMap=0
HomeX=300
HomeY=300
WarHour=21
WarTime=7200
GetCastleTime=300
ShowEndMsg=120
WarRangeX=50
WarRangeY=50
OwnerGuild=测试公会
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	cm := NewCastleManager()
	if err := cm.LoadCastleConfigFile(path); err != nil {
		t.Fatalf("load: %v", err)
	}

	c := cm.GetCastle(0)
	if c == nil {
		t.Fatal("castle not loaded")
	}
	if c.CastleName != "沙巴克城" || c.WarHour != 21 {
		t.Fatalf("unexpected castle: %+v", c)
	}
	if c.WarDuration != 2*time.Hour || c.GetCastleTime != 5*time.Minute {
		t.Fatalf("unexpected durations: %v/%v", c.WarDuration, c.GetCastleTime)
	}
	if c.GuildName != "测试公会" {
		t.Fatalf("owner not loaded: %q", c.GuildName)
	}
	if c.WarRangeX != 50 || c.WarRangeY != 50 {
		t.Fatalf("unexpected range: %d/%d", c.WarRangeX, c.WarRangeY)
	}
}

func TestLoadCastleConfigMissingFile(t *testing.T) {
	cm := NewCastleManager()
	if err := cm.LoadCastleConfigFile(t.TempDir() + "/missing.txt"); err == nil {
		t.Fatal("expected error")
	}
}
