package main

import (
	"testing"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/game"
	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/guild"
)

func setupCastleNPCTest(t *testing.T) (*actor.Player, *SessionData, *game.TCastle) {
	t.Helper()

	if logger == nil {
		logger = zap.NewNop()
	}

	game.DefaultCastleManager.Initialize()
	castle := game.GetCastle(0)
	if castle == nil {
		t.Fatal("castle not initialized")
	}

	sess, _ := newTestSession()
	player := actor.NewPlayer(9701, "leader")
	player.GuildID = 55
	player.GuildRank = 1

	sd := &SessionData{Player: player, Session: sess}

	g := &guild.TGuild{ID: 55, Name: "攻城公会"}
	prevGuilds := guild.DefaultGuildManager
	guild.DefaultGuildManager = guild.NewGuildManager()
	guild.DefaultGuildManager.Guilds[g.ID] = g
	guild.DefaultGuildManager.GuildsByName[g.Name] = g
	t.Cleanup(func() { guild.DefaultGuildManager = prevGuilds })

	return player, sd, castle
}

func TestCastleOfficialRegister(t *testing.T) {
	_, sd, castle := setupCastleNPCTest(t)

	if !handleCastleOfficialSelect(sd.Session, sd, "@攻城登记") {
		t.Fatal("selection should be handled")
	}
	if castle.PendingAttackCount() != 1 {
		t.Fatalf("expected 1 pending attack, got %d", castle.PendingAttackCount())
	}
}

func TestCastleOfficialRegisterRequiresLeader(t *testing.T) {
	player, sd, castle := setupCastleNPCTest(t)
	player.GuildRank = 3

	handleCastleOfficialSelect(sd.Session, sd, "@攻城登记")

	if castle.PendingAttackCount() != 0 {
		t.Fatal("non-leader should not register")
	}
}

func TestCastleOfficialWithdrawTax(t *testing.T) {
	player, sd, castle := setupCastleNPCTest(t)

	castle.SetOwner(guild.DefaultGuildManager.GetGuild(55))
	castle.AddTax(800)

	handleCastleOfficialSelect(sd.Session, sd, "@收取税金")

	if player.Gold != 800 {
		t.Fatalf("expected 800 gold, got %d", player.Gold)
	}
	if castle.GetTax() != 0 {
		t.Fatalf("tax should be collected, got %d", castle.GetTax())
	}
}

func TestCastleOfficialWithdrawRequiresOwner(t *testing.T) {
	player, sd, castle := setupCastleNPCTest(t)

	castle.SetOwner(guild.DefaultGuildManager.GetGuild(99))
	castle.AddTax(800)

	handleCastleOfficialSelect(sd.Session, sd, "@收取税金")

	if player.Gold != 0 {
		t.Fatal("non-owner should not withdraw tax")
	}
	if castle.GetTax() != 800 {
		t.Fatal("tax should stay in castle")
	}
}

func TestCastleOfficialDoorToggle(t *testing.T) {
	player, sd, castle := setupCastleNPCTest(t)

	castle.SetOwner(guild.DefaultGuildManager.GetGuild(55))
	defense := game.EnsureCastleDefense(castle)

	handleCastleOfficialSelect(sd.Session, sd, "@城门开关")
	if !defense.DoorOpen {
		t.Fatal("owner should open the door")
	}

	handleCastleOfficialSelect(sd.Session, sd, "@城门开关")
	if defense.DoorOpen {
		t.Fatal("owner should close the door")
	}

	player.GuildID = 77
	handleCastleOfficialSelect(sd.Session, sd, "@城门开关")
	if defense.DoorOpen {
		t.Fatal("outsider should not open the door during peace")
	}
}

func TestCastleOfficialUnknownSelection(t *testing.T) {
	_, sd, _ := setupCastleNPCTest(t)

	if handleCastleOfficialSelect(sd.Session, sd, "@buy") {
		t.Fatal("unrelated selection should not be handled")
	}
}
