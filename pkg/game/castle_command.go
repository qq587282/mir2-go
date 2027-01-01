package game

import (
	"fmt"
	"time"

	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/guild"
)

func registerCastleCommands() {
	DefaultCommandManager.Register(&GameCommand{
		Name:        "REGCASTLE",
		Permission:  PermAdmin,
		MinPerm:     8,
		MaxPerm:     10,
		Description: "Register a guild for the castle war: @REGCASTLE <guild name>",
		Handler:     cmdRegisterCastle,
	})

	DefaultCommandManager.Register(&GameCommand{
		Name:        "STARTCASTLE",
		Permission:  PermAdmin,
		MinPerm:     8,
		MaxPerm:     10,
		Description: "Force the castle war to start: @STARTCASTLE",
		Handler:     cmdStartCastle,
	})

	DefaultCommandManager.Register(&GameCommand{
		Name:        "STOPCASTLE",
		Permission:  PermAdmin,
		MinPerm:     8,
		MaxPerm:     10,
		Description: "Stop the castle war: @STOPCASTLE",
		Handler:     cmdStopCastle,
	})

	DefaultCommandManager.Register(&GameCommand{
		Name:        "CASTLEINFO",
		Permission:  PermNone,
		MinPerm:     0,
		MaxPerm:     10,
		Description: "Show castle owner, war state and tax: @CASTLEINFO",
		Handler:     cmdCastleInfo,
	})

	DefaultCommandManager.Register(&GameCommand{
		Name:        "CHANGESABUKLORD",
		Permission:  PermAdmin,
		MinPerm:     10,
		MaxPerm:     10,
		Description: "Change castle owner: @CHANGESABUKLORD <castle> <guild>",
		Handler:     cmdChangeSabukLord,
	})
}

func updateCastleMembers(oldGuild, newGuild *guild.TGuild) {
	apply := func(g *guild.TGuild, castleType byte) {
		if g == nil {
			return
		}
		for _, p := range actor.GetPlayerManager().GetAllPlayers() {
			if p == nil || p.GuildID != g.ID {
				continue
			}
			ct := castleType
			if g == newGuild && p.GuildRank == 1 {
				ct = 1
			}
			p.CastleType = ct
			if actor.SendUserCastle != nil {
				actor.SendUserCastle(p, ct)
			}
		}
	}
	apply(oldGuild, 0)
	apply(newGuild, 2)
}

func cmdChangeSabukLord(player *actor.Player, params []string) bool {
	if len(params) < 2 {
		player.SendMessage("用法: @CHANGESABUKLORD <城堡名> <公会名>")
		return false
	}
	castle := GetCastleByName(params[0])
	if castle == nil {
		player.SendMessage("城堡不存在: " + params[0])
		return false
	}
	g := guild.DefaultGuildManager.GetGuildByName(params[1])
	if g == nil {
		player.SendMessage("公会不存在: " + params[1])
		return false
	}
	old := castle.GetOwnerGuild()
	castle.SetOwner(g)
	updateCastleMembers(old, g)
	player.SendMessage(fmt.Sprintf("%s 会长已变更为 %s", castle.CastleName, g.Name))
	return true
}

func castleArgument(params []string) *TCastle {
	if len(params) > 0 {
		if c := GetCastleByName(params[0]); c != nil {
			return c
		}
	}
	return GetCastle(0)
}

func cmdRegisterCastle(player *actor.Player, params []string) bool {
	if len(params) < 2 {
		player.SendMessage("用法: @REGCASTLE <城堡名> <公会名>")
		return false
	}

	castle := GetCastleByName(params[0])
	if castle == nil {
		player.SendMessage("城堡不存在: " + params[0])
		return false
	}

	g := guild.DefaultGuildManager.GetGuildByName(params[1])
	if g == nil {
		player.SendMessage("公会不存在: " + params[1])
		return false
	}

	if !castle.RegisterAttack(g, time.Now()) {
		player.SendMessage("登记失败（攻城战进行中、已是拥有者或重复登记）")
		return false
	}

	player.SendMessage(fmt.Sprintf("%s 已登记进攻 %s", g.Name, castle.CastleName))
	return true
}

func cmdStartCastle(player *actor.Player, params []string) bool {
	castle := castleArgument(params)
	if castle == nil {
		player.SendMessage("没有可用的城堡")
		return false
	}

	castle.Mutex.Lock()
	castle.WarStartTime = time.Now()
	castle.WarEndTime = time.Now().Add(castle.WarDuration)
	castle.State = CASTLE_STATE_WAR
	castle.ShowOverMsg = false
	castle.Mutex.Unlock()

	castle.broadcast(fmt.Sprintf("[%s 攻城战已经开始]", castle.CastleName))
	player.SendMessage("攻城战已强制开始")
	return true
}

func cmdStopCastle(player *actor.Player, params []string) bool {
	castle := castleArgument(params)
	if castle == nil {
		player.SendMessage("没有可用的城堡")
		return false
	}

	castle.StopWar(time.Now())
	player.SendMessage("攻城战已结束")
	return true
}

func cmdCastleInfo(player *actor.Player, params []string) bool {
	castle := castleArgument(params)
	if castle == nil {
		player.SendMessage("没有可用的城堡")
		return false
	}

	castle.Mutex.RLock()
	defer castle.Mutex.RUnlock()

	owner := castle.GuildName
	if owner == "" {
		owner = "无"
	}

	state := "和平"
	switch castle.State {
	case CASTLE_STATE_WAR:
		state = "攻城中"
	case CASTLE_STATE_WAR_END:
		state = "攻城结束"
	case CASTLE_STATE_OPEN:
		state = "开放"
	}

	player.SendMessage(fmt.Sprintf("%s 拥有者:%s 状态:%s 税金:%d 攻城申请:%d 攻城公会:%d",
		castle.CastleName, owner, state, castle.Tax, len(castle.PendingAttacks), len(castle.AttackGuilds)))
	return true
}
