package main

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/mir2go/mir2/pkg/game"
	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/item"
	gamemap "github.com/mir2go/mir2/pkg/game/map"
	"github.com/mir2go/mir2/pkg/game/skill"
	"github.com/mir2go/mir2/pkg/network"
	"github.com/mir2go/mir2/pkg/protocol"
)

const (
	// 武器修理时每点耐久消耗的最大耐久比例（对应 nRepairItemDecDura）。
	repairDecDura = 30
	// 单次修理可恢复的最大耐久。
	repairMaxDura = 5000
	// 祝福油相关概率（对应 nWeaponMake* 配置）。
	weaponUnlockRate = 20
	luckPoint1       = 1
	luckPoint2       = 3
	luckPoint3       = 7
	luckPoint2Rate   = 6
	luckPoint3Rate   = 10
)

// useItemTick 记录每个玩家上次使用物品的时间（毫秒）。
var useItemTick = map[int32]int64{}

// clientUseItems 对应 TPlayObject.ClientUseItems，处理 CM_EAT 的全部物品类型。
func clientUseItems(sess *network.GateSession, sd *SessionData, makeIndex int32, itemName string) {
	if sd == nil || sd.Player == nil {
		return
	}

	player := sd.Player

	if player.Store {
		sendSystemMessage(sess, "摆摊时不能使用物品!")
		return
	}

	if !player.Alive || player.HP <= 0 {
		sendMessage(sess, protocol.SM_EAT_FAIL, 0, 0, 0, 0)
		return
	}

	if cfg != nil && cfg.M2Server.UseItemSpeed > 0 {
		last := useItemTick[player.ID]
		now := time.Now().UnixMilli()
		if now-last < int64(cfg.M2Server.UseItemSpeed) {
			return
		}
		useItemTick[player.ID] = now
	}

	idx := -1
	for i, it := range player.BagItems {
		if it != nil && it.MakeIndex == makeIndex {
			idx = i
			break
		}
	}
	if idx < 0 {
		sendMessage(sess, protocol.SM_EAT_FAIL, 0, 0, 0, 0)
		return
	}

	ui := player.BagItems[idx]
	if ui == nil {
		sendMessage(sess, protocol.SM_EAT_FAIL, 0, 0, 0, 0)
		return
	}

	attr := item.GetItemByIndex(int(ui.Index))
	if attr == nil {
		sendMessage(sess, protocol.SM_EAT_FAIL, 0, 0, 0, 0)
		return
	}

	if itemName != "" && !strings.EqualFold(attr.Name, itemName) {
		sendMessage(sess, protocol.SM_EAT_FAIL, 0, 0, 0, 0)
		return
	}

	boEatOK := false
	boSendUpdate := false

	switch attr.StdMode {
	case 0, 1, 3:
		if eatItems(sess, player, attr, ui) {
			boEatOK = true
		}
	case 2:
		switch attr.Shape {
		case 1:
			boEatOK, boSendUpdate = useRepairWater(sess, player, ui)
		case 2:
			boEatOK, boSendUpdate = useRandomScroll(sess, player, ui)
		case 3:
			boEatOK, boSendUpdate = useChargeItem(sess, player, attr, ui)
		}
	case 4:
		if readBook(sess, player, attr) {
			boEatOK = true
		}
	case 7:
		if ui.Dura > 0 {
			ui.Dura = decDura(ui.Dura, 1000)
			boEatOK = true
		}
		if ui.Dura > 0 {
			boSendUpdate = true
			boEatOK = false
		}
	case 31:
		boEatOK, boSendUpdate = useUnpackItem(sess, player, attr, ui)
	case 49:
		boEatOK = useSpiritBall(sess, player, attr, ui)
	}

	if boEatOK {
		player.DelItem(makeIndex)
		player.WeightChanged()
		sendMessage(sess, protocol.SM_EAT_OK, 0, 0, 0, 0)
		return
	}

	if boSendUpdate {
		sendItemUpdate(sess, ui)
	}
	sendMessage(sess, protocol.SM_EAT_FAIL, 0, 0, 0, 0)
}

func decDura(dura, cost uint16) uint16 {
	if dura >= cost {
		return dura - cost
	}
	return 0
}

// eatItems 对应 TPlayObject.EatItems（StdMode 0/1/3）。
func eatItems(sess *network.GateSession, player *actor.Player, attr *item.ItemAttr, ui *actor.TItem) bool {
	if attr.NeedLevel > 0 && player.Level < attr.NeedLevel {
		sendSystemMessage(sess, "等级不足，不能使用该物品!")
		return false
	}

	switch attr.StdMode {
	case 0:
		switch attr.Shape {
		case 1:
			player.AddHP(attr.AC)
			player.AddMP(attr.MAC)
			return true
		case 2:
			return true
		default:
			if attr.AC > 0 {
				player.IncHealth += attr.AC
			}
			if attr.MAC > 0 {
				player.IncSpell += attr.MAC
			}
			if attr.AC <= 0 && attr.MAC <= 0 {
				player.AddHP(attr.HP)
				player.AddMP(attr.MP)
			}
			return true
		}
	case 1:
		player.HungerStatus += int32(attr.DuraMax) / 10
		if player.HungerStatus > 5000 {
			player.HungerStatus = 5000
		}
		return true
	case 3:
		if attr.Shape == 12 {
			return applyBuffPotion(sess, player, attr)
		}
		return eatUseItems(sess, player, attr.Shape)
	}
	return false
}

// applyBuffPotion 处理 StdMode 3 Shape 12 的时效增益药。
func applyBuffPotion(sess *network.GateSession, player *actor.Player, attr *item.ItemAttr) bool {
	seconds := int(uint16(attr.MAC >> 16))
	if seconds <= 0 {
		return false
	}

	applied := false
	if v := uint16(attr.DC & 0xFFFF); v > 0 {
		player.MakeStatus(actor.StatusRageDamageUp, v, seconds)
		applied = true
	}
	if v := uint16(attr.MC & 0xFFFF); v > 0 {
		player.MakeStatus(actor.StatusMagicBoosterUp, v, seconds)
		applied = true
	}
	if v := uint16(attr.AC & 0xFFFF); v > 0 {
		player.MakeStatus(actor.StatusDefenceUp, v, seconds)
		applied = true
	}
	if v := uint16(attr.MAC & 0xFFFF); v > 0 {
		player.MakeStatus(actor.StatusMagDefenceUp, v, seconds)
		applied = true
	}
	if !applied {
		return false
	}

	player.RecalculateAbility()
	sendAbility(sess, player)
	sendSystemMessage(sess, fmt.Sprintf("药品效果持续 %d 秒", seconds))
	return true
}

// eatUseItems 对应 TPlayObject.EatUseItems（StdMode 3 的形状分支）。
func eatUseItems(sess *network.GateSession, player *actor.Player, shape byte) bool {
	switch shape {
	case 1:
		broadcastMessage(player, protocol.RM_SPACEMOVE_FIRE, 0, 0, 0, player.ID)
		return spaceMovePlayer(sess, player, homeMapName(), 0, 0, true)
	case 2:
		broadcastMessage(player, protocol.RM_SPACEMOVE_FIRE, 0, 0, 0, player.ID)
		return spaceMovePlayer(sess, player, player.MapName, 0, 0, true)
	case 3:
		broadcastMessage(player, protocol.RM_SPACEMOVE_FIRE, 0, 0, 0, player.ID)
		if player.PKPoint < 200 {
			return spaceMovePlayer(sess, player, homeMapName(), 0, 0, true)
		}
		return spaceMovePlayer(sess, player, redHomeMapName(), redHomeX(), redHomeY(), false)
	case 4:
		return weaponMakeLuck(sess, player)
	case 5:
		return castleHomeMove(sess, player)
	case 9:
		return repairWeapon(sess, player)
	case 10:
		return superRepairWeapon(sess, player)
	}
	return false
}

// useRepairWater 处理 StdMode 2 Shape 1（修复神水）。
func useRepairWater(sess *network.GateSession, player *actor.Player, ui *actor.TItem) (bool, bool) {
	if ui.Dura == 0 {
		return false, false
	}

	ui.Dura = decDura(ui.Dura, 100)
	repairAllItem(player)

	if ui.Dura > 0 {
		return true, true
	}
	return true, false
}

// useRandomScroll 处理 StdMode 2 Shape 2（随机传送石）。
func useRandomScroll(sess *network.GateSession, player *actor.Player, ui *actor.TItem) (bool, bool) {
	if ui.Dura == 0 {
		return false, false
	}

	ui.Dura = decDura(ui.Dura, 1000)
	broadcastMessage(player, protocol.RM_SPACEMOVE_FIRE, 0, 0, 0, player.ID)
	ok := spaceMovePlayer(sess, player, player.MapName, 0, 0, true)
	if ui.Dura > 0 {
		return ok, true
	}
	return ok, false
}

// useChargeItem 处理 StdMode 2 Shape 3（按次数使用的物品）。
func useChargeItem(sess *network.GateSession, player *actor.Player, attr *item.ItemAttr, ui *actor.TItem) (bool, bool) {
	if ui.Dura == 0 {
		return false, false
	}

	ui.Dura = decDura(ui.Dura, 1000)
	runQFunction(player, fmt.Sprintf("@StdModeFunc%d", attr.AniCount))
	if ui.Dura > 0 {
		return true, true
	}
	return true, false
}

// useUnpackItem 处理 StdMode 31（解包物品 / 宝箱）。
func useUnpackItem(sess *network.GateSession, player *actor.Player, attr *item.ItemAttr, ui *actor.TItem) (bool, bool) {
	if attr.AniCount == 0 {
		if attr.Shape >= 13 && attr.Shape <= 16 {
			boxType := attr.Shape - 12
			if !player.OpenBox(boxType) {
				return false, false
			}
			msg := &protocol.TDefaultMessage{
				Ident: protocol.SM_SHOWITEMBOX,
				Param: uint16(boxType),
			}
			sess.Send(network.EncodePacket(msg.Pack()))
			return true, false
		}

		if unbindItemName(attr.Shape) == "" {
			return false, false
		}
		return giveUnbindItems(sess, player, attr.Shape) > 0, false
	}

	switch attr.Shape {
	case 0:
		return runQFunction(player, fmt.Sprintf("@StdModeFunc%d", attr.AniCount)), false
	case 1:
		player.RememberItemIndex = ui.MakeIndex
		player.RememberItemName = attr.Name
		return runQFunction(player, fmt.Sprintf("@StdModeFunc%d", attr.AniCount)), false
	}
	return false, false
}

// useSpiritBall 处理 StdMode 49（聚灵珠）。
func useSpiritBall(sess *network.GateSession, player *actor.Player, attr *item.ItemAttr, ui *actor.TItem) bool {
	if ui.Dura < ui.DuraMax {
		return false
	}

	if attr.AniCount == 1 {
		if player.Gold < attr.Need {
			sendSystemMessage(sess, "金币不足!")
			return false
		}
		player.Gold -= attr.Need
		player.AddExp(int64(ui.DuraMax) * 10000)
		sendGoldChanged(sess, player.Gold)
		return true
	}
	return false
}

// readBook 对应 TPlayObject.ReadBook（StdMode 4 技能书）。
func readBook(sess *network.GateSession, player *actor.Player, attr *item.ItemAttr) bool {
	magic := skill.DefaultMagicManager.FindByName(attr.Name)
	if magic == nil {
		return false
	}
	if skill.HasMagic(player, magic.MagicID) {
		return false
	}
	if magic.Description != "" && magic.Description != "Both" {
		return false
	}
	if magic.Job != 99 && magic.Job != uint8(player.Job) {
		return false
	}
	if player.Level < int32(magic.TrainLevel[0]) {
		return false
	}

	userMagic := &protocol.THumMagic{MagIdx: magic.MagicID, Level: 0, Key: 0}
	if !player.AddMagic(userMagic) {
		return false
	}

	clientMagic := &protocol.TClientMagic{
		Key:      userMagic.Key,
		Level:    userMagic.Level,
		CurTrain: userMagic.TranPoint,
		Def:      toProtocolMagic(magic),
	}
	msg := &protocol.TDefaultMessage{Ident: protocol.SM_ADDMAGIC, Series: 1}
	data := append(msg.Pack(), []byte(protocol.EncodeBuffer(clientMagic.Pack()))...)
	sess.Send(network.EncodePacket(data))

	player.RecalculateAbility()
	sendAbility(sess, player)
	return true
}

// repairAllItem 对应 TPlayObject.RepairAllItem（修复神水）。
func repairAllItem(player *actor.Player) {
	for i := range player.UseItems {
		it := &player.UseItems[i]
		if it.MakeIndex == 0 || it.Dura >= it.DuraMax {
			continue
		}
		if attr := item.GetItemByIndex(int(it.Index)); attr != nil && attr.StdMode == 43 {
			continue
		}
		it.Dura = it.DuraMax
		notifyDuraChange(player, i, it.Dura, it.DuraMax)
	}
}

func notifyDuraChange(player *actor.Player, slot int, dura, duraMax uint16) {
	sess := findSession(player)
	if sess == nil {
		return
	}
	msg := &protocol.TDefaultMessage{
		Ident:  protocol.SM_DURACHANGE,
		Param:  uint16(slot),
		Recog:  int32(dura),
		Tag:    duraMax,
		Series: 0,
	}
	sess.Send(network.EncodePacket(msg.Pack()))
}

// weaponMakeLuck 对应 TPlayObject.WeaptonMakeLuck（祝福油）。
func weaponMakeLuck(sess *network.GateSession, player *actor.Player) bool {
	weapon := &player.UseItems[protocol.U_WEAPON]
	if weapon.MakeIndex == 0 {
		return false
	}

	attr := item.GetItemByIndex(int(weapon.Index))
	if attr == nil {
		return false
	}

	randMax := int(absInt32(attr.DC>>16-attr.DC&0xFFFF)) / 5
	if randInt(weaponUnlockRate) == 1 {
		player.MakeWeaponUnlock()
		player.RecalculateAbility()
		sendAbility(sess, player)
		sendSubAbility(sess, player)
		return true
	}

	boLuck := false
	switch {
	case weapon.Value[4] > 0:
		weapon.Value[4]--
		boLuck = true
	case weapon.Value[3] < luckPoint1:
		weapon.Value[3]++
		boLuck = true
	case weapon.Value[3] < luckPoint2 && randInt(luckPoint2Rate) == 1:
		weapon.Value[3]++
		boLuck = true
	case weapon.Value[3] < luckPoint3 && randInt(randMax+luckPoint3Rate) == 1:
		weapon.Value[3]++
		boLuck = true
	}

	player.RecalculateAbility()
	sendAbility(sess, player)
	sendSubAbility(sess, player)

	if boLuck {
		sendSystemMessage(sess, "武器 Luck 值提升!")
	} else {
		sendSystemMessage(sess, "祝福油使用无效!")
	}
	return true
}

// repairWeapon 对应 TPlayObject.RepairWeapon（修复油）。
func repairWeapon(sess *network.GateSession, player *actor.Player) bool {
	weapon := &player.UseItems[protocol.U_WEAPON]
	if weapon.MakeIndex == 0 || weapon.DuraMax <= weapon.Dura {
		return false
	}

	weapon.DuraMax -= (weapon.DuraMax - weapon.Dura) / repairDecDura
	if dura := minInt(repairMaxDura, int(weapon.DuraMax-weapon.Dura)); dura > 0 {
		weapon.Dura += uint16(dura)
		notifyDuraChange(player, protocol.U_WEAPON, weapon.Dura, weapon.DuraMax)
		sendSystemMessage(sess, "武器修理成功!")
		return true
	}
	return false
}

// superRepairWeapon 对应 TPlayObject.SuperRepairWeapon（超级修复油）。
func superRepairWeapon(sess *network.GateSession, player *actor.Player) bool {
	weapon := &player.UseItems[protocol.U_WEAPON]
	if weapon.MakeIndex == 0 {
		return false
	}

	weapon.Dura = weapon.DuraMax
	notifyDuraChange(player, protocol.U_WEAPON, weapon.Dura, weapon.DuraMax)
	sendSystemMessage(sess, "武器修理成功!")
	return true
}

// castleHomeMove 处理行会回城卷（StdMode 3 Shape 5）。
func castleHomeMove(sess *network.GateSession, player *actor.Player) bool {
	if player.GuildID == 0 {
		return false
	}

	castle := getCastleByGuild(player.GuildID)
	if castle == nil {
		sendSystemMessage(sess, "无效的回城卷!")
		return false
	}

	return spaceMovePlayer(sess, player, castle.HomeMap, castle.HomeX, castle.HomeY, false)
}

// getCastleByGuild 返回玩家所在行会拥有的城堡。
func getCastleByGuild(guildID int32) *game.TCastle {
	if guildID == 0 {
		return nil
	}

	manager := game.GetCastleManager()
	if manager == nil {
		return nil
	}

	manager.Mutex.RLock()
	defer manager.Mutex.RUnlock()

	for _, castle := range manager.Castles {
		if castle == nil || castle.Guild == nil {
			continue
		}
		if castle.Guild.ID == guildID {
			return castle
		}
	}
	return nil
}

// spaceMovePlayer 把玩家移动到指定地图（random 为 true 时随机选点）。
func spaceMovePlayer(sess *network.GateSession, player *actor.Player, mapName string, x, y int, random bool) bool {
	if player == nil {
		return false
	}
	if mapName == "" {
		mapName = player.MapName
	}

	m := MapMgr.GetMap(mapName)
	if m == nil {
		return false
	}

	if random || !m.CanWalk(x, y) {
		nx, ny, ok := randomWalkPoint(m)
		if !ok {
			return false
		}
		x, y = nx, ny
	}

	oldMapName, oldX, oldY := player.MapName, player.X, player.Y
	if oldMap := MapMgr.GetMap(oldMapName); oldMap != nil {
		oldMap.DelPlayer(player.ID)
	}

	player.MapName = mapName
	player.SetX(x)
	player.SetY(y)
	m.AddPlayer(player)

	disappear := &protocol.TDefaultMessage{Ident: protocol.SM_DISAPPEAR, Recog: player.ID}
	broadcastToMap(oldMapName, oldX, oldY, actorViewRange, disappear.Pack())
	broadcastToMap(mapName, x, y, actorViewRange, buildPlayerAppearPacket(player))
	broadcastToMap(mapName, x, y, actorViewRange, buildUserNamePacket(player.ID, player.Name, 0))

	if sess != nil {
		darkness := uint16(0)
		if m.DARK {
			darkness = 1
		}
		msg := &protocol.TDefaultMessage{
			Recog:  player.ID,
			Ident:  protocol.SM_CHANGEMAP,
			Param:  uint16(x),
			Tag:    uint16(y),
			Series: darkness,
		}
		data := append(msg.Pack(), encodeTextBody(mapName)...)
		sess.Send(network.EncodePacket(data))
		sendMapObjects(sess, player)
		sendHealth(sess, player)
	}
	return true
}

// randomWalkPoint 在地图上随机找一个可行走坐标。
func randomWalkPoint(m *gamemap.GameMap) (int, int, bool) {
	if m == nil || m.Width <= 0 || m.Height <= 0 {
		return 0, 0, false
	}

	for i := 0; i < 200; i++ {
		x := rand.Intn(m.Width)
		y := rand.Intn(m.Height)
		if m.CanWalk(x, y) {
			return x, y, true
		}
	}
	return 0, 0, false
}

// processPlayerRecover 每秒推进疗伤/魔法恢复（对应 m_nIncHealth/m_nIncSpell）。
func processPlayerRecover() {
	for _, player := range allPlayers() {
		if player == nil || !player.Alive {
			continue
		}

		if player.IncHealth > 0 && player.HP < player.MaxHP {
			player.AddHP(player.IncHealth)
			if player.HP >= player.MaxHP {
				player.IncHealth = 0
			}
		}
		if player.IncSpell > 0 && player.MP < player.MaxMP {
			player.AddMP(player.IncSpell)
			if player.MP >= player.MaxMP {
				player.IncSpell = 0
			}
		}
	}
}

func homeMapName() string {
	if cfg != nil && cfg.M2Server.HomeMap != "" {
		return cfg.M2Server.HomeMap
	}
	return "0"
}

func redHomeMapName() string {
	if cfg != nil && cfg.M2Server.RedHomeMap != "" {
		return cfg.M2Server.RedHomeMap
	}
	return "3"
}

func redHomeX() int {
	if cfg != nil && cfg.M2Server.RedHomeX != 0 {
		return cfg.M2Server.RedHomeX
	}
	return 300
}

func redHomeY() int {
	if cfg != nil && cfg.M2Server.RedHomeY != 0 {
		return cfg.M2Server.RedHomeY
	}
	return 300
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func absInt32(v int32) int32 {
	if v < 0 {
		return -v
	}
	return v
}

func randInt(n int) int {
	if n <= 0 {
		return 0
	}
	return rand.Intn(n)
}
