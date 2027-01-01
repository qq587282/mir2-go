package game

import (
	"strings"
	"testing"
	"time"

	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/guild"
)

func setupCommandTest(t *testing.T) (*actor.Player, *[]string) {
	t.Helper()

	cm := NewCastleManager()
	castle := newTestCastle()
	cm.AddCastle(castle)
	prevMgr := DefaultCastleManager
	DefaultCastleManager = cm
	t.Cleanup(func() { DefaultCastleManager = prevMgr })

	player := actor.NewPlayer(9901, "gm")
	player.Permission = 10

	var messages []string
	prevHook := actor.SendMessageToPlayer
	actor.SendMessageToPlayer = func(p *actor.Player, msg string) {
		messages = append(messages, msg)
	}
	t.Cleanup(func() { actor.SendMessageToPlayer = prevHook })

	return player, &messages
}

func TestCmdRegisterCastle(t *testing.T) {
	player, messages := setupCommandTest(t)

	g := &guild.TGuild{ID: 42, Name: "攻城公会"}
	prevGuilds := guild.DefaultGuildManager
	guild.DefaultGuildManager = guild.NewGuildManager()
	t.Cleanup(func() { guild.DefaultGuildManager = prevGuilds })
	guild.DefaultGuildManager.Guilds[g.ID] = g
	guild.DefaultGuildManager.GuildsByName[g.Name] = g

	if !DefaultCommandManager.Execute(player, "REGCASTLE 沙巴克城 攻城公会") {
		t.Fatalf("command failed: %v", *messages)
	}

	castle := GetCastle(0)
	if castle.PendingAttackCount() != 1 {
		t.Fatalf("expected 1 pending attack, got %d", castle.PendingAttackCount())
	}
	if len(*messages) == 0 || !strings.Contains((*messages)[len(*messages)-1], "已登记") {
		t.Fatalf("unexpected reply: %v", *messages)
	}
}

func TestCmdRegisterCastleRejectsUnknownGuild(t *testing.T) {
	player, messages := setupCommandTest(t)

	DefaultCommandManager.Execute(player, "REGCASTLE 沙巴克城 不存在的公会")

	if len(*messages) == 0 || !strings.Contains((*messages)[len(*messages)-1], "公会不存在") {
		t.Fatalf("unexpected reply: %v", *messages)
	}
}

func TestCmdStartAndStopCastle(t *testing.T) {
	player, messages := setupCommandTest(t)

	if !DefaultCommandManager.Execute(player, "STARTCASTLE") {
		t.Fatalf("start failed: %v", *messages)
	}

	castle := GetCastle(0)
	if castle.State != CASTLE_STATE_WAR {
		t.Fatalf("expected war state, got %d", castle.State)
	}

	if !DefaultCommandManager.Execute(player, "STOPCASTLE") {
		t.Fatalf("stop failed: %v", *messages)
	}
	if castle.State != CASTLE_STATE_WAR_END {
		t.Fatalf("expected war end, got %d", castle.State)
	}
}

func TestCmdCastleInfo(t *testing.T) {
	player, messages := setupCommandTest(t)

	castle := GetCastle(0)
	castle.Guild = &guild.TGuild{ID: 5, Name: "守城公会"}
	castle.GuildName = "守城公会"
	castle.Tax = 500

	if !DefaultCommandManager.Execute(player, "CASTLEINFO") {
		t.Fatalf("info failed: %v", *messages)
	}

	last := (*messages)[len(*messages)-1]
	if !strings.Contains(last, "守城公会") || !strings.Contains(last, "500") {
		t.Fatalf("unexpected info: %q", last)
	}
}

func TestCmdRegisterCastlePermission(t *testing.T) {
	player, messages := setupCommandTest(t)
	player.Permission = 0

	if DefaultCommandManager.Execute(player, "REGCASTLE 沙巴克城 任意公会") {
		t.Fatal("normal player should not register castle attacks")
	}
	if len(*messages) == 0 {
		t.Fatal("permission denial should send a message")
	}
}

func TestCastleProcessWithRegistration(t *testing.T) {
	_, _ = setupCommandTest(t)

	castle := GetCastle(0)
	g := &guild.TGuild{ID: 77, Name: "攻城公会"}

	start := time.Date(2026, 12, 29, castle.WarHour, 0, 0, 0, time.Local)
	if !castle.RegisterAttack(g, start) {
		t.Fatal("registration failed")
	}

	castle.Process(start)
	if castle.State != CASTLE_STATE_WAR {
		t.Fatalf("war should start, got %d", castle.State)
	}
}

func TestChangeSabukLordCommand(t *testing.T) {
	DefaultCastleManager.Initialize()
	castle := GetCastle(0)
	if castle == nil {
		t.Fatal("castle not initialized")
	}

	g := guild.DefaultGuildManager.CreateGuild("leader", "SabukLords")
	if g == nil {
		t.Fatal("failed to create guild")
	}
	t.Cleanup(func() {
		castle.SetOwner(nil)
		guild.DefaultGuildManager.CancelGuild(g.ID)
	})

	player := actor.NewPlayer(9101, "leader")
	player.GuildID = g.ID
	player.GuildRank = int(guild.GUILDRANK_LEADER)
	actor.GetPlayerManager().AddPlayer(player)
	t.Cleanup(func() { actor.GetPlayerManager().DelPlayer(player.ID) })

	if !cmdChangeSabukLord(player, []string{castle.CastleName, g.Name}) {
		t.Fatal("command failed")
	}
	if owner := castle.GetOwnerGuild(); owner == nil || owner.ID != g.ID {
		t.Fatalf("unexpected castle owner: %+v", owner)
	}
	if player.CastleType != 1 {
		t.Fatalf("leader castle type = %d, want 1", player.CastleType)
	}
}
