package main

import (
	"fmt"
	"strconv"
	"strings"
)

// SetEffect adds or replaces the line of an active effect (poison, strength...).
func (b *BattleUI) SetEffect(key, text string) {
	if _, ok := b.effects[key]; !ok {
		b.effectOrder = append(b.effectOrder, key)
	}
	b.effects[key] = text
	b.refreshEffects()
}

// RemoveEffect removes the line of an effect that is over.
func (b *BattleUI) RemoveEffect(key string) {
	if _, ok := b.effects[key]; !ok {
		return
	}
	delete(b.effects, key)
	for i, k := range b.effectOrder {
		if k == key {
			b.effectOrder = append(b.effectOrder[:i], b.effectOrder[i+1:]...)
			break
		}
	}
	b.refreshEffects()
}

// ClearEffects removes every effect line (start and end of a fight).
func (b *BattleUI) ClearEffects() {
	b.effects = map[string]string{}
	b.effectOrder = nil
	b.refreshEffects()
}

func (b *BattleUI) refreshEffects() {
	lines := make([]string, 0, len(b.effectOrder))
	for _, k := range b.effectOrder {
		lines = append(lines, b.effects[k])
	}
	b.effectsLog.SetText(strings.Join(lines, "\n"))
}

// HandleEffectEvt parses "EVT <NAME> : <amount> <target> <stat> during <N> turns"
// and updates the matching line. A line is removed when 0 turns are left.
func (b *BattleUI) HandleEffectEvt(raw string) {
	fields := strings.Fields(raw)
	sep := -1
	for i, f := range fields {
		if f == ":" {
			sep = i
			break
		}
	}
	if sep < 2 || len(fields) < sep+6 {
		return
	}
	name := strings.ToUpper(strings.Join(fields[1:sep], " "))
	amount := strings.TrimLeft(fields[sep+1], "+-")
	target := fields[sep+2]
	turns, err := strconv.Atoi(fields[sep+5])
	if err != nil {
		return
	}

	var key, text string
	switch name {
	case "BEER", "POISON", "POISON POTION":
		if target == "npc" {
			key = "poison_npc"
			text = fmt.Sprintf("Poison: %s loses %s HP per turn (%d turns left)", b.targetNPC, amount, turns)
		} else {
			key = "poison_player"
			text = fmt.Sprintf("Poison: you lose %s HP per turn (%d turns left)", amount, turns)
		}
	case "SWORD", "STRENGTH", "STRENGTH POTION":
		key = "strength"
		text = fmt.Sprintf("Strength: +%s attack (%d turns left)", amount, turns)
	case "HEALTH", "HEALTH POTION":
		key = "health"
		text = fmt.Sprintf("Regeneration: +%s HP per turn (%d turns left)", amount, turns)
	default:
		return
	}

	if turns <= 0 {
		b.RemoveEffect(key)
		return
	}
	b.SetEffect(key, text)
}
