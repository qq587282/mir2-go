package main

import (
	"encoding/binary"
	"fmt"
	"strconv"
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
	broadcastToMapExcept(mapName, x, y, viewRange, data, nil)
}

func broadcastToMapExcept(mapName string, x, y, viewRange int, data []byte, except *actor.Player) {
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
		if except != nil && sd.Player == except {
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

// sendActionStatus 发送客户端动作应答（+GOOD/<tick> 或 +FAIL/<tick>），
// 客户端据此释放 ActionLock 并同步预移动结果。
func sendRawClientMessage(sess *network.GateSession, text string) {
	if sess == nil || text == "" {
		return
	}
	sess.Send(network.EncodeRawPacket([]byte(text)))
}

func sendActionStatus(sess *network.GateSession, ok bool) {
	if sess == nil {
		return
	}
	kind := "GOOD"
	if !ok {
		kind = "FAIL"
	}
	text := fmt.Sprintf("+%s/%d", kind, time.Now().UnixMilli()&0x7fffffff)
	sendRawClientMessage(sess, text)
}

func sendWarriorMode(sess *network.GateSession, tag string) {
	sendRawClientMessage(sess, fmt.Sprintf("%s/%d", tag, time.Now().UnixMilli()&0x7fffffff))
}

func handleWarriorSpell(sess *network.GateSession, player *actor.Player, magicID uint16, targetX, targetY, dir uint16) bool {
	if player == nil || !skill.HasMagic(player, magicID) {
		return false
	}
	magic := skill.DefaultMagicManager.GetMagic(magicID)
	switch magicID {
	case protocol.SKILL_THRUSTING:
		player.UseThrusting = !player.UseThrusting
		if player.UseThrusting {
			sendWarriorMode(sess, "+LNG")
		} else {
			sendWarriorMode(sess, "+ULNG")
		}
		sendActionStatus(sess, true)
		return true
	case protocol.SKILL_BANWOL:
		player.UseHalfMoon = !player.UseHalfMoon
		if player.UseHalfMoon {
			sendWarriorMode(sess, "+WID")
		} else {
			sendWarriorMode(sess, "+UWID")
		}
		sendActionStatus(sess, true)
		return true
	case protocol.SKILL_CROSSHALFMOON:
		player.UseCrsHit = !player.UseCrsHit
		if player.UseCrsHit {
			sendWarriorMode(sess, "+CRS")
		} else {
			sendWarriorMode(sess, "+UCRS")
		}
		sendActionStatus(sess, true)
		return true
	case protocol.SKILL_FIRESWORD:
		cost := int32(7)
		if magic != nil && magic.DefSpell > 0 {
			cost = int32(magic.DefSpell)
		}
		if player.MP < cost {
			sendActionStatus(sess, false)
			return true
		}
		sendWarriorMode(sess, "+FIR")
		sendActionStatus(sess, true)
		return true
	case protocol.SKILL_TWINDRAKEBLADE:
		cost := int32(10)
		if magic != nil && magic.DefSpell > 0 {
			cost = int32(magic.DefSpell)
		}
		if player.MP < cost {
			sendActionStatus(sess, false)
			return true
		}
		sendWarriorMode(sess, "+TWN")
		sendActionStatus(sess, true)
		return true
	case protocol.SKILL_MOOTEBO:
		d := byte(dir & 0x07)
		curMap := getMap(player.MapName)
		if curMap == nil {
			return false
		}
		ox, oy := player.X, player.Y
		for i := 0; i < 2; i++ {
			nx, ny := frontPosition(player.X, player.Y, d)
			if !curMap.CanWalk(nx, ny) {
				break
			}
			player.SetX(nx)
			player.SetY(ny)
		}
		player.SetDirection(d)
		if player.X != ox || player.Y != oy {
			broadcastActorAction(player, protocol.SM_RUSH, uint16(player.X), uint16(player.Y), uint16(d), player.ID)
			syncPlayerView(sess, player, false)
		}
		sendActionStatus(sess, true)
		return true
	}
	return false
}

func sendMoveFail(sess *network.GateSession, player *actor.Player) {
	if sess == nil || player == nil {
		return
	}
	msg := &protocol.TDefaultMessage{
		Recog:  player.ID,
		Ident:  protocol.SM_MOVEFAIL,
		Param:  uint16(player.X),
		Tag:    uint16(player.Y),
		Series: uint16(player.Direction),
	}
	data := append(msg.Pack(), actorCharDescBody(player)...)
	sess.Send(network.EncodePacket(data))
	sendActionStatus(sess, false)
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

	data := make([]byte, 0, protocol.SizeDefaultMessage+32)
	data = append(data, msg.Pack()...)
	data = append(data, actorCharDescBody(mon)...)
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

	data := make([]byte, 0, protocol.SizeDefaultMessage+32)
	data = append(data, msg.Pack()...)
	data = append(data, actorCharDescBody(np)...)
	return data
}

func buildUserNamePacket(recog int32, name string, color uint16) []byte {
	msg := &protocol.TDefaultMessage{
		Recog: recog,
		Ident: protocol.SM_USERNAME,
		Param: color,
	}
	return append(msg.Pack(), encodeTextBody(name)...)
}

const actorViewRange = 12

func viewDistanceOK(ax, ay, bx, by int) bool {
	dx := ax - bx
	if dx < 0 {
		dx = -dx
	}
	dy := ay - by
	if dy < 0 {
		dy = -dy
	}
	return dx <= actorViewRange && dy <= actorViewRange
}

func viewDoorKey(x, y int) uint32 {
	return uint32(uint16(x))<<16 | uint32(uint16(y))
}

func buildItemShowPacket(drop *item.ItemDrop) []byte {
	name, looks := "", uint16(0)
	if attr := item.GetItemByIndex(int(drop.Item.Index)); attr != nil {
		name, looks = attr.Name, attr.Looks
	} else {
		name = drop.Item.Name
	}

	msg := &protocol.TDefaultMessage{
		Ident:  protocol.SM_ITEMSHOW,
		Recog:  drop.MakeIndex,
		Param:  uint16(drop.X),
		Tag:    uint16(drop.Y),
		Series: looks,
	}
	return append(msg.Pack(), encodeTextBody(name)...)
}

func syncPlayerView(sess *network.GateSession, player *actor.Player, reset bool) {
	if sess == nil || player == nil {
		return
	}
	m := getMap(player.MapName)
	if m == nil {
		return
	}

	if reset || player.VisibleActors == nil {
		player.VisibleActors = make(map[int32]struct{})
	}
	if reset || player.VisibleItems == nil {
		player.VisibleItems = make(map[int32]struct{})
	}
	if reset || player.VisibleDoors == nil {
		player.VisibleDoors = make(map[uint32]struct{})
	}

	oldActors := player.VisibleActors
	newActors := make(map[int32]struct{})

	for _, obj := range m.GetPlayers() {
		other, ok := obj.(*actor.Player)
		if !ok || other == nil || other.ID == player.ID || !other.Alive || !viewDistanceOK(other.X, other.Y, player.X, player.Y) {
			continue
		}
		newActors[other.ID] = struct{}{}
		if _, visible := oldActors[other.ID]; reset || !visible {
			sess.Send(network.EncodePacket(buildPlayerAppearPacket(other)))
			sess.Send(network.EncodePacket(buildUserNamePacket(other.ID, other.Name, 0)))
		}
	}

	for _, obj := range m.GetMonsters() {
		mon, ok := obj.(*actor.TMonster)
		if !ok || mon == nil || !mon.Alive || !viewDistanceOK(mon.X, mon.Y, player.X, player.Y) {
			continue
		}
		newActors[mon.ID] = struct{}{}
		if _, visible := oldActors[mon.ID]; reset || !visible {
			sess.Send(network.EncodePacket(buildActorAppearPacket(mon)))
			sess.Send(network.EncodePacket(buildUserNamePacket(mon.ID, mon.Name, 0)))
		}
	}

	for _, obj := range m.GetNPCs() {
		np, ok := obj.(*npc.TNormNpc)
		if !ok || np == nil || !viewDistanceOK(np.X, np.Y, player.X, player.Y) {
			continue
		}
		newActors[np.ID] = struct{}{}
		if _, visible := oldActors[np.ID]; reset || !visible {
			sess.Send(network.EncodePacket(buildNPCAppearPacket(np)))
			sess.Send(network.EncodePacket(buildUserNamePacket(np.ID, np.Name, 0)))
		}
	}

	for _, obj := range m.GetHeroes() {
		hero, ok := obj.(*actor.Hero)
		if !ok || hero == nil || !hero.Alive || !viewDistanceOK(hero.X, hero.Y, player.X, player.Y) {
			continue
		}
		newActors[hero.ID] = struct{}{}
		if _, visible := oldActors[hero.ID]; reset || !visible {
			sendHeroLogon(sess, hero)
		}
	}

	if !reset {
		for id := range oldActors {
			if _, visible := newActors[id]; visible {
				continue
			}
			hide := &protocol.TDefaultMessage{Ident: protocol.SM_DISAPPEAR, Recog: id}
			sess.Send(network.EncodePacket(hide.Pack()))
		}
	}
	player.VisibleActors = newActors

	oldItems := player.VisibleItems
	newItems := make(map[int32]struct{})
	for _, drop := range item.DefaultItemManager.GetMapItems(player.MapName, 0, 0) {
		if drop == nil || drop.Item == nil || !viewDistanceOK(drop.X, drop.Y, player.X, player.Y) {
			continue
		}
		newItems[drop.MakeIndex] = struct{}{}
		if _, visible := oldItems[drop.MakeIndex]; reset || !visible {
			sess.Send(network.EncodePacket(buildItemShowPacket(drop)))
		}
	}
	if !reset {
		for makeIndex := range oldItems {
			if _, visible := newItems[makeIndex]; visible {
				continue
			}
			hide := &protocol.TDefaultMessage{Ident: protocol.SM_ITEMHIDE, Recog: makeIndex}
			sess.Send(network.EncodePacket(hide.Pack()))
		}
	}
	player.VisibleItems = newItems

	oldDoors := player.VisibleDoors
	newDoors := make(map[uint32]struct{})
	for _, cell := range m.GetOpenDoorCells() {
		if !viewDistanceOK(cell[0], cell[1], player.X, player.Y) {
			continue
		}
		key := viewDoorKey(cell[0], cell[1])
		newDoors[key] = struct{}{}
		if _, visible := oldDoors[key]; reset || !visible {
			msg := &protocol.TDefaultMessage{
				Ident: protocol.SM_OPENDOOR_OK,
				Param: uint16(cell[0]),
				Tag:   uint16(cell[1]),
			}
			sess.Send(network.EncodePacket(msg.Pack()))
		}
	}
	if !reset {
		for key := range oldDoors {
			if _, visible := newDoors[key]; visible {
				continue
			}
			x := int(uint16(key >> 16))
			y := int(uint16(key & 0xFFFF))
			msg := &protocol.TDefaultMessage{
				Ident: protocol.SM_CLOSEDOOR,
				Param: uint16(x),
				Tag:   uint16(y),
			}
			sess.Send(network.EncodePacket(msg.Pack()))
		}
	}
	player.VisibleDoors = newDoors
}

func sendMapObjects(sess *network.GateSession, player *actor.Player) {
	syncPlayerView(sess, player, true)
	sendStoreStates(sess, player)
}

var worldTick int64

func processGameTick() {
	actor.GetMonsterGenManager().Process()
	actor.GetMonsterManager().ProcessAll()
	actor.GetHeroManager().ProcessAll()
	pet.GetPetManager().ProcessAll()
	respawnDeadPlayers()
	processTimeRecall()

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
		processMapDoors()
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

func processTimeRecall() {
	now := time.Now()
	for _, p := range PlayerMgr.GetAllPlayers() {
		if p == nil || !p.TimeRecallEnabled || p.TimeRecallAt.IsZero() || now.Before(p.TimeRecallAt) {
			continue
		}
		p.TimeRecallEnabled = false
		if p.TimeRecallMap == "" {
			continue
		}
		if sess := findSession(p); sess != nil {
			spaceMovePlayer(sess, p, p.TimeRecallMap, p.TimeRecallX, p.TimeRecallY, false)
		}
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
			newMapMsg := &protocol.TDefaultMessage{
				Ident:  protocol.SM_NEWMAP,
				Recog:  player.ID,
				Param:  uint16(player.X),
				Tag:    uint16(player.Y),
				Series: 0,
			}
			newMapData := append(newMapMsg.Pack(), encodeTextBody(player.MapName)...)
			sd.Session.Send(network.EncodePacket(newMapData))
			sendCharBaseInfo(sd.Session, player)
			sendHealth(sd.Session, player)
			sendMapInfo(sd.Session, player)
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
	if player == nil {
		return
	}
	effect := uint16(0)
	if magic := skill.DefaultMagicManager.GetMagic(magicID); magic != nil {
		effect = uint16(magic.Effect)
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

	broadcastToMapExcept(player.MapName, player.X, player.Y, 12, data, player)
}

func broadcastMagicFire(player *actor.Player, magicID uint16, targetX, targetY int, target actor.Actor) {
	if player == nil {
		return
	}
	magic := skill.DefaultMagicManager.GetMagic(magicID)
	if magic == nil {
		return
	}
	series := uint16(uint8(magic.EffectType)) | uint16(magic.Effect)<<8
	var targetID int32
	if target != nil {
		targetID = target.GetID()
	}
	msg := &protocol.TDefaultMessage{
		Recog:  player.ID,
		Ident:  protocol.SM_MAGICFIRE,
		Param:  uint16(targetX),
		Tag:    uint16(targetY),
		Series: series,
	}
	var buf [4]byte
	binary.LittleEndian.PutUint32(buf[:], uint32(targetID))
	data := append(msg.Pack(), []byte(protocol.EncodeBuffer(buf[:]))...)
	broadcastToMap(player.MapName, player.X, player.Y, 12, data)
}

func broadcastMagicFireFail(player *actor.Player) {
	if player == nil {
		return
	}
	msg := &protocol.TDefaultMessage{
		Recog: player.ID,
		Ident: protocol.SM_MAGICFIRE_FAIL,
	}
	broadcastToMap(player.MapName, player.X, player.Y, 12, msg.Pack())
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
		body = append(body, []byte(protocol.EncodeBuffer(clientMagic.Pack()))...)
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
	protocol.SetPascalString(pm.MagicName[:], m.MagicName)
	protocol.SetPascalString(pm.Descr[:], m.Description)
	return pm
}

func handleQueryUserName(sess *network.GateSession, targetID int32) {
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

func handleMagicKeyChange(sess *network.GateSession, sd *SessionData, magicID int32, key uint16) {
	if sd == nil || sd.Player == nil {
		return
	}

	for _, m := range sd.Player.MagicList {
		if m != nil && int32(m.MagIdx) == magicID {
			m.Key = byte(key)
			break
		}
	}
}

func handleAdjustBonus(sess *network.GateSession, sd *SessionData, recog int32, body []byte) {
	if sd == nil || sd.Player == nil {
		return
	}

	bonus := protocol.UnpackTNakedAbility(decodeClientBinary(body))
	if bonus == nil {
		return
	}
	if recog < 0 {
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
	hero := player.HeroRecord
	if hero == nil {
		return
	}
	if hero.ID == 0 {
		actor.GetHeroManager().RegisterHero(hero)
	}

	hero.Owner = player
	hero.MapName = player.MapName
	hero.X = player.X
	hero.Y = player.Y
	hero.HomeX = player.X
	hero.HomeY = player.Y
	hero.Alive = true
	hero.RecalculateAbility()
	if hero.HP <= 0 {
		hero.HP = hero.MaxHP
	}
	if hero.MP <= 0 {
		hero.MP = hero.MaxMP
	}
	player.MyHero = hero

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
	if hero.Owner != nil {
		wl.LTag2 = hero.Owner.ID
	}
	msg := &protocol.TDefaultMessage{
		Recog:  hero.ID,
		Ident:  protocol.SM_HEROLOGON,
		Param:  uint16(hero.X),
		Tag:    uint16(hero.Y),
		Series: uint16(hero.Direction),
	}

	data := append(msg.Pack(), []byte(protocol.EncodeBuffer(wl.Pack()))...)
	sess.Send(network.EncodePacket(data))
}

func handleHeroLogout(sess *network.GateSession, sd *SessionData, heroID int32) {
	if sd == nil || sd.Player == nil || sd.Player.MyHero == nil {
		return
	}

	hero := sd.Player.MyHero
	if heroID != 0 && hero.ID != heroID {
		return
	}

	if gm := MapMgr.GetMap(hero.MapName); gm != nil {
		gm.DelHero(hero.ID)
	}
	player := sd.Player
	player.HeroRecord = hero
	player.MyHero = nil

	msg := &protocol.TDefaultMessage{
		Recog: hero.ID,
		Ident: protocol.SM_HEROLOGOUT,
	}
	sess.Send(network.EncodePacket(msg.Pack()))
}

func handleHeroTarget(sess *network.GateSession, sd *SessionData, recog int32, param, tag uint16) {
	if sd == nil || sd.Player == nil || sd.Player.MyHero == nil {
		return
	}

	targetID := recog
	if targetID == 0 {
		if obj := findActorAt(sd.Player.MapName, int(param), int(tag)); obj != nil {
			targetID = obj.GetID()
		}
	}
	if targetID != 0 {
		if target := actor.GetActorByID(targetID); target != nil {
			sd.Player.MyHero.TargetID = targetID
		}
	}
}

// frontPosition 返回角色朝向的相邻格坐标。
func frontPosition(x, y int, dir byte) (int, int) {
	switch dir & 7 {
	case 0:
		return x, y - 1
	case 1:
		return x + 1, y - 1
	case 2:
		return x + 1, y
	case 3:
		return x + 1, y + 1
	case 4:
		return x, y + 1
	case 5:
		return x - 1, y + 1
	case 6:
		return x - 1, y
	default:
		return x - 1, y - 1
	}
}

// findPlayerAt 返回指定地图坐标上的在线玩家。
func findPlayerAt(mapName string, x, y int) *actor.Player {
	m := getMap(mapName)
	if m == nil {
		return nil
	}
	for _, obj := range m.GetPlayers() {
		if p, ok := obj.(*actor.Player); ok && p != nil && p.X == x && p.Y == y {
			return p
		}
	}
	return nil
}

// resolvePosePlayer 按名称查找目标，找不到时取角色正面的玩家。
func resolvePosePlayer(player *actor.Player, name string) *actor.Player {
	if player == nil {
		return nil
	}
	if name != "" {
		if p := actor.FindPlayerByName(name); p != nil {
			return p
		}
	}
	x, y := frontPosition(player.X, player.Y, player.Direction)
	return findPlayerAt(player.MapName, x, y)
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
	sendDelItem(sess, bagItem)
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

	sendMessage(sess, protocol.SM_TAKEBACKSTORAGEITEM_OK, 0, 0, 0, makeIndex)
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

func sendDealRemoteAddItem(sess *network.GateSession, itemObj *actor.TItem) {
	if sess == nil || itemObj == nil {
		return
	}
	body := clientItemBody(itemObj)
	if body == nil {
		return
	}
	msg := &protocol.TDefaultMessage{Ident: protocol.SM_DEALREMOTEADDITEM, Series: 1}
	data := append(msg.Pack(), body...)
	sess.Send(network.EncodePacket(data))
}

func sendDealRemoteDelItem(sess *network.GateSession, itemObj *actor.TItem) {
	if sess == nil || itemObj == nil {
		return
	}
	body := clientItemBody(itemObj)
	if body == nil {
		return
	}
	msg := &protocol.TDefaultMessage{Ident: protocol.SM_DEALREMOTEDELITEM, Series: 1}
	data := append(msg.Pack(), body...)
	sess.Send(network.EncodePacket(data))
}

func handleDealTry(sess *network.GateSession, sd *SessionData, body []byte) {
	if sd == nil || sd.Player == nil {
		return
	}

	targetName := strings.TrimSpace(decodeClientText(body))
	target := resolvePosePlayer(sd.Player, targetName)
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

func handleDealAddItem(sess *network.GateSession, sd *SessionData, makeIndex int32, body []byte) {
	if sd == nil || sd.Player == nil {
		return
	}

	trade, ok := sd.Player.TradeInfo.(*actor.TTradeInfo)
	if !ok || trade == nil {
		sendMessage(sess, protocol.SM_DEALADDITEM_FAIL, 0, 0, 0, 0)
		return
	}

	itemName := strings.TrimSpace(decodeClientText(body))
	var bagItem *actor.TItem
	for _, it := range sd.Player.BagItems {
		if it != nil && it.MakeIndex == makeIndex {
			bagItem = it
			break
		}
	}
	if bagItem != nil && itemName != "" {
		if attr := item.GetItemByIndex(int(bagItem.Index)); attr != nil && !strings.EqualFold(attr.Name, itemName) {
			bagItem = nil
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

func handleDealDelItem(sess *network.GateSession, sd *SessionData, makeIndex int32, body []byte) {
	if sd == nil || sd.Player == nil {
		return
	}

	trade, ok := sd.Player.TradeInfo.(*actor.TTradeInfo)
	if !ok || trade == nil {
		sendMessage(sess, protocol.SM_DEALDELITEM_FAIL, 0, 0, 0, 0)
		return
	}

	itemName := strings.TrimSpace(decodeClientText(body))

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

	if tradeItem != nil && itemName != "" {
		if attr := item.GetItemByIndex(int(tradeItem.Index)); attr != nil && !strings.EqualFold(attr.Name, itemName) {
			sendMessage(sess, protocol.SM_DEALDELITEM_FAIL, 0, 0, 0, 0)
			return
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

func handleDealChgGold(sess *network.GateSession, sd *SessionData, gold int32) {
	if sd == nil || sd.Player == nil {
		return
	}

	trade, ok := sd.Player.TradeInfo.(*actor.TTradeInfo)
	if !ok || trade == nil {
		sendMessage(sess, protocol.SM_DEALCHGGOLD_FAIL, 0, 0, 0, 0)
		return
	}

	if err := actor.DefaultTradeManager.AddGold(trade, sd.Player, gold); err != nil {
		sendMessage(sess, protocol.SM_DEALCHGGOLD_FAIL,
			uint16(sd.Player.Gold&0xFFFF), uint16((sd.Player.Gold>>16)&0xFFFF), 0, tradeGoldFor(trade, sd.Player))
		return
	}

	dealGold := tradeGoldFor(trade, sd.Player)
	sendMessage(sess, protocol.SM_DEALCHGGOLD_OK,
		uint16(sd.Player.Gold&0xFFFF), uint16((sd.Player.Gold>>16)&0xFFFF), 0, dealGold)
	if partner := sd.Player.GetTradePartner(); partner != nil {
		if ps := findSession(partner); ps != nil {
			sendMessage(ps, protocol.SM_DEALREMOTECHGGOLD, 0, 0, 0, dealGold)
		}
	}
}

func tradeGoldFor(trade *actor.TTradeInfo, player *actor.Player) int32 {
	if trade == nil || player == nil {
		return 0
	}
	if player == trade.Player2 {
		return trade.Player2Gold
	}
	return trade.Player1Gold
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

	g.Notice = strings.TrimSpace(decodeClientText(body))
	saveAllGuilds()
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

	g := guild.DefaultGuildManager.GetGuild(sd.Player.GuildID)
	if g == nil {
		sendMessage(sess, protocol.SM_GUILDRANKUPDATE_FAIL, 0, 0, 0, -1)
		return
	}

	currentRank := 0
	currentName := ""
	for _, line := range strings.Split(decodeClientText(body), "\r") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "#") {
			parts := strings.SplitN(line[1:], " ", 2)
			rank, err := strconv.Atoi(strings.TrimSpace(parts[0]))
			if err != nil {
				currentRank = 0
				continue
			}
			currentRank = rank
			if len(parts) > 1 {
				currentName = strings.Trim(strings.TrimSpace(parts[1]), "<> ")
			}
			continue
		}
		if currentRank <= 0 {
			continue
		}
		for _, name := range strings.FieldsFunc(line, func(r rune) bool {
			return r == ' ' || r == ',' || r == '\t'
		}) {
			if m := g.Members[name]; m != nil {
				m.Rank = guild.GuildRank(currentRank)
				if currentName != "" {
					m.RankName = currentName
				}
			}
		}
	}
	saveAllGuilds()
	handleGuildMemberList(sess, sd)
}

func frontTargetID(player *actor.Player) int32 {
	if player == nil {
		return 0
	}
	fx, fy := frontPosition(player.X, player.Y, player.Direction)
	if obj := findActorAt(player.MapName, fx, fy); obj != nil {
		return obj.GetID()
	}
	return 0
}

func handleHit(sess *network.GateSession, sd *SessionData, x, y, dir uint16) {
	if sd == nil || sd.Player == nil {
		return
	}

	sd.Player.SetDirection(byte(dir & 0x07))
	broadcastMessage(sd.Player, protocol.SM_HIT, x, y, dir&0x07, sd.Player.ID)
	if targetID := frontTargetID(sd.Player); targetID != 0 {
		attackTarget(sd.Player, targetID)
	}
	sendActionStatus(sess, true)
}

var skillHitMessages = map[uint16]uint16{
	protocol.CM_HEAVYHIT:       protocol.SM_HEAVYHIT,
	protocol.CM_BIGHIT:         protocol.SM_BIGHIT,
	protocol.CM_POWERHIT:       protocol.SM_POWERHIT,
	protocol.CM_FATALHIT:       protocol.SM_FATALHIT,
	protocol.CM_MANAHIT:        protocol.SM_MANAHIT,
	protocol.CM_LONGHIT:        protocol.SM_LONGHIT,
	protocol.CM_WIDEHIT:        protocol.SM_WIDEHIT,
	protocol.CM_FIREHIT:        protocol.SM_FIREHIT,
	protocol.CM_CRSHIT:         protocol.SM_CRSHIT,
	protocol.CM_DOUBLESLASHHIT: protocol.SM_DOUBLESLASHHIT,
	protocol.CM_TWINHIT:        protocol.SM_TWINHIT,
	protocol.CM_PHHIT:          protocol.SM_PKHIT,
	protocol.CM_PKHIT:          protocol.SM_PKHIT,
	protocol.CM_KTHIT:          protocol.SM_KTHIT,
	protocol.CM_ZRJFHIT:        protocol.SM_ZRJFHIT,
	protocol.CM_60HIT:          protocol.SM_60HIT,
	protocol.CM_61HIT:          protocol.SM_61HIT,
	protocol.CM_62HIT:          protocol.SM_62HIT,
	protocol.CM_63HIT:          protocol.SM_63HIT,
	protocol.CM_64HIT:          protocol.SM_64HIT,
	protocol.CM_65HIT:          protocol.SM_65HIT,
	protocol.CM_100HIT:         protocol.SM_100HIT,
	protocol.CM_101HIT:         protocol.SM_101HIT,
	protocol.CM_102HIT:         protocol.SM_102HIT,
	protocol.CM_103HIT:         protocol.SM_103HIT,
}

func handleSkillHit(sess *network.GateSession, sd *SessionData, ident, x, y, dir uint16) {
	if sd == nil || sd.Player == nil {
		return
	}

	smIdent, ok := skillHitMessages[ident]
	if !ok {
		smIdent = protocol.SM_HIT
	}

	sd.Player.SetDirection(byte(dir & 0x07))
	broadcastMessage(sd.Player, smIdent, x, y, dir&0x07, sd.Player.ID)

	targetID := frontTargetID(sd.Player)
	if attackMeleeSkill(sd.Player, ident, uint16(targetID)) {
		sendActionStatus(sess, true)
		return
	}
	if targetID != 0 {
		attackTarget(sd.Player, targetID)
	}
	sendActionStatus(sess, true)
}

func handleSitDown(sess *network.GateSession, sd *SessionData, x, y, dir uint16) {
	if sd == nil || sd.Player == nil {
		return
	}
	sd.Player.SetDirection(byte(dir & 0x07))
	broadcastMessage(sd.Player, protocol.SM_SITDOWN, x, y, dir&0x07, sd.Player.ID)
	sendActionStatus(sess, true)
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
		if m := getMap(player.MapName); m != nil {
			m.OpenDoor(x, y)
		}
		msg := &protocol.TDefaultMessage{
			Ident: protocol.SM_OPENDOOR_OK,
			Param: param,
			Tag:   tag,
		}
		broadcastToMap(player.MapName, x, y, 12, msg.Pack())
		return
	}

	if m := getMap(player.MapName); m != nil && m.OpenDoor(x, y) {
		msg := &protocol.TDefaultMessage{
			Ident: protocol.SM_OPENDOOR_OK,
			Param: param,
			Tag:   tag,
		}
		broadcastToMap(player.MapName, x, y, 12, msg.Pack())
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
	data := append(msg.Pack(), []byte(protocol.EncodeBuffer(body))...)
	sess.Send(network.EncodePacket(data))
}

func handleGetRanking(sess *network.GateSession, sd *SessionData, recog int32, param, tag uint16, self bool) {
	rankingType := ranking.RankingType(param)
	_ = recog
	_ = tag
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

	targetName := strings.TrimSpace(decodeClientText(body))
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
	target.CastleType = playerCastleType(target)
	saveAllGuilds()

	logger.Info("Guild add member",
		zap.String("guild", g.Name),
		zap.String("member", targetName),
	)

	sendMessage(sess, protocol.SM_GUILDADDMEMBER_OK, 0, 0, 0, 0)
	if ps := findSession(target); ps != nil {
		sendSystemMessage(ps, "你已加入行会: "+g.Name)
		sendUserCastle(ps, target.CastleType)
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

	targetName := strings.TrimSpace(decodeClientText(body))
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
	saveAllGuilds()

	if target := PlayerMgr.GetPlayerByName(targetName); target != nil {
		target.GuildID = 0
		target.GuildRank = 0
		target.CastleType = 0
		if ps := findSession(target); ps != nil {
			sendSystemMessage(ps, "你已被逐出行会: "+g.Name)
			sendUserCastle(ps, target.CastleType)
		}
	}

	sendMessage(sess, protocol.SM_GUILDDELMEMBER_OK, 0, 0, 0, 0)
}

func handleSpell(sess *network.GateSession, sd *SessionData, param, tag, series uint16, recog int32) {
	if sd == nil || sd.Player == nil {
		return
	}

	player := sd.Player
	magicID := tag
	targetX := int(xFromRecog(recog))
	targetY := int(yFromRecog(recog))
	targetID := int32(uint32(param) | uint32(series)<<16)
	var targetActor actor.Actor
	if targetID != 0 {
		targetActor = findActorAnywhere(player.MapName, targetID)
		if targetActor != nil {
			targetX, targetY = targetActor.GetX(), targetActor.GetY()
		}
	}
	if targetActor == nil {
		targetActor = findActorAt(player.MapName, targetX, targetY)
	}

	logger.Debug("Player cast spell",
		zap.String("player", player.Name),
		zap.Uint16("magic", magicID),
		zap.Int("x", targetX),
		zap.Int("y", targetY),
		zap.Int32("target", targetID),
	)

	if !player.CanCast() {
		sendSystemMessage(sess, "当前状态无法施法")
		broadcastMagicFireFail(player)
		sendActionStatus(sess, false)
		return
	}

	if handleWarriorSpell(sess, player, magicID, uint16(targetX), uint16(targetY), uint16(targetX&0x07)) {
		return
	}

	if !skill.GetMagicSystem().Cast(player, magicID, targetX, targetY) {
		broadcastMagicFireFail(player)
		sendActionStatus(sess, false)
		return
	}

	broadcastSpell(player, magicID, targetX, targetY)
	broadcastMagicFire(player, magicID, targetX, targetY, targetActor)
	sendHealth(sess, player)
	triggerMagic(player)
	sendActionStatus(sess, true)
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

func processMapDoors() {
	now := time.Now()
	for _, m := range MapMgr.GetAllMaps() {
		for _, change := range m.ProcessDoors(now) {
			if len(change.Cells) == 0 {
				continue
			}
			x, y := change.Cells[0][0], change.Cells[0][1]
			msg := &protocol.TDefaultMessage{
				Ident: protocol.SM_CLOSEDOOR,
				Param: uint16(x),
				Tag:   uint16(y),
			}
			broadcastToMap(m.MapName, x, y, 12, msg.Pack())
		}
	}
}
