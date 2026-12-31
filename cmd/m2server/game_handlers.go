package main

import (
	"encoding/binary"
	"fmt"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/game"
	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/guild"
	"github.com/mir2go/mir2/pkg/game/item"
	"github.com/mir2go/mir2/pkg/game/npc"
	"github.com/mir2go/mir2/pkg/game/pet"
	"github.com/mir2go/mir2/pkg/game/ranking"
	"github.com/mir2go/mir2/pkg/game/skill"
	"github.com/mir2go/mir2/pkg/network"
	"github.com/mir2go/mir2/pkg/protocol"
)

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func loadMonsterTemplates() {
	if err := actor.DefaultMonsterTemplateDB.LoadFromFile("envir/Monster.txt"); err != nil {
		logger.Info("No Monster.txt, using built-in monster table", zap.Error(err))
		return
	}
	if setupCfg.MonsterPowerRate > 0 && setupCfg.MonsterPowerRate != 10 {
		scale := int32(setupCfg.MonsterPowerRate)
		for _, tpl := range actor.DefaultMonsterTemplateDB.GetAll() {
			if tpl == nil {
				continue
			}
			tpl.HP = tpl.HP * scale / 10
			tpl.MP = tpl.MP * scale / 10
			tpl.AC = tpl.AC * scale / 10
			tpl.MAC = tpl.MAC * scale / 10
			tpl.DC = tpl.DC * scale / 10
			tpl.MaxDC = tpl.MaxDC * scale / 10
			tpl.MC = tpl.MC * scale / 10
			tpl.SC = tpl.SC * scale / 10
		}
	}
	count := len(actor.DefaultMonsterTemplateDB.GetAll())
	drops, err := actor.DefaultMonsterTemplateDB.LoadMonItemsFromDir("envir/MonItems")
	if err != nil {
		logger.Info("No MonItems directory, monster drops disabled", zap.Error(err))
	} else {
		logger.Info("Monster drop tables loaded", zap.Int("count", drops))
	}
	logger.Info("Monster templates loaded", zap.Int("count", count))
}

func loadMonsterGen() {
	mgr := actor.GetMonsterGenManager()
	if err := mgr.LoadFromFile("envir/MonGen.txt"); err != nil {
		logger.Info("No MonGen.txt found, loading default monster spawns", zap.Error(err))
		mgr.LoadDefaults()
	}
	logger.Info("Monster spawn points loaded", zap.Int("count", len(mgr.GetGenList())))
}

func broadcastToMap(mapName string, x, y, viewRange int, data []byte) {
	if mapName == "" || len(data) == 0 {
		return
	}

	encoded := network.EncodePacket(data)

	SessionsLock.RLock()
	defer SessionsLock.RUnlock()

	for _, sd := range Sessions {
		if sd.Player == nil || sd.Session == nil {
			continue
		}
		if sd.Player.MapName != mapName {
			continue
		}

		dx := sd.Player.X - x
		if dx < 0 {
			dx = -dx
		}
		dy := sd.Player.Y - y
		if dy < 0 {
			dy = -dy
		}
		if dx <= viewRange && dy <= viewRange {
			sd.Session.Send(encoded)
		}
	}
}

func sendPacketToActor(player *actor.Player, data []byte) {
	if player == nil || len(data) == 0 {
		return
	}

	encoded := network.EncodePacket(data)

	SessionsLock.RLock()
	defer SessionsLock.RUnlock()

	for _, sd := range Sessions {
		if sd.Player == player && sd.Session != nil {
			sd.Session.Send(encoded)
			return
		}
	}
}

func findSession(player *actor.Player) *network.GateSession {
	if player == nil {
		return nil
	}

	SessionsLock.RLock()
	defer SessionsLock.RUnlock()

	for _, sd := range Sessions {
		if sd.Player == player {
			return sd.Session
		}
	}
	return nil
}

func buildActorAppearPacket(mon *actor.TMonster) []byte {
	msg := &protocol.TDefaultMessage{
		Recog:  mon.ID,
		Ident:  protocol.SM_TURN,
		Param:  uint16(mon.X),
		Tag:    uint16(mon.Y),
		Series: uint16(mon.Direction),
	}

	data := make([]byte, 0, protocol.SizeDefaultMessage+20)
	data = append(data, msg.Pack()...)
	data = append(data, mon.GetCharDesc().Pack()...)
	return data
}

func buildNPCAppearPacket(np *npc.TNormNpc) []byte {
	msg := &protocol.TDefaultMessage{
		Recog:  np.ID,
		Ident:  protocol.SM_TURN,
		Param:  uint16(np.X),
		Tag:    uint16(np.Y),
		Series: uint16(np.Direction),
	}

	data := make([]byte, 0, protocol.SizeDefaultMessage+20)
	data = append(data, msg.Pack()...)
	data = append(data, np.GetCharDesc().Pack()...)
	return data
}

func sendMapObjects(sess *network.GateSession, player *actor.Player) {
	m := MapMgr.GetMap(player.MapName)
	if m == nil {
		return
	}

	for _, obj := range m.GetMonsters() {
		mon, ok := obj.(*actor.TMonster)
		if !ok || !mon.Alive {
			continue
		}
		if abs(mon.X-player.X) > 12 || abs(mon.Y-player.Y) > 12 {
			continue
		}
		sess.Send(network.EncodePacket(buildActorAppearPacket(mon)))
	}

	for _, obj := range m.GetNPCs() {
		np, ok := obj.(*npc.TNormNpc)
		if !ok || np == nil {
			continue
		}
		if abs(np.X-player.X) > 12 || abs(np.Y-player.Y) > 12 {
			continue
		}
		sess.Send(network.EncodePacket(buildNPCAppearPacket(np)))
	}

	for _, obj := range m.GetHeroes() {
		hero, ok := obj.(*actor.Hero)
		if !ok || !hero.Alive {
			continue
		}
		if abs(hero.X-player.X) > 12 || abs(hero.Y-player.Y) > 12 {
			continue
		}
		sendHeroLogon(sess, hero)
	}

	for _, drop := range item.DefaultItemManager.GetMapItems(player.MapName, 0, 0) {
		protoItem := actor.TItemToProtocolTUserItem(actor.ToActorItem(drop.Item))
		if protoItem == nil {
			continue
		}

		itemData := protoItem.Pack()
		body := make([]byte, 4+len(itemData))
		binary.LittleEndian.PutUint16(body[0:2], uint16(drop.X))
		binary.LittleEndian.PutUint16(body[2:4], uint16(drop.Y))
		copy(body[4:], itemData)

		msg := &protocol.TDefaultMessage{Ident: protocol.SM_ITEMSHOW}
		data := append(msg.Pack(), body...)
		sess.Send(network.EncodePacket(data))
	}

	sendStoreStates(sess, player)
}

var worldTick int64

func processGameTick() {
	actor.GetMonsterGenManager().Process()
	actor.GetMonsterManager().ProcessAll()
	actor.GetHeroManager().ProcessAll()
	pet.GetPetManager().ProcessAll()
	respawnDeadPlayers()

	worldTick++
	if worldTick%50 == 0 {
		logger.Info("World status",
			zap.Int("players", len(PlayerMgr.GetAllPlayers())),
			zap.Int("monsters", len(actor.GetMonsterManager().GetAllMonsters())),
		)
	}
	if worldTick%300 == 0 {
		refreshRankings()
		item.DefaultItemManager.ClearExpired(time.Now())
		getSellEngine().RemoveExpired(time.Now())
	}

	if worldTick%10 == 0 {
		processCastle(time.Now())
	}

	if worldTick%10 == 0 {
		processRobots(time.Now())
	}

	if worldTick%10 == 0 {
		processPlayerStatus()
	}

	if worldTick%10 == 0 {
		processPlayerRecover()
	}

	skill.GetMagicSystem().ProcessPending(time.Now())
	processSeriesSpell()
	processLineNotices()
}

// processPlayerStatus 每秒递减玩家状态时间并清理过期状态。
func processPlayerStatus() {
	for _, p := range PlayerMgr.GetAllPlayers() {
		if p != nil {
			p.ProcessStatus()
		}
	}
}

func refreshRankings() {
	rm := ranking.DefaultRankingManager
	for _, p := range PlayerMgr.GetAllPlayers() {
		rm.UpdateLevelRanking(p.ID, p.Name, int(p.Level), byte(p.Job))
		rm.UpdatePKRanking(p.ID, p.Name, int(p.PKPoint))
		rm.UpdateRichRanking(p.ID, p.Name, p.Gold, byte(p.Job))
	}
}

func respawnDeadPlayers() {
	SessionsLock.RLock()
	defer SessionsLock.RUnlock()

	for _, sd := range Sessions {
		if sd.Player == nil || sd.Player.HP > 0 {
			continue
		}

		player := sd.Player
		if m := MapMgr.GetMap(player.MapName); m != nil {
			m.DelPlayer(player.ID)
		}

		player.Alive = true
		player.HP = player.MaxHP / 2
		player.MP = player.MaxMP / 2
		player.MapName = "0"
		player.X = 289
		player.Y = 618

		if m := MapMgr.GetMap(player.MapName); m != nil {
			m.AddPlayer(player)
		}

		if sd.Session != nil {
			sendMessage(sd.Session, protocol.SM_NEWMAP, 0, 0, 0, player.ID)
			sendCharBaseInfo(sd.Session, player)
			sendHealth(sd.Session, player)
			sendMapObjects(sd.Session, player)
		}
	}
}

func initPlayerMagics(player *actor.Player) {
	if player == nil || len(player.MagicList) > 0 {
		return
	}

	add := func(id uint16) {
		player.AddMagic(&protocol.THumMagic{MagIdx: id, Level: 1})
	}

	switch player.Job {
	case actor.JobWarr:
		add(protocol.SKILL_FENCING)
	case actor.JobWizard:
		add(protocol.SKILL_FIREBALL)
	case actor.JobTaos:
		add(protocol.SKILL_HEALLING)
	}
}

func broadcastSpell(player *actor.Player, magicID uint16, x, y int) {
	effect := uint16(0)
	if magic := skill.DefaultMagicManager.GetMagic(magicID); magic != nil {
		effect = uint16(magic.EffectType)
	}

	msg := &protocol.TDefaultMessage{
		Recog:  player.ID,
		Ident:  protocol.SM_SPELL,
		Param:  uint16(x),
		Tag:    uint16(y),
		Series: effect,
	}

	data := make([]byte, 0, protocol.SizeDefaultMessage+8)
	data = append(data, msg.Pack()...)
	data = append(data, []byte(fmt.Sprintf("%d", magicID))...)

	if actor.SendPacketToMap != nil {
		actor.SendPacketToMap(player.MapName, player.X, player.Y, 12, data)
	}
}

func sendMagicList(sess *network.GateSession, player *actor.Player) {
	if len(player.MagicList) == 0 {
		return
	}

	var body []byte
	count := 0
	for _, um := range player.MagicList {
		if um == nil {
			continue
		}
		magic := skill.DefaultMagicManager.GetMagic(um.MagIdx)
		if magic == nil {
			continue
		}

		clientMagic := &protocol.TClientMagic{
			Key:      um.Key,
			Level:    um.Level,
			CurTrain: um.TranPoint,
			Def:      toProtocolMagic(magic),
		}
		body = append(body, clientMagic.Pack()...)
		body = append(body, '/')
		count++
	}

	if count == 0 {
		return
	}

	msg := &protocol.TDefaultMessage{
		Ident:  protocol.SM_SENDMYMAGIC,
		Series: uint16(count),
	}
	data := append(msg.Pack(), body...)
	sess.Send(network.EncodePacket(data))
}

func toProtocolMagic(m *skill.TMagic) protocol.TMagic {
	pm := protocol.TMagic{
		MagicID:     m.MagicID,
		EffectType:  byte(m.EffectType),
		Effect:      m.Effect,
		Spell:       m.Spell,
		Power:       m.Power,
		TrainLv:     m.TrainLv,
		Job:         m.Job,
		MagicIdx:    m.MagicIdx,
		DelayTime:   m.DelayTime,
		DefSpell:    m.DefSpell,
		DefPower:    m.DefPower,
		MaxPower:    m.MaxPower,
		DefMaxPower: m.DefMaxPower,
	}
	copy(pm.MagicName[:], m.MagicName)
	return pm
}

func handleQueryUserName(sess *network.GateSession, param uint16) {
	targetID := int32(param)

	if target := PlayerMgr.GetPlayer(targetID); target != nil {
		sendUserName(sess, target.ID, target.Name, 0)
		return
	}

	if mon := actor.GetMonsterManager().GetMonster(targetID); mon != nil {
		sendUserName(sess, mon.ID, mon.MonsterName, 0)
	}
}

func sendUserName(sess *network.GateSession, recog int32, name string, color uint16) {
	msg := &protocol.TDefaultMessage{
		Recog: recog,
		Ident: protocol.SM_USERNAME,
		Param: color,
	}
	data := append(msg.Pack(), encodeTextBody(name)...)
	sess.Send(network.EncodePacket(data))
}

func handleQueryBagItems(sess *network.GateSession, sd *SessionData) {
	if sd == nil || sd.Player == nil {
		return
	}
	sendBagItems(sess, sd.Player)
}

func handleMagicKeyChange(sess *network.GateSession, sd *SessionData, param, tag uint16) {
	if sd == nil || sd.Player == nil {
		return
	}

	magicID := param
	key := byte(tag)

	for _, m := range sd.Player.MagicList {
		if m != nil && m.MagIdx == magicID {
			m.Key = key
			break
		}
	}
}

func handleAdjustBonus(sess *network.GateSession, sd *SessionData, body []byte) {
	if sd == nil || sd.Player == nil {
		return
	}

	bonus := protocol.UnpackTNakedAbility(body)
	if bonus == nil {
		return
	}

	total := int32(bonus.DC) + int32(bonus.MC) + int32(bonus.SC) + int32(bonus.CC) +
		int32(bonus.AC) + int32(bonus.MAC) + int32(bonus.HP) + int32(bonus.MP) +
		int32(bonus.Hit) + int32(bonus.Speed) + int32(bonus.X2)
	if total < 0 || total > sd.Player.BunusPoint {
		return
	}

	p := sd.Player
	p.BonusAbil.DC += bonus.DC
	p.BonusAbil.MC += bonus.MC
	p.BonusAbil.SC += bonus.SC
	p.BonusAbil.CC += bonus.CC
	p.BonusAbil.AC += bonus.AC
	p.BonusAbil.MAC += bonus.MAC
	p.BonusAbil.HP += bonus.HP
	p.BonusAbil.MP += bonus.MP
	p.BonusAbil.Hit += bonus.Hit
	p.BonusAbil.Speed += bonus.Speed
	p.BonusAbil.X2 += bonus.X2
	p.BunusPoint -= total

	p.RecalculateAbility()

	sendAbility(sess, p)
	sendSubAbility(sess, p)
}

func handleHeroLogon(sess *network.GateSession, sd *SessionData) {
	if sd == nil || sd.Player == nil {
		return
	}

	player := sd.Player
	if player.MyHero != nil {
		return
	}

	hero := actor.GetHeroManager().CreateHero(player, player.Name+"的英雄", player.Job, player.Gender)
	if hero == nil {
		return
	}

	hero.MapName = player.MapName
	hero.X = player.X
	hero.Y = player.Y
	hero.HomeX = player.X
	hero.HomeY = player.Y
	hero.Alive = true
	hero.RecalculateAbility()
	hero.HP = hero.MaxHP
	hero.MP = hero.MaxMP

	if gm := MapMgr.GetMap(hero.MapName); gm != nil {
		gm.AddHero(hero)
	}

	sendHeroLogon(sess, hero)
}

func sendHeroLogon(sess *network.GateSession, hero *actor.Hero) {
	if sess == nil || hero == nil {
		return
	}

	wl := &protocol.TMessageBodyWL{
		LParam1: hero.GetFeature(),
		LParam2: hero.Status,
	}
	msg := &protocol.TDefaultMessage{
		Recog:  hero.ID,
		Ident:  protocol.SM_HEROLOGON,
		Param:  uint16(hero.X),
		Tag:    uint16(hero.Y),
		Series: uint16(hero.Direction),
	}

	data := make([]byte, 0, protocol.SizeDefaultMessage+16)
	data = append(data, msg.Pack()...)
	data = append(data, wl.Pack()...)
	sess.Send(network.EncodePacket(data))
}

func handleHeroLogout(sess *network.GateSession, sd *SessionData, param uint16) {
	if sd == nil || sd.Player == nil || sd.Player.MyHero == nil {
		return
	}

	hero := sd.Player.MyHero
	if hero.ID != int32(param) {
		return
	}

	if gm := MapMgr.GetMap(hero.MapName); gm != nil {
		gm.DelHero(hero.ID)
	}
	actor.GetHeroManager().DelHero(hero.ID)

	msg := &protocol.TDefaultMessage{
		Recog: hero.ID,
		Ident: protocol.SM_HEROLOGOUT,
	}
	sess.Send(network.EncodePacket(msg.Pack()))
}

func handleHeroTarget(sess *network.GateSession, sd *SessionData, param, tag uint16) {
	if sd == nil || sd.Player == nil || sd.Player.MyHero == nil {
		return
	}

	targetID := int32(param)
	if target := actor.GetActorByID(targetID); target != nil {
		sd.Player.MyHero.TargetID = targetID
	}
}

func makeIndexFromParams(lo, hi uint16) int32 {
	return int32(lo) | int32(hi)<<16
}

func findPlayerItem(player *actor.Player, makeIndex int32) *actor.TItem {
	for _, it := range player.BagItems {
		if it != nil && it.MakeIndex == makeIndex {
			return it
		}
	}
	for i := range player.UseItems {
		if player.UseItems[i].MakeIndex == makeIndex {
			return &player.UseItems[i]
		}
	}
	return nil
}

func calcRepairCost(it *actor.TItem) int32 {
	attr := item.GetItemByIndex(int(it.Index))
	if attr == nil || attr.Price <= 0 || it.DuraMax <= it.Dura {
		return -1
	}
	if it.DuraMax == 0 {
		return attr.Price
	}
	return attr.Price / 3 / int32(it.DuraMax) * int32(it.DuraMax-it.Dura)
}

func handleMerchantQueryRepairCost(sess *network.GateSession, sd *SessionData, param, tag uint16) {
	if sd == nil || sd.Player == nil {
		return
	}

	it := findPlayerItem(sd.Player, makeIndexFromParams(param, tag))
	if it == nil {
		sendMessage(sess, protocol.SM_SENDREPAIRCOST, 0, 0, 0, -1)
		return
	}

	sendMessage(sess, protocol.SM_SENDREPAIRCOST, 0, 0, 0, calcRepairCost(it))
}

func handleUserRepairItem(sess *network.GateSession, sd *SessionData, param, tag uint16) {
	if sd == nil || sd.Player == nil {
		return
	}

	it := findPlayerItem(sd.Player, makeIndexFromParams(param, tag))
	if it == nil {
		sendMessage(sess, protocol.SM_USERREPAIRITEM_FAIL, 0, 0, 0, 0)
		return
	}

	cost := calcRepairCost(it)
	if cost < 0 || sd.Player.Gold < cost {
		sendMessage(sess, protocol.SM_USERREPAIRITEM_FAIL, 0, 0, 0, 0)
		return
	}

	sd.Player.Gold -= cost

	lostDura := (it.DuraMax - it.Dura) / 30
	if it.DuraMax > lostDura {
		it.DuraMax -= lostDura
	}
	it.Dura = it.DuraMax

	logger.Info("Player repaired item",
		zap.String("player", sd.Player.Name),
		zap.Int32("cost", cost),
		zap.Uint16("dura", it.Dura),
		zap.Uint16("duraMax", it.DuraMax),
	)

	sendMessage(sess, protocol.SM_USERREPAIRITEM_OK, it.Dura, it.DuraMax, 0, sd.Player.Gold)
	sendGoldChanged(sess, sd.Player.Gold)
}

func handleStorageItem(sess *network.GateSession, sd *SessionData, param, tag uint16) {
	if sd == nil || sd.Player == nil {
		return
	}

	makeIndex := makeIndexFromParams(param, tag)
	var bagItem *actor.TItem
	for _, it := range sd.Player.BagItems {
		if it != nil && it.MakeIndex == makeIndex {
			bagItem = it
			break
		}
	}

	if bagItem == nil {
		sendMessage(sess, protocol.SM_STORAGE_FAIL, 0, 0, 0, 0)
		return
	}

	if !sd.Player.SaveToStorage(bagItem) {
		sendMessage(sess, protocol.SM_STORAGE_FULL, 0, 0, 0, 0)
		return
	}

	sendMessage(sess, protocol.SM_STORAGE_OK, 0, 0, 0, 0)
	sendPacket(sess, protocol.SM_DELITEM, binary.LittleEndian.AppendUint32(nil, uint32(makeIndex)))
}

func handleTakeBackStorageItem(sess *network.GateSession, sd *SessionData, param, tag uint16) {
	if sd == nil || sd.Player == nil {
		return
	}

	makeIndex := makeIndexFromParams(param, tag)
	bagItem := sd.Player.TakeFromStorage(makeIndex)
	if bagItem == nil {
		sendMessage(sess, protocol.SM_TAKEBACKSTORAGEITEM_FAIL, 0, 0, 0, 0)
		return
	}

	if !sd.Player.AddItem(bagItem) {
		sd.Player.SaveToStorage(bagItem)
		sendMessage(sess, protocol.SM_TAKEBACKSTORAGEITEM_FULLBAG, 0, 0, 0, 0)
		return
	}

	sendMessage(sess, protocol.SM_TAKEBACKSTORAGEITEM_OK, 0, 0, 0, 0)
	sendItemUpdate(sess, bagItem)
}

func sendDealMenu(sess *network.GateSession, partnerName string) {
	if sess == nil {
		return
	}
	msg := &protocol.TDefaultMessage{Ident: protocol.SM_DEALMENU}
	data := append(msg.Pack(), encodeTextBody(partnerName)...)
	sess.Send(network.EncodePacket(data))
}

func sendDealRemoteAddItem(sess *network.GateSession, item *actor.TItem) {
	if sess == nil || item == nil {
		return
	}
	protoItem := actor.TItemToProtocolTUserItem(item)
	if protoItem == nil {
		return
	}
	msg := &protocol.TDefaultMessage{Ident: protocol.SM_DEALREMOTEADDITEM}
	data := append(msg.Pack(), protoItem.Pack()...)
	sess.Send(network.EncodePacket(data))
}

func sendDealRemoteDelItem(sess *network.GateSession, item *actor.TItem) {
	if sess == nil || item == nil {
		return
	}
	protoItem := actor.TItemToProtocolTUserItem(item)
	if protoItem == nil {
		return
	}
	msg := &protocol.TDefaultMessage{Ident: protocol.SM_DEALREMOTEDELITEM, Series: 1}
	data := append(msg.Pack(), protoItem.Pack()...)
	sess.Send(network.EncodePacket(data))
}

func handleDealTry(sess *network.GateSession, sd *SessionData, body []byte) {
	if sd == nil || sd.Player == nil {
		return
	}

	targetName := strings.TrimRight(string(body), " \x00")
	target := PlayerMgr.GetPlayerByName(targetName)
	if target == nil || target == sd.Player {
		sendMessage(sess, protocol.SM_DEALTRY_FAIL, 0, 0, 0, 0)
		return
	}

	if _, err := actor.DefaultTradeManager.CreateTrade(sd.Player, target); err != nil {
		sendMessage(sess, protocol.SM_DEALTRY_FAIL, 0, 0, 0, 0)
		return
	}

	sendDealMenu(sess, target.Name)
	if partnerSess := findSession(target); partnerSess != nil {
		sendDealMenu(partnerSess, sd.Player.Name)
	}
}

func handleDealAddItem(sess *network.GateSession, sd *SessionData, param uint16) {
	if sd == nil || sd.Player == nil {
		return
	}

	trade, ok := sd.Player.TradeInfo.(*actor.TTradeInfo)
	if !ok || trade == nil {
		sendMessage(sess, protocol.SM_DEALADDITEM_FAIL, 0, 0, 0, 0)
		return
	}

	makeIndex := int32(param)
	var bagItem *actor.TItem
	for _, it := range sd.Player.BagItems {
		if it != nil && it.MakeIndex == makeIndex {
			bagItem = it
			break
		}
	}
	if bagItem == nil {
		sendMessage(sess, protocol.SM_DEALADDITEM_FAIL, 0, 0, 0, 0)
		return
	}

	if err := actor.DefaultTradeManager.AddItem(trade, sd.Player, bagItem); err != nil {
		sendMessage(sess, protocol.SM_DEALADDITEM_FAIL, 0, 0, 0, 0)
		return
	}

	sendMessage(sess, protocol.SM_DEALADDITEM_OK, 0, 0, 0, 0)
	if partner := sd.Player.GetTradePartner(); partner != nil {
		if ps := findSession(partner); ps != nil {
			sendDealRemoteAddItem(ps, bagItem)
		}
	}
}

func handleDealDelItem(sess *network.GateSession, sd *SessionData, param uint16) {
	if sd == nil || sd.Player == nil {
		return
	}

	trade, ok := sd.Player.TradeInfo.(*actor.TTradeInfo)
	if !ok || trade == nil {
		sendMessage(sess, protocol.SM_DEALDELITEM_FAIL, 0, 0, 0, 0)
		return
	}

	makeIndex := int32(param)

	var tradeItem *actor.TItem
	for _, it := range trade.Player1Items {
		if it.MakeIndex == makeIndex {
			tradeItem = it
			break
		}
	}
	if tradeItem == nil {
		for _, it := range trade.Player2Items {
			if it.MakeIndex == makeIndex {
				tradeItem = it
				break
			}
		}
	}

	if err := actor.DefaultTradeManager.RemoveItem(trade, sd.Player, makeIndex); err != nil {
		sendMessage(sess, protocol.SM_DEALDELITEM_FAIL, 0, 0, 0, 0)
		return
	}

	sendMessage(sess, protocol.SM_DEALDELITEM_OK, 0, 0, 0, 0)
	if partner := sd.Player.GetTradePartner(); partner != nil {
		if ps := findSession(partner); ps != nil {
			sendDealRemoteDelItem(ps, tradeItem)
		}
	}
}

func handleDealChgGold(sess *network.GateSession, sd *SessionData, param uint16) {
	if sd == nil || sd.Player == nil {
		return
	}

	trade, ok := sd.Player.TradeInfo.(*actor.TTradeInfo)
	if !ok || trade == nil {
		sendMessage(sess, protocol.SM_DEALCHGGOLD_FAIL, 0, 0, 0, 0)
		return
	}

	gold := int32(param)
	if err := actor.DefaultTradeManager.AddGold(trade, sd.Player, gold); err != nil {
		sendMessage(sess, protocol.SM_DEALCHGGOLD_FAIL, 0, 0, 0, 0)
		return
	}

	sendMessage(sess, protocol.SM_DEALCHGGOLD_OK, param, 0, 0, 0)
	if partner := sd.Player.GetTradePartner(); partner != nil {
		if ps := findSession(partner); ps != nil {
			sendMessage(ps, protocol.SM_DEALREMOTECHGGOLD, param, 0, 0, 0)
		}
	}
}

func handleDealEnd(sess *network.GateSession, sd *SessionData) {
	if sd == nil || sd.Player == nil {
		return
	}

	trade, ok := sd.Player.TradeInfo.(*actor.TTradeInfo)
	if !ok || trade == nil {
		return
	}

	partner := sd.Player.GetTradePartner()

	if err := actor.DefaultTradeManager.LockTrade(trade, sd.Player); err != nil {
		return
	}

	if trade.State == actor.TRADE_COMPLETED {
		sendMessage(sess, protocol.SM_DEALSUCCESS, 0, 0, 0, 0)
		if partner != nil {
			if ps := findSession(partner); ps != nil {
				sendMessage(ps, protocol.SM_DEALSUCCESS, 0, 0, 0, 0)
			}
		}
	}
}

func handleDealCancel(sess *network.GateSession, sd *SessionData) {
	if sd == nil || sd.Player == nil {
		return
	}

	trade, ok := sd.Player.TradeInfo.(*actor.TTradeInfo)
	if !ok || trade == nil {
		return
	}

	partner := sd.Player.GetTradePartner()
	actor.DefaultTradeManager.CancelTrade(trade)

	sendMessage(sess, protocol.SM_DEALCANCEL, 0, 0, 0, 0)
	if partner != nil {
		if ps := findSession(partner); ps != nil {
			sendMessage(ps, protocol.SM_DEALCANCEL, 0, 0, 0, 0)
		}
	}
}

func buildChatPacket(ident uint16, recog int32, color uint16, text string) []byte {
	msg := &protocol.TDefaultMessage{
		Recog:  recog,
		Ident:  ident,
		Param:  color,
		Series: 1,
	}
	data := make([]byte, 0, protocol.SizeDefaultMessage+len(text))
	data = append(data, msg.Pack()...)
	data = append(data, encodeTextBody(text)...)
	return data
}

func broadcastHear(player *actor.Player, text string) {
	if player == nil || text == "" {
		return
	}
	if actor.SendPacketToMap != nil {
		actor.SendPacketToMap(player.MapName, player.X, player.Y, 12, buildChatPacket(protocol.SM_HEAR, player.ID, 0, text))
	}
}

func broadcastCry(player *actor.Player, text string) {
	if player == nil || text == "" {
		return
	}
	packet := buildChatPacket(protocol.SM_CRY, player.ID, 0, text)
	server.Broadcast(network.EncodePacket(packet))
}

func broadcastGroupChat(player *actor.Player, text string) {
	if player == nil || text == "" {
		return
	}
	group := actor.GetGroupManager().GetPlayerGroup(player)
	if group == nil {
		sendSystemMessageToPlayer(player, "你不在队伍中")
		return
	}
	packet := network.EncodePacket(buildChatPacket(protocol.SM_GROUPMESSAGE, player.ID, 0, text))
	for _, member := range group.Members {
		if sess := findSession(member); sess != nil {
			sess.Send(packet)
		}
	}
}

func broadcastGuildChat(player *actor.Player, text string) {
	if player == nil || text == "" {
		return
	}
	if player.GuildID == 0 {
		sendSystemMessageToPlayer(player, "你不在行会中")
		return
	}
	packet := network.EncodePacket(buildChatPacket(protocol.SM_GUILDMESSAGE, player.ID, 0, text))
	SessionsLock.RLock()
	defer SessionsLock.RUnlock()
	for _, sd := range Sessions {
		if sd.Player != nil && sd.Player.GuildID == player.GuildID && sd.Session != nil {
			sd.Session.Send(packet)
		}
	}
}

func handleWhisper(sess *network.GateSession, sender *actor.Player, text string) {
	text = strings.TrimSpace(text)
	if text == "" {
		return
	}

	idx := strings.IndexAny(text, " \x00")
	if idx <= 0 {
		if sess != nil {
			sendSystemMessage(sess, "私聊格式: /名字 内容")
		}
		return
	}

	targetName := text[:idx]
	content := strings.TrimSpace(text[idx+1:])
	if content == "" {
		return
	}

	target := PlayerMgr.GetPlayerByName(targetName)
	if target == nil {
		if sess != nil {
			sendSystemMessage(sess, "玩家不在线: "+targetName)
		}
		return
	}

	rawPacket := buildChatPacket(protocol.SM_WHISPER, sender.ID, 0, content)
	if actor.SendPacketToActor != nil {
		actor.SendPacketToActor(target, rawPacket)
	}
	sess.Send(network.EncodePacket(buildChatPacket(protocol.SM_WHISPER, target.ID, 0, content)))
}

func sendSystemMessageToPlayer(player *actor.Player, text string) {
	if player == nil {
		return
	}
	if sess := findSession(player); sess != nil {
		sendSystemMessage(sess, text)
	}
}

func handleGuildMemberList(sess *network.GateSession, sd *SessionData) {
	if sd == nil || sd.Player == nil || sd.Player.GuildID == 0 {
		return
	}

	g := guild.DefaultGuildManager.GetGuild(sd.Player.GuildID)
	if g == nil {
		return
	}

	var sb strings.Builder
	ranks := []guild.GuildRank{
		guild.GUILDRANK_LEADER,
		guild.GUILDRANK_VICELEADER,
		guild.GUILDRANK_ELDER,
		guild.GUILDRANK_MEMBER,
		guild.GUILDRANK_NEWBIE,
	}
	for _, rank := range ranks {
		var names []string
		for _, m := range g.Members {
			if m.Rank == rank {
				names = append(names, m.Name)
			}
		}
		if len(names) == 0 {
			continue
		}
		sb.WriteString(fmt.Sprintf("#%d/*%s/", rank, guildRankName(rank)))
		for _, name := range names {
			sb.WriteString(name)
			sb.WriteString("/")
		}
	}

	msg := &protocol.TDefaultMessage{
		Ident:  protocol.SM_SENDGUILDMEMBERLIST,
		Series: 1,
	}
	data := append(msg.Pack(), encodeTextBody(sb.String())...)
	sess.Send(network.EncodePacket(data))
}

func guildRankName(rank guild.GuildRank) string {
	switch rank {
	case guild.GUILDRANK_LEADER:
		return "掌门"
	case guild.GUILDRANK_VICELEADER:
		return "副掌门"
	case guild.GUILDRANK_ELDER:
		return "长老"
	case guild.GUILDRANK_MEMBER:
		return "会员"
	default:
		return "新会员"
	}
}

func handleGuildUpdateNotice(sess *network.GateSession, sd *SessionData, body []byte) {
	if sd == nil || sd.Player == nil || sd.Player.GuildID == 0 {
		return
	}
	if sd.Player.GuildRank != int(guild.GUILDRANK_LEADER) {
		return
	}

	g := guild.DefaultGuildManager.GetGuild(sd.Player.GuildID)
	if g == nil {
		return
	}

	g.Notice = strings.TrimRight(string(body), " \x00")
	logger.Info("Guild notice updated", zap.String("guild", g.Name), zap.String("notice", g.Notice))

	sendSystemMessage(sess, "行会公告已更新")
}

func handleGuildUpdateRankInfo(sess *network.GateSession, sd *SessionData, body []byte) {
	if sd == nil || sd.Player == nil || sd.Player.GuildID == 0 {
		return
	}
	if sd.Player.GuildRank != int(guild.GUILDRANK_LEADER) {
		sendMessage(sess, protocol.SM_GUILDRANKUPDATE_FAIL, 0, 0, 0, -1)
		return
	}

	if guild.DefaultGuildManager.GetGuild(sd.Player.GuildID) == nil {
		sendMessage(sess, protocol.SM_GUILDRANKUPDATE_FAIL, 0, 0, 0, -1)
		return
	}

	handleGuildMemberList(sess, sd)
}

func handleHit(sess *network.GateSession, sd *SessionData, param, tag uint16) {
	if sd == nil || sd.Player == nil {
		return
	}

	broadcastMessage(sd.Player, protocol.SM_HIT, param, tag, 0, sd.Player.ID)

	attackTarget(sd.Player, param)
}

var skillHitMessages = map[uint16]uint16{
	protocol.CM_HEAVYHIT: protocol.SM_HEAVYHIT,
	protocol.CM_BIGHIT:   protocol.SM_BIGHIT,
	protocol.CM_POWERHIT: protocol.SM_POWERHIT,
	protocol.CM_LONGHIT:  protocol.SM_LONGHIT,
	protocol.CM_WIDEHIT:  protocol.SM_WIDEHIT,
	protocol.CM_FIREHIT:  protocol.SM_FIREHIT,
	protocol.CM_CRSHIT:   protocol.SM_CRSHIT,
	protocol.CM_TWINHIT:  protocol.SM_TWINHIT,
}

func handleSkillHit(sess *network.GateSession, sd *SessionData, ident, param, tag uint16) {
	if sd == nil || sd.Player == nil {
		return
	}

	smIdent, ok := skillHitMessages[ident]
	if !ok {
		smIdent = protocol.SM_HIT
	}

	broadcastMessage(sd.Player, smIdent, param, tag, 0, sd.Player.ID)

	if attackMeleeSkill(sd.Player, ident, param) {
		return
	}

	attackTarget(sd.Player, param)
}

func handleSitDown(sess *network.GateSession, sd *SessionData, param, tag uint16) {
	if sd == nil || sd.Player == nil {
		return
	}
	broadcastMessage(sd.Player, protocol.SM_SITDOWN, param, tag, 0, sd.Player.ID)
}

func handleSoftClose(sess *network.GateSession, sd *SessionData) {
	if sd == nil || sd.Player == nil {
		return
	}
	logger.Info("Player soft closed", zap.String("player", sd.Player.Name))
}

func handleOpenDoor(sess *network.GateSession, sd *SessionData, param, tag uint16) {
	if sd == nil || sd.Player == nil {
		return
	}

	player := sd.Player
	x, y := int(param), int(tag)

	logger.Debug("Open door",
		zap.String("player", player.Name),
		zap.Int("x", x),
		zap.Int("y", y),
	)

	for _, castle := range game.DefaultCastleManager.GetAllCastles() {
		defense := game.GetCastleDefense(castle.CastleID)
		if defense == nil || !defense.NearDoor(player.MapName, x, y, 2) {
			continue
		}

		if !defense.CanOpenDoor(player.GuildID) {
			sendMessage(sess, protocol.SM_OPENDOOR_LOCK, param, tag, 0, 0)
			return
		}

		defense.OpenDoor()
		sendMessage(sess, protocol.SM_OPENDOOR_OK, param, tag, 0, 0)
		return
	}

	sendMessage(sess, protocol.SM_OPENDOOR_OK, param, tag, 0, 0)
}

func itemAttrToStdItem(attr *item.ItemAttr) protocol.TStdItem {
	return item.MakeStdItem(attr, nil)
}

func itemAttrToStdItemWith(attr *item.ItemAttr, it *actor.TItem) protocol.TStdItem {
	if it == nil {
		return item.MakeStdItem(attr, nil)
	}
	return item.MakeStdItem(attr, actor.ToUserItem(it))
}

func handleQueryUserState(sess *network.GateSession, sd *SessionData, param uint16) {
	if sd == nil || sd.Player == nil {
		return
	}

	targetID := int32(param)
	target := PlayerMgr.GetPlayer(targetID)
	if target == nil {
		return
	}

	const userStateSize = 4 + 15 + 4 + 15 + 17 + 13*protocol.SizeTClientItem
	body := make([]byte, userStateSize)

	binary.LittleEndian.PutUint32(body[0:4], uint32(target.GetFeature()))

	nameBytes := []byte(target.Name)
	if len(nameBytes) > 14 {
		nameBytes = nameBytes[:14]
	}
	body[4] = byte(len(nameBytes))
	copy(body[5:19], nameBytes)

	binary.LittleEndian.PutUint32(body[19:23], 0)

	guildName := ""
	if target.GuildID != 0 {
		if g := guild.DefaultGuildManager.GetGuild(target.GuildID); g != nil {
			guildName = g.Name
		}
	}
	guildBytes := []byte(guildName)
	if len(guildBytes) > 14 {
		guildBytes = guildBytes[:14]
	}
	body[23] = byte(len(guildBytes))
	copy(body[24:38], guildBytes)

	rankName := ""
	if target.GuildRank > 0 {
		rankName = guildRankName(guild.GuildRank(target.GuildRank))
	}
	rankBytes := []byte(rankName)
	if len(rankBytes) > 16 {
		rankBytes = rankBytes[:16]
	}
	body[38] = byte(len(rankBytes))
	copy(body[39:55], rankBytes)

	offset := 55
	for i := 0; i < 13; i++ {
		it := &target.UseItems[i]
		if it.MakeIndex == 0 {
			continue
		}
		attr := item.GetItemByIndex(int(it.Index))
		if attr == nil {
			continue
		}
		clientItem := protocol.NewClientItem(itemAttrToStdItemWith(attr, it), it.MakeIndex, it.Dura, it.DuraMax)
		copy(body[offset:offset+protocol.SizeTClientItem], clientItem.Pack())
		offset += protocol.SizeTClientItem
	}

	msg := &protocol.TDefaultMessage{Ident: protocol.SM_SENDUSERSTATE}
	data := append(msg.Pack(), body...)
	sess.Send(network.EncodePacket(data))
}

func handleGetRanking(sess *network.GateSession, sd *SessionData, param, tag uint16, self bool) {
	rankingType := ranking.RankingType(param)
	rm := ranking.DefaultRankingManager

	var sb strings.Builder

	if self && sd != nil && sd.Player != nil {
		rank := rm.GetPlayerRank(rankingType, sd.Player.ID)
		if rank < 0 {
			sendMessage(sess, protocol.SM_SENGMYRANKING_FAIL, 0, 0, 0, 0)
			return
		}
		sb.WriteString(fmt.Sprintf("%d/%s/%d/", rank, sd.Player.Name, sd.Player.Level))
	} else {
		for _, it := range rm.GetTopPlayer(rankingType, 20) {
			sb.WriteString(fmt.Sprintf("%d/%s/%d/", it.Rank, it.Name, it.Value))
		}
	}

	msg := &protocol.TDefaultMessage{Ident: protocol.SM_SENGRANKING}
	data := append(msg.Pack(), encodeTextBody(sb.String())...)
	sess.Send(network.EncodePacket(data))
}

func handleGuildAddMember(sess *network.GateSession, sd *SessionData, body []byte) {
	if sd == nil || sd.Player == nil {
		return
	}

	if sd.Player.GuildID == 0 || sd.Player.GuildRank != int(guild.GUILDRANK_LEADER) {
		sendMessage(sess, protocol.SM_GUILDADDMEMBER_FAIL, 1, 0, 0, 0)
		return
	}

	targetName := strings.TrimRight(string(body), " \x00")
	if targetName == "" {
		sendMessage(sess, protocol.SM_GUILDADDMEMBER_FAIL, 2, 0, 0, 0)
		return
	}

	target := PlayerMgr.GetPlayerByName(targetName)
	if target == nil {
		sendMessage(sess, protocol.SM_GUILDADDMEMBER_FAIL, 2, 0, 0, 0)
		return
	}
	if target.GuildID != 0 {
		sendMessage(sess, protocol.SM_GUILDADDMEMBER_FAIL, 4, 0, 0, 0)
		return
	}

	g := guild.DefaultGuildManager.GetGuild(sd.Player.GuildID)
	if g == nil {
		sendMessage(sess, protocol.SM_GUILDADDMEMBER_FAIL, 1, 0, 0, 0)
		return
	}
	if g.TotalCount >= g.MaxCount {
		sendMessage(sess, protocol.SM_GUILDADDMEMBER_FAIL, 6, 0, 0, 0)
		return
	}

	if !guild.DefaultGuildManager.AddMember(g.ID, targetName, guild.GUILDRANK_NEWBIE, "新会员") {
		sendMessage(sess, protocol.SM_GUILDADDMEMBER_FAIL, 3, 0, 0, 0)
		return
	}

	target.GuildID = g.ID
	target.GuildRank = int(guild.GUILDRANK_NEWBIE)

	logger.Info("Guild add member",
		zap.String("guild", g.Name),
		zap.String("member", targetName),
	)

	sendMessage(sess, protocol.SM_GUILDADDMEMBER_OK, 0, 0, 0, 0)
	if ps := findSession(target); ps != nil {
		sendSystemMessage(ps, "你已加入行会: "+g.Name)
	}
}

func handleGuildDelMember(sess *network.GateSession, sd *SessionData, body []byte) {
	if sd == nil || sd.Player == nil {
		return
	}

	if sd.Player.GuildID == 0 || sd.Player.GuildRank != int(guild.GUILDRANK_LEADER) {
		sendMessage(sess, protocol.SM_GUILDDELMEMBER_FAIL, 1, 0, 0, 0)
		return
	}

	targetName := strings.TrimRight(string(body), " \x00")
	if targetName == "" {
		sendMessage(sess, protocol.SM_GUILDDELMEMBER_FAIL, 2, 0, 0, 0)
		return
	}

	g := guild.DefaultGuildManager.GetGuild(sd.Player.GuildID)
	if g == nil {
		sendMessage(sess, protocol.SM_GUILDDELMEMBER_FAIL, 1, 0, 0, 0)
		return
	}
	if _, exists := g.Members[targetName]; !exists {
		sendMessage(sess, protocol.SM_GUILDDELMEMBER_FAIL, 2, 0, 0, 0)
		return
	}

	if targetName == sd.Player.Name {
		guild.DefaultGuildManager.CancelGuild(g.ID)
		sd.Player.GuildID = 0
		sd.Player.GuildRank = 0
		sendSystemMessage(sess, "行会 "+g.Name+" 已解散")
		sendMessage(sess, protocol.SM_GUILDDELMEMBER_OK, 0, 0, 0, 0)
		return
	}

	if !guild.DefaultGuildManager.DelMember(g.ID, targetName) {
		sendMessage(sess, protocol.SM_GUILDDELMEMBER_FAIL, 4, 0, 0, 0)
		return
	}

	if target := PlayerMgr.GetPlayerByName(targetName); target != nil {
		target.GuildID = 0
		target.GuildRank = 0
		if ps := findSession(target); ps != nil {
			sendSystemMessage(ps, "你已被逐出行会: "+g.Name)
		}
	}

	sendMessage(sess, protocol.SM_GUILDDELMEMBER_OK, 0, 0, 0, 0)
}

func handleSpell(sess *network.GateSession, sd *SessionData, param, tag uint16, recog int32) {
	if sd == nil || sd.Player == nil {
		return
	}

	player := sd.Player
	magicID := uint16(recog)
	targetX := int(param)
	targetY := int(tag)

	logger.Debug("Player cast spell",
		zap.String("player", player.Name),
		zap.Uint16("magic", magicID),
		zap.Int("x", targetX),
		zap.Int("y", targetY),
	)

	if !player.CanCast() {
		sendSystemMessage(sess, "当前状态无法施法")
		return
	}

	if !skill.GetMagicSystem().Cast(player, magicID, targetX, targetY) {
		return
	}

	broadcastSpell(player, magicID, targetX, targetY)
	sendHealth(sess, player)
	triggerMagic(player)
}

func handleGameCommand(player *actor.Player, msg string) bool {
	if player == nil || !strings.HasPrefix(msg, "@") {
		return false
	}

	trimmed := strings.TrimPrefix(msg, "@")
	fields := strings.Fields(trimmed)
	if len(fields) == 0 {
		return false
	}

	if game.DefaultCommandManager.GetCommand(strings.ToUpper(fields[0])) == nil {
		return false
	}

	return game.DefaultCommandManager.Execute(player, trimmed)
}

func handleSay(sess *network.GateSession, sd *SessionData, msg string) {
	if sd == nil || sd.Player == nil {
		return
	}

	if handleGameCommand(sd.Player, msg) {
		return
	}

	if msg == "@drop" {
		testItem := item.NewUserItem(0)
		if testItem != nil {
			testItem.MakeIndex = item.DefaultItemManager.GetNextIndex()
			drop := &item.ItemDrop{
				Item:    testItem,
				MapName: sd.Player.MapName,
				X:       sd.Player.X,
				Y:       sd.Player.Y,
				OwnerID: sd.Player.ID,
				CanPick: true,
			}
			item.DefaultItemManager.AddItem(drop)

			sendItemShow(sess, drop)

			logger.Info("Test item dropped for player", zap.String("player", sd.Player.Name), zap.String("item", testItem.Name))
			sendSystemMessage(sess, "已掉落测试物品: "+testItem.Name)
		}
		return
	}

	if len(msg) > 5 && msg[:5] == "@make" {
		idx := 0
		if len(msg) > 6 {
			fmt.Sscanf(msg[6:], "%d", &idx)
		}
		userItem := item.NewUserItem(idx)
		if userItem != nil {
			userItem.MakeIndex = int32(time.Now().UnixNano())
			actorItem := actor.ToActorItem(userItem)
			if sd.Player.AddItem(actorItem) {
				sendItemUpdate(sess, actorItem)
				sendSystemMessage(sess, "获得物品: "+userItem.Name)
			} else {
				sendSystemMessage(sess, "背包已满!")
			}
		}
		return
	}

	if msg == "@shop" || msg == "@buy" {
		sendGoodsList(sess, sd)
		return
	}

	if msg == "@sell" {
		sendUserSellList(sess, sd)
		return
	}

	logger.Info("Player says",
		zap.String("player", sd.Player.Name),
		zap.String("message", msg),
	)

	triggerSayMsgFilter(sd.Player)

	text := strings.TrimRight(msg, " \x00")
	if text == "" {
		return
	}

	switch text[0] {
	case '!':
		if strings.HasPrefix(text, "!!") {
			if setupCfg.CanShoutMsgLevel > 0 && int(sd.Player.Level) < setupCfg.CanShoutMsgLevel {
				sendSystemMessage(sess, "等级不足，无法使用千里传音!")
				return
			}
			broadcastCry(sd.Player, strings.TrimSpace(text[2:]))
		} else {
			broadcastGuildChat(sd.Player, strings.TrimSpace(text[1:]))
		}
	case '~':
		broadcastGroupChat(sd.Player, strings.TrimSpace(text[1:]))
	case '/':
		handleWhisper(sess, sd.Player, text[1:])
	default:
		broadcastHear(sd.Player, text)
	}
}
