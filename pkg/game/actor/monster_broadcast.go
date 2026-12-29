package actor

import (
	"encoding/binary"
	"strconv"

	"github.com/mir2go/mir2/pkg/game/item"
	"github.com/mir2go/mir2/pkg/protocol"
)

// SendPacketToMap sends an unencoded client packet (TDefaultMessage + body)
// to every player on the given map within the given view range.
// It is implemented by the server layer (cmd/m2server).
var SendPacketToMap func(mapName string, x, y, viewRange int, data []byte)

// SendPacketToActor sends an unencoded client packet to a single player.
var SendPacketToActor func(player *Player, data []byte)

const defaultViewRange = 12

func (o *BaseObject) viewRange() int {
	if o.ViewRange > 0 {
		return o.ViewRange
	}
	return defaultViewRange
}

func (m *TMonster) broadcast(ident uint16, param, tag, series uint16, body []byte) {
	if SendPacketToMap == nil || m.MapName == "" {
		return
	}

	msg := &protocol.TDefaultMessage{
		Recog:  m.ID,
		Ident:  ident,
		Param:  param,
		Tag:    tag,
		Series: series,
	}

	data := make([]byte, 0, protocol.SizeDefaultMessage+len(body))
	data = append(data, msg.Pack()...)
	data = append(data, body...)
	SendPacketToMap(m.MapName, m.X, m.Y, m.viewRange(), data)
}

func (m *TMonster) BroadcastAppear() {
	m.broadcast(protocol.SM_TURN, uint16(m.X), uint16(m.Y), uint16(m.Direction), m.GetCharDesc().Pack())
}

func (m *TMonster) BroadcastWalk(x, y int, dir byte) {
	m.broadcast(protocol.SM_WALK, uint16(x), uint16(y), uint16(dir), m.GetCharDesc().Pack())
}

func (m *TMonster) BroadcastRun(x, y int, dir byte) {
	m.broadcast(protocol.SM_RUN, uint16(x), uint16(y), uint16(dir), m.GetCharDesc().Pack())
}

func (m *TMonster) BroadcastHit(x, y int, dir byte) {
	m.broadcast(protocol.SM_HIT, uint16(x), uint16(y), uint16(dir), nil)
}

func (m *TMonster) BroadcastStruck(damage int32) {
	m.broadcastStruck(protocol.SM_STRUCK, m.ID, damage, m.HP, m.MP, m.MaxHP)
}

func (m *TMonster) broadcastStruck(ident uint16, recog int32, damage, hp, mp, maxHP int32) {
	if SendPacketToMap == nil || m.MapName == "" {
		return
	}

	wl := &protocol.TMessageBodyWL{
		LParam1: m.GetFeature(),
		LParam2: 0,
		LTag1:   0,
		LTag2:   0,
	}
	health := &protocol.THealth{
		HP:    hp,
		MP:    mp,
		MaxHP: maxHP,
	}

	body := make([]byte, 0, 16+1+12)
	body = append(body, wl.Pack()...)
	body = append(body, '/')
	body = append(body, health.Pack()...)

	msg := &protocol.TDefaultMessage{
		Recog:  recog,
		Ident:  ident,
		Param:  0,
		Tag:    uint16(uint32(damage) & 0xFFFF),
		Series: uint16((uint32(damage) >> 16) & 0xFFFF),
	}

	data := make([]byte, 0, protocol.SizeDefaultMessage+len(body))
	data = append(data, msg.Pack()...)
	data = append(data, body...)
	SendPacketToMap(m.MapName, m.X, m.Y, m.viewRange(), data)
}

func (m *TMonster) BroadcastDeath() {
	m.broadcast(protocol.SM_DEATH, uint16(m.X), uint16(m.Y), uint16(m.Direction), m.GetCharDesc().Pack())
}

func (m *TMonster) BroadcastSpell(skillID uint16, x, y int) {
	if SendPacketToMap == nil || m.MapName == "" {
		return
	}

	msg := &protocol.TDefaultMessage{
		Recog: m.ID,
		Ident: protocol.SM_SPELL,
		Param: uint16(x),
		Tag:   uint16(y),
	}

	data := make([]byte, 0, protocol.SizeDefaultMessage+4)
	data = append(data, msg.Pack()...)
	data = append(data, []byte(strconv.Itoa(int(skillID)))...)
	SendPacketToMap(m.MapName, m.X, m.Y, m.viewRange(), data)
}

func (m *TMonster) BroadcastDisappear() {
	m.broadcast(protocol.SM_DISAPPEAR, 0, 0, 0, nil)
}

func (h *Hero) broadcast(ident uint16, param, tag, series uint16, body []byte) {
	if SendPacketToMap == nil || h.MapName == "" {
		return
	}

	msg := &protocol.TDefaultMessage{
		Recog:  h.ID,
		Ident:  ident,
		Param:  param,
		Tag:    tag,
		Series: series,
	}

	data := make([]byte, 0, protocol.SizeDefaultMessage+len(body))
	data = append(data, msg.Pack()...)
	data = append(data, body...)
	SendPacketToMap(h.MapName, h.X, h.Y, h.viewRange(), data)
}

func (h *Hero) BroadcastAppear() {
	h.broadcast(protocol.SM_TURN, uint16(h.X), uint16(h.Y), uint16(h.Direction), h.GetCharDesc().Pack())
}

func (h *Hero) BroadcastRun(x, y int, dir byte) {
	h.broadcast(protocol.SM_RUN, uint16(x), uint16(y), uint16(dir), h.GetCharDesc().Pack())
}

func (h *Hero) BroadcastHit(x, y int, dir byte) {
	h.broadcast(protocol.SM_HIT, uint16(x), uint16(y), uint16(dir), nil)
}

func (h *Hero) BroadcastStruck(damage int32) {
	if SendPacketToMap == nil || h.MapName == "" {
		return
	}

	wl := &protocol.TMessageBodyWL{
		LParam1: h.GetFeature(),
		LParam2: h.Status,
	}
	health := &protocol.THealth{
		HP:    h.HP,
		MP:    h.MP,
		MaxHP: h.MaxHP,
	}

	body := make([]byte, 0, 16+1+12)
	body = append(body, wl.Pack()...)
	body = append(body, '/')
	body = append(body, health.Pack()...)

	msg := &protocol.TDefaultMessage{
		Recog:  h.ID,
		Ident:  protocol.SM_STRUCK,
		Param:  0,
		Tag:    uint16(uint32(damage) & 0xFFFF),
		Series: uint16((uint32(damage) >> 16) & 0xFFFF),
	}

	data := make([]byte, 0, protocol.SizeDefaultMessage+len(body))
	data = append(data, msg.Pack()...)
	data = append(data, body...)
	SendPacketToMap(h.MapName, h.X, h.Y, h.viewRange(), data)
}

func (p *Player) SendWinExp(exp uint32) {
	if SendPacketToActor == nil {
		return
	}

	msg := &protocol.TDefaultMessage{
		Ident: protocol.SM_WINEXP,
		Recog: int32(p.Ability.Exp),
		Param: uint16(exp & 0xFFFF),
		Tag:   uint16((exp >> 16) & 0xFFFF),
	}
	SendPacketToActor(p, msg.Pack())
}

func (p *Player) SendGoldChanged() {
	if SendPacketToActor == nil {
		return
	}

	body := make([]byte, 4)
	binary.LittleEndian.PutUint32(body, uint32(p.Gold))

	msg := &protocol.TDefaultMessage{Ident: protocol.SM_GOLDCHANGED}
	data := append(msg.Pack(), body...)
	SendPacketToActor(p, data)
}

func (p *Player) BroadcastStruck(damage int32) {
	if SendPacketToMap == nil || p.MapName == "" {
		return
	}

	wl := &protocol.TMessageBodyWL{
		LParam1: p.GetFeature(),
		LParam2: p.Status,
		LTag1:   0,
		LTag2:   0,
	}
	health := &protocol.THealth{
		HP:    p.HP,
		MP:    p.MP,
		MaxHP: p.MaxHP,
	}

	body := make([]byte, 0, 16+1+12)
	body = append(body, wl.Pack()...)
	body = append(body, '/')
	body = append(body, health.Pack()...)

	msg := &protocol.TDefaultMessage{
		Recog:  p.ID,
		Ident:  protocol.SM_STRUCK,
		Param:  0,
		Tag:    uint16(uint32(damage) & 0xFFFF),
		Series: uint16((uint32(damage) >> 16) & 0xFFFF),
	}

	data := make([]byte, 0, protocol.SizeDefaultMessage+len(body))
	data = append(data, msg.Pack()...)
	data = append(data, body...)
	SendPacketToMap(p.MapName, p.X, p.Y, p.viewRange(), data)
}

func BroadcastItemShow(drop *item.ItemDrop) {
	if SendPacketToMap == nil || drop == nil {
		return
	}

	protoItem := TItemToProtocolTUserItem(ToActorItem(drop.Item))
	if protoItem == nil {
		return
	}

	itemData := protoItem.Pack()
	data := make([]byte, 4+len(itemData))
	data[0] = byte(drop.X & 0xFF)
	data[1] = byte((drop.X >> 8) & 0xFF)
	data[2] = byte(drop.Y & 0xFF)
	data[3] = byte((drop.Y >> 8) & 0xFF)
	copy(data[4:], itemData)

	msg := &protocol.TDefaultMessage{
		Ident: protocol.SM_ITEMSHOW,
	}

	packet := make([]byte, 0, protocol.SizeDefaultMessage+len(data))
	packet = append(packet, msg.Pack()...)
	packet = append(packet, data...)
	SendPacketToMap(drop.MapName, drop.X, drop.Y, defaultViewRange, packet)
}

func BroadcastItemHide(drop *item.ItemDrop) {
	if SendPacketToMap == nil || drop == nil {
		return
	}

	msg := &protocol.TDefaultMessage{
		Ident: protocol.SM_ITEMHIDE,
	}
	data := make([]byte, 4)
	data[0] = byte(drop.X & 0xFF)
	data[1] = byte((drop.X >> 8) & 0xFF)
	data[2] = byte(drop.Y & 0xFF)
	data[3] = byte((drop.Y >> 8) & 0xFF)

	packet := make([]byte, 0, protocol.SizeDefaultMessage+len(data))
	packet = append(packet, msg.Pack()...)
	packet = append(packet, data...)
	SendPacketToMap(drop.MapName, drop.X, drop.Y, defaultViewRange, packet)
}
