package main

import (
	"testing"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/guild"
)

func setupGuildAllyTest(t *testing.T) (*actor.Player, *SessionData, *guild.TGuild, *guild.TGuild) {
	t.Helper()

	if logger == nil {
		logger = zap.NewNop()
	}

	sess, _ := newTestSession()
	player := actor.NewPlayer(9801, "leader")
	player.GuildID = 101
	player.GuildRank = 1

	sd := &SessionData{Player: player, Session: sess}

	own := &guild.TGuild{ID: 101, Name: "自己的行会", Leader: "leader"}
	target := &guild.TGuild{ID: 102, Name: "目标行会", Leader: "other"}

	prev := guild.DefaultGuildManager
	guild.DefaultGuildManager = guild.NewGuildManager()
	guild.DefaultGuildManager.Guilds[own.ID] = own
	guild.DefaultGuildManager.GuildsByName[own.Name] = own
	guild.DefaultGuildManager.Guilds[target.ID] = target
	guild.DefaultGuildManager.GuildsByName[target.Name] = target
	t.Cleanup(func() { guild.DefaultGuildManager = prev })

	return player, sd, own, target
}

func TestGuildAlly(t *testing.T) {
	_, sd, own, target := setupGuildAllyTest(t)

	handleGuildAlly(sd.Session, sd, encodeTextBody("目标行会"))

	if len(own.AllyList) != 1 || own.AllyList[0] != target.ID {
		t.Fatalf("ally should be added: %+v", own.AllyList)
	}
	if len(target.AllyList) != 1 || target.AllyList[0] != own.ID {
		t.Fatalf("reverse ally should be added: %+v", target.AllyList)
	}
}

func TestGuildAllyRequiresLeader(t *testing.T) {
	player, sd, own, _ := setupGuildAllyTest(t)
	player.GuildRank = 3

	handleGuildAlly(sd.Session, sd, encodeTextBody("目标行会"))

	if len(own.AllyList) != 0 {
		t.Fatal("non-leader should not create alliance")
	}
}

func TestGuildAllyUnknownGuild(t *testing.T) {
	_, sd, own, _ := setupGuildAllyTest(t)

	handleGuildAlly(sd.Session, sd, encodeTextBody("不存在的行会"))

	if len(own.AllyList) != 0 {
		t.Fatal("unknown guild should not create alliance")
	}
}

func TestGuildBreakAlly(t *testing.T) {
	_, sd, own, target := setupGuildAllyTest(t)

	guild.DefaultGuildManager.AddAlly(own.ID, target.ID)
	handleGuildBreakAlly(sd.Session, sd, encodeTextBody("目标行会"))

	if len(own.AllyList) != 0 {
		t.Fatalf("ally should be removed: %+v", own.AllyList)
	}
}

func TestGuildBreakAllyRequiresLeader(t *testing.T) {
	player, sd, own, target := setupGuildAllyTest(t)

	guild.DefaultGuildManager.AddAlly(own.ID, target.ID)
	player.GuildRank = 2

	handleGuildBreakAlly(sd.Session, sd, encodeTextBody("目标行会"))

	if len(own.AllyList) != 1 {
		t.Fatal("non-leader should not break alliance")
	}
}
