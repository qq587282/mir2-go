package main

import (
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/game"
	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/duel"
	"github.com/mir2go/mir2/pkg/game/item"
	"github.com/mir2go/mir2/pkg/network"
	"github.com/mir2go/mir2/pkg/protocol"
	npcscript "github.com/mir2go/mir2/pkg/script"
)

const (
	duelTryInterval = 3 * time.Second
	duelOKInterval  = 3 * time.Second
)

var duelEngine *duel.Engine

func initDuelEngine() {
	duelEngine = duel.NewEngine("Duel_DuelOff")
	if err := duelEngine.Load(); err != nil {
		logger.Warn("Failed to load duel data", zap.Error(err))
	}
	initDuelScriptHooks()
}

func initDuelScriptHooks() {
	npcscript.ResolveDuelMapFunc = resolveDuelMapFor
	npcscript.ClearDuelMapFunc = clearDuelMapFor
	npcscript.ClaimDuelItemsFunc = claimDuelItemsFor
	npcscript.SendUpdateChangeItemFunc = sendUpdateChangeItemFor
	npcscript.SendChangeItemFailFunc = sendChangeItemFailFor
	npcscript.SendPlayDiceFunc = sendPlayDiceFor
	npcscript.SendUseItemsFunc = sendUseItemsFor
	npcscript.SendDelItemFunc = sendDelItemFor
	npcscript.ExecuteGMCommandFunc = executeGMCommandFor
}

func sendPlayDiceFor(player *actor.Player, npcID int32, count int, dice [10]byte, label string) {
	sess := findSession(player)
	if sess == nil {
		return
	}
	wl := &protocol.TMessageBodyWL{
		LParam1: int32(uint32(dice[0]) | uint32(dice[1])<<8 | uint32(dice[2])<<16 | uint32(dice[3])<<24),
		LParam2: int32(uint32(dice[4]) | uint32(dice[5])<<8 | uint32(dice[6])<<16 | uint32(dice[7])<<24),
		LTag1:   int32(uint32(dice[8]) | uint32(dice[9])<<8),
	}
	msg := &protocol.TDefaultMessage{
		Recog: npcID,
		Ident: protocol.SM_PLAYDICE,
		Param: uint16(count),
	}
	data := append(msg.Pack(), []byte(protocol.EncodeBuffer(wl.Pack()))...)
	data = append(data, encodeTextBody(label)...)
	sess.Send(network.EncodePacket(data))
}

func sendUseItemsFor(player *actor.Player) {
	if sess := findSession(player); sess != nil {
		sendUseItems(sess, player)
	}
}

func sendDelItemFor(player *actor.Player, bagItem *actor.TItem) {
	if sess := findSession(player); sess != nil {
		sendDelItem(sess, bagItem)
	}
}

func executeGMCommandFor(player *actor.Player, cmd string) bool {
	if player == nil || cmd == "" {
		return false
	}
	oldPermission := player.Permission
	player.Permission = 10
	defer func() { player.Permission = oldPermission }()
	return game.DefaultCommandManager.Execute(player, cmd)
}

func saveDuelData() {
	if duelEngine == nil {
		return
	}
	if err := duelEngine.Save(); err != nil {
		logger.Warn("Failed to save duel data", zap.Error(err))
	}
}

func getDuelEngine() *duel.Engine {
	if duelEngine == nil {
		initDuelEngine()
	}
	return duelEngine
}

func canDuel(player *actor.Player) bool {
	if player == nil || !player.Alive || player.Dueling || player.StartDuel || player.TradeInfo != nil {
		return false
	}
	return time.Since(player.DuelLastTick) >= duelTryInterval
}

func openDuelDlg(player, partner *actor.Player) {
	player.Dueling = true
	player.DuelCreat = partner
	player.DuelGold = 0
	player.DuelOK = false
	player.DuelItemList = make([]*actor.TItem, 0, duel.MaxDuelItems)
	player.DuelLastTick = time.Now()

	sendDuelMenuMessage(player, partner.Name)
}

func sendDuelMenuMessage(player *actor.Player, partnerName string) {
	if player == nil {
		return
	}
	if sess := findSession(player); sess != nil {
		sendPacket(sess, protocol.SM_DUELMENU, encodeTextBody(partnerName))
	}
}

func handleDuelTry(sess *network.GateSession, sd *SessionData, body []byte) {
	if sd == nil || sd.Player == nil {
		return
	}

	player := sd.Player
	targetName := strings.TrimSpace(decodeClientText(body))
	target := resolvePosePlayer(player, targetName)

	if target == nil || target == player {
		sendMessage(sess, protocol.SM_DUELTRY_FAIL, 0, 0, 0, 0)
		return
	}

	if !canDuel(player) {
		sendMessage(sess, protocol.SM_DUELTRY_FAIL, 0, 0, 0, 0)
		return
	}

	if !target.Alive || target.MapName != player.MapName {
		sendMessage(sess, protocol.SM_DUELTRY_FAIL, 0, 0, 0, 0)
		return
	}

	if m := getMap(player.MapName); m != nil && m.Flag.SAFE {
		sendSystemMessage(sess, "安全区不能决斗")
		return
	}

	if target.DuelCreat != player {
		if !canDuel(target) {
			sendSystemMessage(sess, "对方当前无法决斗")
			return
		}
		if getDuelEngine().Find(player.Name, target.Name) != nil {
			startDuel(player, target)
			return
		}

		player.StartDuelCreat = player
		target.StartDuelCreat = player
		player.DuelLastTick = time.Now()
		target.DuelLastTick = time.Now()

		openDuelDlg(player, target)
		openDuelDlg(target, player)

		sendSystemMessage(sess, target.Name+" 接受了决斗请求")
		sendSystemMessageToPlayer(target, player.Name+" 向你发出了决斗请求")

		logger.Info("Duel requested",
			zap.String("from", player.Name),
			zap.String("to", target.Name),
		)
		return
	}

	startDuel(player, target)
}

// startDuel 在双方已确认后开启决斗，实际传送由脚本 @GotoDuelMap 处理。
func startDuel(player, target *actor.Player) {
	player.DuelCreat = target
	target.DuelCreat = player
	player.StartDuel = true
	target.StartDuel = true
	player.Dueling = true
	target.Dueling = true
	player.DuelLastTick = time.Now()
	target.DuelLastTick = time.Now()
}

func handleDuelAddItem(sess *network.GateSession, sd *SessionData, makeIndex int32, body []byte) {
	if sd == nil || sd.Player == nil {
		return
	}

	player := sd.Player
	itemName := strings.TrimSpace(decodeClientText(body))

	if player.DuelCreat == nil || !player.Dueling || player.DuelOK {
		sendMessage(sess, protocol.SM_DUELADDITEM_FAIL, 0, 0, 0, 0)
		return
	}

	if len(player.DuelItemList) >= duel.MaxDuelItems {
		sendMessage(sess, protocol.SM_DUELADDITEM_FAIL, 0, 0, 0, 0)
		return
	}

	bagIdx := -1
	var bagItem *actor.TItem
	for i, it := range player.BagItems {
		if it == nil || it.MakeIndex != makeIndex {
			continue
		}
		attr := item.GetItemByIndex(int(it.Index))
		if attr == nil {
			continue
		}
		if itemName != "" && !strings.EqualFold(attr.Name, itemName) {
			continue
		}
		bagIdx = i
		bagItem = it
		break
	}

	if bagIdx < 0 || bagItem == nil {
		sendMessage(sess, protocol.SM_DUELADDITEM_FAIL, 0, 0, 0, 0)
		return
	}

	player.BagItems = append(player.BagItems[:bagIdx], player.BagItems[bagIdx+1:]...)
	player.DuelItemList = append(player.DuelItemList, bagItem)

	sendMessage(sess, protocol.SM_DUELADDITEM_OK, 0, 0, 0, 0)
	sendDuelItemToPartner(player, protocol.SM_DUELREMOTEADDITEM, bagItem)
}

func sendDuelItemToPartner(player *actor.Player, ident uint16, bagItem *actor.TItem) {
	if player.DuelCreat == nil || bagItem == nil {
		return
	}

	sess := findSession(player.DuelCreat)
	if sess == nil {
		return
	}

	attr := item.GetItemByIndex(int(bagItem.Index))
	if attr == nil {
		return
	}

	std := itemAttrToStdItemWith(attr, bagItem)

	clientItem := protocol.NewClientItem(std, bagItem.MakeIndex, bagItem.Dura, bagItem.DuraMax)

	msg := &protocol.TDefaultMessage{
		Ident:  ident,
		Recog:  player.ID,
		Series: 1,
	}
	data := msg.Pack()
	data = append(data, []byte(protocol.EncodeBuffer(clientItem.Pack()))...)
	sess.Send(network.EncodePacket(data))
}

func handleDuelDelItem(sess *network.GateSession, sd *SessionData, makeIndex int32, body []byte) {
	if sd == nil || sd.Player == nil {
		return
	}

	player := sd.Player
	itemName := strings.TrimSpace(decodeClientText(body))

	if player.DuelCreat == nil || !player.Dueling || player.DuelCreat.DuelOK {
		sendMessage(sess, protocol.SM_DUELDELITEM_FAIL, 0, 0, 0, 0)
		return
	}

	idx := -1
	for i, it := range player.DuelItemList {
		if it == nil || it.MakeIndex != makeIndex {
			continue
		}
		if itemName != "" {
			attr := item.GetItemByIndex(int(it.Index))
			if attr == nil || !strings.EqualFold(attr.Name, itemName) {
				continue
			}
		}
		idx = i
		break
	}

	if idx < 0 {
		sendMessage(sess, protocol.SM_DUELDELITEM_FAIL, 0, 0, 0, 0)
		return
	}

	duelItem := player.DuelItemList[idx]
	player.DuelItemList = append(player.DuelItemList[:idx], player.DuelItemList[idx+1:]...)
	player.AddItem(duelItem)

	sendMessage(sess, protocol.SM_DUELDELITEM_OK, 0, 0, 0, 0)
	sendDuelItemToPartner(player, protocol.SM_DUELREMOTEDELITEM, duelItem)
}

func handleDuelChgGold(sess *network.GateSession, sd *SessionData, gold int32) {
	if sd == nil || sd.Player == nil {
		return
	}

	player := sd.Player

	if player.DuelCreat == nil || !player.Dueling {
		return
	}

	if gold < 0 {
		sendMessage(sess, protocol.SM_DUELCHGGOLD_FAIL,
			uint16(player.Gold&0xFFFF), uint16((player.Gold>>16)&0xFFFF), 0, player.DuelGold)
		return
	}

	if player.DuelCreat.DuelOK || player.Gold+player.DuelGold < gold {
		sendMessage(sess, protocol.SM_DUELCHGGOLD_FAIL,
			uint16(player.Gold&0xFFFF), uint16((player.Gold>>16)&0xFFFF), 0, player.DuelGold)
		return
	}

	player.Gold = player.Gold + player.DuelGold - gold
	player.DuelGold = gold

	sendMessage(sess, protocol.SM_DUELCHGGOLD_OK,
		uint16(player.Gold&0xFFFF), uint16((player.Gold>>16)&0xFFFF), 0, player.DuelGold)

	if partnerSess := findSession(player.DuelCreat); partnerSess != nil {
		sendMessage(partnerSess, protocol.SM_DUELREMOTECHGGOLD, 0, 0, 0, player.DuelGold)
	}
}

func handleDuelEnd(sess *network.GateSession, sd *SessionData) {
	if sd == nil || sd.Player == nil {
		return
	}

	player := sd.Player
	player.DuelOK = true

	partner := player.DuelCreat
	if partner == nil {
		return
	}

	if !partner.DuelOK {
		sendSystemMessage(sess, "你已经确认决斗，等待对方确认")
		sendSystemMessageToPlayer(partner, player.Name+" 已经确认决斗")
		return
	}

	if time.Since(player.DuelLastTick) < duelOKInterval || time.Since(partner.DuelLastTick) < duelOKInterval {
		sendSystemMessage(sess, "确认决斗过快，请稍后重试")
		cancelDuel(player)
		return
	}

	owner, rival := player, partner
	if player.StartDuelCreat == partner {
		owner, rival = partner, player
	}

	if MapMgr == nil || MapMgr.GetDuelMap() == nil {
		msg := "No Map available, please wait and try again."
		sendSystemMessage(sess, msg)
		sendSystemMessageToPlayer(partner, msg)
		cancelDuel(player)
		return
	}

	engine := getDuelEngine()
	if !engine.Add(owner.Name, rival.Name, owner.DuelGold, rival.DuelGold) {
		cancelDuel(player)
		return
	}

	for _, it := range owner.DuelItemList {
		engine.AddItem(owner.Name, rival.Name, actor.ToUserItem(it))
	}
	for _, it := range rival.DuelItemList {
		engine.AddItem(owner.Name, rival.Name, actor.ToUserItem(it))
	}

	resetDuelState(player)
	resetDuelState(partner)

	player.DuelCreat = partner
	partner.DuelCreat = player
	player.StartDuel = true
	partner.StartDuel = true
	player.DuelLastTick = time.Now()
	partner.DuelLastTick = time.Now()

	_, _ = resolveDuelMapFor(player)

	sendMessage(sess, protocol.SM_DUELSUCCESS, 0, 0, 0, 0)
	if partnerSess := findSession(partner); partnerSess != nil {
		sendMessage(partnerSess, protocol.SM_DUELSUCCESS, 0, 0, 0, 0)
	}

	sendSystemMessage(sess, "决斗开始")
	sendSystemMessageToPlayer(partner, "决斗开始")

	triggerDuelMap(player)
	triggerDuelMap(partner)

	logger.Info("Duel started",
		zap.String("owner", owner.Name),
		zap.String("rival", rival.Name),
	)
}

func triggerDuelMap(player *actor.Player) {
	if player == nil {
		return
	}
	runTrigger(player, "@GotoDuelMap")
}

func playerHomeTarget() (string, int, int) {
	mapName, x, y := "0", 300, 500
	if cfg != nil {
		if cfg.M2Server.HomeMap != "" {
			mapName = cfg.M2Server.HomeMap
		}
		if cfg.M2Server.HomeX > 0 {
			x = cfg.M2Server.HomeX
		}
		if cfg.M2Server.HomeY > 0 {
			y = cfg.M2Server.HomeY
		}
	}
	return mapName, x, y
}

func resolveDuelMapFor(player *actor.Player) (string, bool) {
	if player == nil {
		return "", false
	}
	if player.DuelMapName != "" {
		if m := getMap(player.DuelMapName); m != nil && m.Flag.DUEL && m.Dueling {
			if partner := player.DuelCreat; partner != nil && partner.DuelMapName == "" {
				partner.DuelMapName = m.MapName
			}
			return m.MapName, true
		}
	}
	if m := getMap(player.MapName); m != nil && m.Flag.DUEL && m.Dueling {
		player.DuelMapName = m.MapName
		return m.MapName, true
	}
	if partner := player.DuelCreat; partner != nil {
		if partner.DuelMapName != "" {
			if m := getMap(partner.DuelMapName); m != nil && m.Flag.DUEL && m.Dueling {
				player.DuelMapName = m.MapName
				return m.MapName, true
			}
		}
		if m := getMap(partner.MapName); m != nil && m.Flag.DUEL && m.Dueling {
			player.DuelMapName = m.MapName
			return m.MapName, true
		}
	}
	if MapMgr == nil {
		return "", false
	}
	m := MapMgr.GetDuelMap()
	if m == nil {
		return "", false
	}
	m.Dueling = true
	m.DuelTick = time.Now()
	player.DuelMapName = m.MapName
	if partner := player.DuelCreat; partner != nil {
		partner.DuelMapName = m.MapName
	}
	return m.MapName, true
}

func clearDuelMapFor(player *actor.Player, mapName string) {
	m := getMap(mapName)
	if m == nil || !m.Flag.DUEL || !m.Dueling {
		return
	}
	m.Dueling = false
	m.DuelTick = time.Now()

	for _, obj := range m.GetPlayers() {
		p, ok := obj.(*actor.Player)
		if !ok || p == nil {
			continue
		}
		p.StartDuel = false
		p.DuelMapName = ""
		sess := findSession(p)
		if sess == nil {
			continue
		}
		if p.PKPoint/100 >= 2 {
			spaceMovePlayer(sess, p, redHomeMapName(), redHomeX(), redHomeY(), false)
			continue
		}
		hm, hx, hy := playerHomeTarget()
		spaceMovePlayer(sess, p, hm, hx, hy, false)
	}
}

func claimDuelItemsFor(player *actor.Player) bool {
	if player == nil {
		return false
	}
	items, gold, ok := getDuelEngine().Settle(player.Name)
	if !ok {
		return false
	}

	if gold > 0 {
		player.Gold += gold
		if sess := findSession(player); sess != nil {
			sendGoldChanged(sess, player.Gold)
		}
	}

	sess := findSession(player)
	for _, it := range items {
		actorItem := actor.ToActorItem(it)
		if actorItem == nil {
			continue
		}
		if !player.AddItem(actorItem) {
			drop := &item.ItemDrop{
				Item:    it,
				MapName: player.MapName,
				X:       player.X,
				Y:       player.Y,
				OwnerID: player.ID,
				CanPick: true,
			}
			item.DefaultItemManager.AddItem(drop)
			actor.BroadcastItemShow(drop)
			continue
		}
		if sess != nil {
			sendItemUpdate(sess, actorItem)
		}
	}
	saveDuelData()

	if sess != nil {
		sendBagItems(sess, player)
		sendSystemMessage(sess, "决斗胜利，获得押金与赌注物品")
	}
	return true
}

func sendUpdateChangeItemFor(player *actor.Player, bagItem *actor.TItem) {
	sess := findSession(player)
	if sess == nil || bagItem == nil {
		return
	}
	data := clientItemBody(bagItem)
	if data == nil {
		return
	}
	sendPacketWithSeries(sess, protocol.SM_SENDCHANGEITEM_OK, 0, 0, 1, data)
}

func sendChangeItemFailFor(player *actor.Player) {
	if sess := findSession(player); sess != nil {
		sendMessage(sess, protocol.SM_SENDCHANGEITEM_FAIL, 0, 0, 0, 0)
	}
}

func handleDuelCancel(sess *network.GateSession, sd *SessionData) {
	if sd == nil || sd.Player == nil {
		return
	}
	cancelDuel(sd.Player)
}

func cancelDuel(player *actor.Player) {
	if player == nil {
		return
	}

	returnDuelItems(player)

	partner := player.DuelCreat
	if player.Dueling && partner != nil {
		if partnerSess := findSession(partner); partnerSess != nil {
			sendMessage(partnerSess, protocol.SM_DUELCANCEL, 0, 0, 0, 0)
		}
		returnDuelItems(partner)
	}

	resetDuelState(player)
	resetDuelState(partner)

	if sess := findSession(player); sess != nil {
		sendMessage(sess, protocol.SM_DUELCANCEL, 0, 0, 0, 0)
	}
}

func returnDuelItems(player *actor.Player) {
	if player == nil {
		return
	}

	for _, it := range player.DuelItemList {
		if it != nil {
			player.AddItem(it)
		}
	}
	player.DuelItemList = nil

	player.Gold += player.DuelGold
	player.DuelGold = 0
	player.DuelOK = false
}

func resetDuelState(player *actor.Player) {
	if player == nil {
		return
	}
	player.Dueling = false
	player.StartDuel = false
	player.DuelCreat = nil
	player.StartDuelCreat = nil
	player.DuelItemList = nil
	player.DuelGold = 0
	player.DuelOK = false
	player.DuelLastTick = time.Now()
	player.DuelMapName = ""
}

// duelDefeat 在玩家死亡时结算决斗：胜者获得双方押金与全部赌注物品。
func duelDefeat(loser, winner *actor.Player) bool {
	if loser == nil || winner == nil || loser == winner {
		return false
	}

	if loser.DuelCreat != winner && winner.DuelCreat != loser {
		return false
	}

	if !getDuelEngine().Defeat(loser.Name, winner.Name) {
		resetDuelState(loser)
		resetDuelState(winner)
		return false
	}
	saveDuelData()

	duelMapName := loser.DuelMapName
	if duelMapName == "" {
		duelMapName = winner.DuelMapName
	}
	triggerDuelVictory(winner)
	triggerDuelDefeat(loser)
	if !claimDuelItemsFor(winner) {
		if sess := findSession(winner); sess != nil {
			sendSystemMessage(sess, "决斗胜利，获得押金与赌注物品")
		}
	}
	if sess := findSession(loser); sess != nil {
		sendSystemMessage(sess, "决斗失败")
	}

	if duelMapName != "" {
		if m := getMap(duelMapName); m != nil && m.Flag.DUEL && m.Dueling {
			m.Dueling = false
			m.DuelTick = time.Now()
		}
	}

	resetDuelState(loser)
	resetDuelState(winner)
	return true
}
