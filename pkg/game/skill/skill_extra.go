package skill

import "github.com/mir2go/mir2/pkg/protocol"

// LoadExtendedMagics 注册默认魔法表中未包含的常用技能（数据来自 Magic 表时可覆盖）。
func (mm *MagicManager) LoadExtendedMagics() {
	if mm == nil {
		return
	}

	extended := []*TMagic{
		{MagicID: protocol.SKILL_SKELLETON, MagicName: "召唤骷髅", EffectType: EFFECT_NONE, Spell: 35, Power: 0},
		{MagicID: protocol.SKILL_SINSU, MagicName: "召唤神兽", EffectType: EFFECT_NONE, Spell: 60, Power: 0},
		{MagicID: protocol.SKILL_SUMMONHOLYDEVA, MagicName: "召唤月灵", EffectType: EFFECT_NONE, Spell: 70, Power: 0},
		{MagicID: protocol.SKILL_BIGHEALLING, MagicName: "群体治疗", EffectType: EFFECT_NONE, Spell: 45, Power: 40, MaxPower: 80},
		{MagicID: protocol.SKILL_CLOAK, MagicName: "隐身术", EffectType: EFFECT_NONE, Spell: 40, Power: 0},
		{MagicID: protocol.SKILL_BIGCLOAK, MagicName: "高级隐身", EffectType: EFFECT_NONE, Spell: 55, Power: 0},
		{MagicID: protocol.SKILL_LIONROAR, MagicName: "狮子吼", EffectType: EFFECT_NONE, Spell: 35, Power: 30},
		{MagicID: protocol.SKILL_MOOTEBO, MagicName: "野蛮冲撞", EffectType: EFFECT_NONE, Spell: 30, Power: 40},
		{MagicID: protocol.SKILL_RAGE, MagicName: "战意", EffectType: EFFECT_NONE, Spell: 30, Power: 0},
		{MagicID: protocol.SKILL_MAGICBOOSTER, MagicName: "魔法强化", EffectType: EFFECT_NONE, Spell: 35, Power: 0},
		{MagicID: protocol.SKILL_ULTIMATEENHANCER, MagicName: "终极强化", EffectType: EFFECT_NONE, Spell: 45, Power: 0},
		{MagicID: protocol.SKILL_SHOWHP, MagicName: "展现弱点", EffectType: EFFECT_NONE, Spell: 15, Power: 0},
		{MagicID: protocol.SKILL_AEGISSHIELD, MagicName: "护身盾", EffectType: EFFECT_NONE, Spell: 40, Power: 0},
		{MagicID: protocol.SKILL_PROTECTIONFIELD, MagicName: "防护领域", EffectType: EFFECT_NONE, Spell: 50, Power: 0},
		{MagicID: protocol.SKILL_METEORSTRIKE, MagicName: "流星火雨", EffectType: EFFECT_FIRE, Spell: 60, Power: 90, MaxPower: 140},
		{MagicID: protocol.SKILL_SUPERFIRECROSS, MagicName: "超级火十字", EffectType: EFFECT_FIRE, Spell: 55, Power: 80, MaxPower: 120},
		{MagicID: protocol.SKILL_GROUPFIREBALL, MagicName: "群体火球", EffectType: EFFECT_FIRE, Spell: 50, Power: 70, MaxPower: 110},
		{MagicID: protocol.SKILL_FLAMEFIELD, MagicName: "火域", EffectType: EFFECT_FIRE, Spell: 48, Power: 60, MaxPower: 100},
	}

	for _, m := range extended {
		if _, exists := mm.MagicList[m.MagicID]; exists {
			continue
		}
		mm.MagicList[m.MagicID] = m
	}
}
