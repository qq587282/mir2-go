package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/game"
	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/guild"
	"github.com/mir2go/mir2/pkg/game/npc"
	"github.com/mir2go/mir2/pkg/network"
	"github.com/mir2go/mir2/pkg/protocol"
)

func initCastle() {
	game.DefaultCastleManager.Initialize()

	if err := game.DefaultCastleManager.LoadCastleConfigFile("envir/CastleConfig.txt"); err != nil {
		logger.Info("No CastleConfig.txt, using default castle settings", zap.Error(err))
	}
	if err := game.DefaultCastleManager.LoadAll("envir"); err != nil {
		logger.Warn("Failed to load castle data", zap.Error(err))
	}
	if _, err := os.Stat("Castle/0/SabukW.txt"); err == nil {
		if err := game.DefaultCastleManager.LoadSabukWall("Castle/0/SabukW.txt"); err != nil {
			logger.Warn("Failed to load SabukW.txt", zap.Error(err))
		} else {
			logger.Info("Castle SabukW config loaded")
		}
	}

	game.CastleBroadcast = broadcastSystemMessage

	for _, c := range game.DefaultCastleManager.GetAllCastles() {
		defense := game.EnsureCastleDefense(c)
		if defense != nil {
			defense.OnDoorChanged = onCastleDoorChanged
		}
		if err := defense.LoadFrom("envir"); err != nil {
			logger.Warn("Failed to load castle defense", zap.Error(err))
		}
		if spawned := defense.SpawnCastleDefenders(); spawned > 0 {
			logger.Info("Castle defenders spawned", zap.Int("count", spawned))
		}
		logger.Info("Castle initialized",
			zap.String("name", c.CastleName),
			zap.String("map", c.MapName),
			zap.String("owner", c.GuildName),
			zap.Int("walls", defense.WallCount()),
			zap.Int("guards", defense.GuardCount()),
			zap.Int("archers", defense.ArcherCount()),
		)
	}
}

// initCastleNPC 创建沙巴克总管 NPC。
func initCastleNPC() {
	castle := game.GetCastle(0)
	if castle == nil {
		return
	}

	x, y := 617, 282
	if castle.Palace != nil {
		x, y = castle.Palace.X, castle.Palace.Y+8
	}

	official := npc.NewNormNpc(castleOfficialNPCID, "沙巴克总管", castle.MapName, x, y)
	NpcMgr.AddNPC(official)

	logger.Info("Castle official NPC created", zap.Int("x", x), zap.Int("y", y))
}

const castleOfficialNPCID = 100

func sendCastleOfficialDialog(sess *network.GateSession, sd *SessionData) {
	player := sd.Player
	castle := game.GetCastle(0)

	owner := "无"
	castleName := "沙巴克城"
	if castle != nil {
		if castle.GuildName != "" {
			owner = castle.GuildName
		}
		if castle.CastleName != "" {
			castleName = castle.CastleName
		}
	}
	var text strings.Builder
	text.WriteString(fmt.Sprintf("%s 拥有者: %s。需要什么帮助?", castleName, owner))
	options := []string{"@攻城登记", "@收取税金", "@城门开关"}
	if castle != nil && castle.State == game.CASTLE_STATE_WAR {
		options = append(options, "@攻城状态")
	}
	for _, opt := range options {
		text.WriteString("<" + opt + "/" + opt + ">")
	}
	sendMerchantSay(sess, castleOfficialNPCID, "沙巴克总管", text.String())

	_ = player
}

// handleCastleOfficialSelect 处理沙巴克总管的对话选项。
func handleCastleOfficialSelect(sess *network.GateSession, sd *SessionData, sel string) bool {
	if sd == nil || sd.Player == nil {
		return false
	}

	player := sd.Player
	castle := game.GetCastle(0)
	if castle == nil {
		return false
	}

	switch {
	case strings.Contains(sel, "@攻城登记"):
		handleCastleRegister(sess, player, castle)
		return true
	case strings.Contains(sel, "@收取税金"):
		handleCastleWithdraw(sess, player, castle)
		return true
	case strings.Contains(sel, "@城门开关"):
		handleCastleDoorToggle(sess, player, castle)
		return true
	case strings.Contains(sel, "@攻城状态"):
		sendSystemMessage(sess, fmt.Sprintf("攻城状态: %s", castleStateText(castle.State)))
		return true
	}
	return false
}

func handleCastleRegister(sess *network.GateSession, player *actor.Player, castle *game.TCastle) {
	if player.GuildID == 0 {
		sendSystemMessage(sess, "只有行会成员才能登记攻城")
		return
	}
	if player.GuildRank != 1 {
		sendSystemMessage(sess, "只有行会会长才能登记攻城")
		return
	}

	g := guild.DefaultGuildManager.GetGuild(player.GuildID)
	if g == nil {
		sendSystemMessage(sess, "行会不存在")
		return
	}

	if !castle.RegisterAttack(g, time.Now()) {
		sendSystemMessage(sess, "登记失败（攻城进行中、已是拥有者或重复登记）")
		return
	}

	sendSystemMessage(sess, fmt.Sprintf("%s 已登记进攻 %s", g.Name, castle.CastleName))
}

func handleCastleWithdraw(sess *network.GateSession, player *actor.Player, castle *game.TCastle) {
	if !castle.IsOwnedGuild(player.GuildID) {
		sendSystemMessage(sess, "只有拥有者行会成员才能领取税金")
		return
	}

	tax := castle.GetTax()
	if tax <= 0 {
		sendSystemMessage(sess, "当前没有可领取的税金")
		return
	}

	if !castle.CollectTax(tax) {
		sendSystemMessage(sess, "领取失败")
		return
	}

	player.Gold += tax
	sendGoldChanged(sess, player.Gold)
	sendSystemMessage(sess, fmt.Sprintf("领取税金 %d", tax))
}

func handleCastleDoorToggle(sess *network.GateSession, player *actor.Player, castle *game.TCastle) {
	defense := game.GetCastleDefense(castle.CastleID)
	if defense == nil || defense.Door == nil {
		sendSystemMessage(sess, "城门不存在")
		return
	}

	if !defense.CanOpenDoor(player.GuildID) {
		sendSystemMessage(sess, "你没有权限操作城门")
		return
	}

	if defense.DoorOpen {
		defense.CloseDoor()
		sendSystemMessage(sess, "城门已关闭")
		return
	}

	defense.OpenDoor()
	sendSystemMessage(sess, "城门已打开")
}

func castleStateText(state game.CastleState) string {
	switch state {
	case game.CASTLE_STATE_WAR:
		return "攻城中"
	case game.CASTLE_STATE_WAR_END:
		return "攻城结束"
	case game.CASTLE_STATE_OPEN:
		return "开放"
	}
	return "未知"
}

func initCastleNPCOnStartup() {
	initCastleNPC()
}

// onCastleDoorChanged 把城门开关状态广播给地图内玩家。
func onCastleDoorChanged(castle *game.TCastle, open bool) {
	if castle == nil {
		return
	}

	defense := game.GetCastleDefense(castle.CastleID)
	if defense == nil || defense.Door == nil {
		return
	}

	ident := uint16(protocol.SM_OPENDOOR_OK)
	if !open {
		ident = protocol.SM_CLOSEDOOR
	}

	msg := &protocol.TDefaultMessage{
		Ident: ident,
		Param: uint16(defense.Door.X),
		Tag:   uint16(defense.Door.Y),
	}
	broadcastToMap(castle.MapName, defense.Door.X, defense.Door.Y, storeViewRange, msg.Pack())
}

func saveCastle() {
	if err := game.DefaultCastleManager.SaveAll("envir"); err != nil {
		logger.Warn("Failed to save castle data", zap.Error(err))
	}
	if err := game.SaveCastleDefenses("envir"); err != nil {
		logger.Warn("Failed to save castle defenses", zap.Error(err))
	}
}

// processCastle 推进攻城状态机，并检查王宫占宫条件。
func processCastle(now time.Time) {
	game.DefaultCastleManager.ProcessAll(now)

	for _, c := range game.DefaultCastleManager.GetAllCastles() {
		if c.State != game.CASTLE_STATE_WAR || c.Palace == nil {
			continue
		}

		palaceGuilds := palaceGuildIDs(c.Palace.MapName)
		for _, g := range c.AttackGuilds {
			if g == nil {
				continue
			}
			if !c.CanGetCastle(now, g.ID, palaceGuilds) {
				continue
			}
			if c.CaptureCastle(g, now) {
				logger.Info("Castle captured",
					zap.String("castle", c.CastleName),
					zap.String("guild", g.Name),
				)
			}
			break
		}
	}
}

// palaceGuildIDs 返回王宫地图内所有存活玩家所属的公会。
func palaceGuildIDs(mapName string) []int32 {
	if mapName == "" {
		return nil
	}

	m := getMap(mapName)
	if m == nil {
		return nil
	}

	seen := make(map[int32]bool)
	result := make([]int32, 0, 8)

	for _, obj := range m.GetPlayers() {
		player, ok := obj.(*actor.Player)
		if !ok || player == nil || !player.Alive {
			continue
		}
		if seen[player.GuildID] {
			continue
		}
		seen[player.GuildID] = true
		result = append(result, player.GuildID)
	}

	return result
}

// registerCastleAttack 登记攻城申请。
func registerCastleAttack(castle *game.TCastle, g *guild.TGuild) bool {
	if castle == nil || g == nil {
		return false
	}
	return castle.RegisterAttack(g, time.Now())
}

func broadcastSystemMessage(text string) {
	if text == "" {
		return
	}

	SessionsLock.RLock()
	defer SessionsLock.RUnlock()

	for _, sd := range Sessions {
		if sd == nil || sd.Session == nil {
			continue
		}
		sendSystemMessage(sd.Session, text)
	}
}
