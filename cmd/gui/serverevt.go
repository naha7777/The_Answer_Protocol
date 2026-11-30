package main

// /===========================================\
// |				  Import				   |
// \===========================================/

import (
	"fmt"
	"strconv"
	"strings"
	"the_answer_protocol/client"
	"time"

	"fyne.io/fyne/v2"
)

func ServerResponseEVT(msg client.Message, player *Player, data *Data) {
	var err error
	m := strings.Split(msg.Raw, " ")
	if len(m) == 3 && msg.Raw == "EVT PLAYER DEATH" {
		Popup(data.w, "You are DEAD !!!")
		data.battleUI.EndFight()
		data.battleUI.SetButtonsEnabled(false)
		time.AfterFunc(3*time.Second, func() {
			fyne.Do(func() {
				player.currentHP = player.maxHP
				Popup(data.w, "You had respawned")
				data.w.SetContent(data.gameContent)
				data.conn.Send("LOOK")
				data.conn.Send("INVENTORY")
				data.conn.Send("STATUS")
			})
		})
	}
	if len(m) == 2 && strings.HasPrefix(m[1], "dead=") {
		deathName := strings.TrimPrefix(m[1], "dead=")
		data.chat.Receive("Global", "Game", deathName+" is dead !")
	}
	if len(m) >= 5 && m[2] == "CHAT" {
		parts := strings.SplitN(msg.Rest, " ", 4)
		if len(parts) == 4 {
			scope, username, message := parts[0], parts[2], parts[3]
			data.chat.Receive(scope, username, message)
		}
	}
	if len(m) >= 3 {
		switch strings.ToUpper(m[1]) {
		case "GROUP":
			switch m[2] {
			case "INVITE":
				if len(m) >= 4 {
					confirmGroup(data.w, []string{m[3], m[2]}, func() {
						data.conn.Send("GROUP JOIN " + m[3])
					})
				}
			case "JOIN", "LEAVE":
				data.conn.Send("INFO_GROUP")
			}
		case "ROOM":
			switch m[2] {
			case "ENTER":
				player.room.nb_players += 1
			case "LEAVE":
				player.room.nb_players -= 1
			}
			data.conn.Send("LOOK")
		case "NPC":
			switch m[2] {
			case "DEAD":
				data.conn.Send("LOOK")
			case "FLEE,":
				npcID := strings.Split(msg.Rest, "=")
				npcMsg := ""
				if len(npcID) >= 2 {
					npcMsg = data.battleUI.targetNPC + " fled"
					Popup(data.w, npcMsg)
				}
				data.battleUI.EndFight()
				data.battleUI.SetButtonsEnabled(false)
				time.AfterFunc(3*time.Second, func() {
					fyne.Do(func() {
						data.w.SetContent(data.gameContent)
						data.conn.Send("LOOK")
					})
				})
			case "ATTACK":
				data.battleUI.npcAttack = true
			case "REGENERATION":
				data.battleUI.npcLog.SetText(fmt.Sprintf("%s has regenerated", data.battleUI.targetNPC))
			}
		case "BEER", "SWORD", "POISON", "STRENGTH", "HEALTH":
			data.battleUI.HandleEffectEvt(msg.Raw)
		// case "BEER":
		// 	raw := strings.TrimPrefix(msg.Rest, "EVT BEER : ")
		// 	message := strings.Split(raw, " ")
		// 	data.battleUI.playerLog.SetText(fmt.Sprintf("You lost %s health points because of the beer. Alcohol is harmful...", message[0]))
		// case "SWORD":
		// 	raw := strings.TrimPrefix(msg.Rest, "EVT SWORD : ")
		// 	message := strings.Split(raw, " ")
		// 	data.battleUI.playerLog.SetText(fmt.Sprintf("You earned %s strength's points over %s turns", message[0], message[4]))
		// case "POISON":
		// 	if m[3] == "POTION" {
		// 		raw := strings.TrimPrefix(msg.Rest, "EVT POISON POTION : ")
		// 		message := strings.Split(raw, " ")
		// 		data.battleUI.playerLog.SetText(fmt.Sprintf("Because of the poison, you lost %s health's points over %s turns", message[0], message[4]))
		// 	} else {
		// 		raw := strings.TrimPrefix(msg.Rest, "EVT POISON : ")
		// 		message := strings.Split(raw, " ")
		// 		data.battleUI.playerLog.SetText(fmt.Sprintf("Because of the poison, %s lost %s health's points over %s turns", data.battleUI.targetNPC, message[0], message[4]))
		// 	}
		// case "STRENGTH":
		// 	if m[3] == "POTION" {
		// 		raw := strings.TrimPrefix(msg.Rest, "EVT Strength POTION : ")
		// 		message := strings.Split(raw, " ")
		// 		data.battleUI.playerLog.SetText(fmt.Sprintf("Thanks to the strength's potion, you gain %s strength's points over %s turns", message[0], message[4]))
		// 	} else {
		// 		raw := strings.TrimPrefix(msg.Rest, "EVT Strength : ")
		// 		message := strings.Split(raw, " ")
		// 		data.battleUI.playerLog.SetText(fmt.Sprintf("Thanks to the strength's potion, you gain %s strength's points over %s turns", message[0], message[4]))
		// 	}
		// case "HEALTH":
		// 	if m[3] == "POTION" {
		// 		raw := strings.TrimPrefix(msg.Rest, "EVT HEALTH POTION : ")
		// 		message := strings.Split(raw, " ")
		// 		data.battleUI.playerLog.SetText(fmt.Sprintf("Thanks to the health's potion, you gain %s strength's points over %s turns", message[0], message[4]))
		// 	} else {
		// 		raw := strings.TrimPrefix(msg.Rest, "EVT HEALTH : ")
		// 		message := strings.Split(raw, " ")
		// 		data.battleUI.playerLog.SetText(fmt.Sprintf("Thanks to the health's potion, you gain %s strength's points over %s turns", message[0], message[4]))
		// 	}
		case "STATS":
			if strings.HasPrefix(m[2], "players=") {
				data.nb_players, err = strconv.Atoi(strings.TrimPrefix(m[2], "players="))
				if err != nil {
					fmt.Println("Failed to get number of players online")
				}
			} else if strings.HasPrefix(m[2], "players_in_room=") {
				data.g.player.room.nb_players, err = strconv.Atoi(strings.TrimPrefix(m[2], "players_in_room="))
				if err != nil {
					fmt.Println("Failed to get number of players in room")
				}
			}
			data.playerInfo.Update(*data)
			data.conn.Send("LOOK")
		case "PLAYER":
			data.conn.Send("LOOK")
		}
	}
}
