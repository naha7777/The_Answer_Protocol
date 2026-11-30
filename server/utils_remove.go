package server

import (
	"strings"
	"the_answer_protocol/game"
)

func (d *Dispatcher) removeClient(client *Client) {
	// Delete a client because of deconnection or problem
	d.mu.Lock()
	defer d.mu.Unlock()
	if client.target != "" {
		d.world.NPCs[client.target].Fighter = ""
		client.target = ""
	}

	if client.name == "" {
		return
	}
	if client.group != nil {
		if client.group.leader == client.name {
			if len(client.group.members) > 0 {
				for _, m := range client.group.members {
					if m.name != client.name {
						client.group.leader = m.name
						break
					}
				}
			} else {
				client.group.leader = ""
			}
		}
		delete(client.group.members, client.name)
		SendGroup(d, client, "EVT GROUP LEAVE %s", client.name)
		client.group = nil
	}
	if client.inventory != nil {
		RemoveItemInventory(client, "false_item", d, false, "drop")
	}
	if client.room != nil {
		SendRoom(d, client, "EVT ROOM PRESENCE LEAVE %s", client.name)
		client.room.Players = Remove(client.name, client.room.Players)
		client.room = nil
	}
	delete(d.clients, client.name)
	client.name = ""
	client.quit = true
	client.conn.Close()
}

func RemoveItemInventory(client *Client, item_id string, d *Dispatcher,
	verbose bool, context string) {
	final_inventory := []*game.Item{}
	found := false
	count := 0
	// drop all items from inventory to the room
	if item_id == "false_item" {
		for _, i := range client.inventory {
			client.room.Items = append(client.room.Items, i.Id)
		}
		client.inventory = final_inventory
		return
	}

	// drop one item from player's inventory to the room
	for _, i := range client.inventory {
		if strings.EqualFold(i.Id, item_id) && count == 0 ||
			strings.EqualFold(i.Name, item_id) && count == 0 {
			found = true
			if context == "drop" {
				client.room.Items = append(client.room.Items, i.Id)
				client.log().Info("item dropped", "item", i.Id, "room",
					client.room.Id)
			} else if context == "quest" {
				client.Send("OK gave=%s", item_id)
			}
			count += 1
		} else {
			final_inventory = append(final_inventory, i)
		}
	}
	client.inventory = final_inventory
	if verbose && found {
		client.Send("OK dropped=%s", item_id)
		SendRoom(d, client, "EVT PLAYER DROPPED %s", item_id)
	}
	if !found {
		client.Send("ERR 404 ITEM_NOT_IN_INVENTORY")
	}
}

func Remove(name string, place []string) []string {
	// remove a string from a slice of strings
	var new []string
	for _, item := range place {
		if item != name {
			new = append(new, item)
		}
	}
	return new
}
