package main

import (
	"fmt"
	"strings"
)

type Item struct {
	Name     string
	Location string
}

type Room struct {
	Name        string
	Description string
	Items       []*Item
	Exits       []string
}

type Player struct {
	CurrentRoom string
	Inventory   []*Item
	HasBackpack bool
}

type Game struct {
	Rooms  map[string]*Room
	Items  map[string]*Item
	Player *Player
	Doors  map[string]bool
}

var game *Game

func initGame() {
	items := map[string]*Item{
		"чай":       {Name: "чай", Location: "table"},
		"ключи":     {Name: "ключи", Location: "table"},
		"конспекты": {Name: "конспекты", Location: "table"},
		"рюкзак":    {Name: "рюкзак", Location: "chair"},
	}

	// Создаем комнаты
	rooms := map[string]*Room{
		"кухня": {
			Name:        "кухня",
			Description: "ты находишься на кухне",
			Items:       []*Item{items["чай"]},
			Exits:       []string{"коридор"},
		},
		"коридор": {
			Name:        "коридор",
			Description: "ничего интересного",
			Items:       []*Item{},
			Exits:       []string{"кухня", "комната", "улица"},
		},
		"комната": {
			Name:        "комната",
			Description: "ты в своей комнате",
			Items:       []*Item{items["ключи"], items["конспекты"], items["рюкзак"]},
			Exits:       []string{"коридор"},
		},
		"улица": {
			Name:        "улица",
			Description: "на улице весна",
			Items:       []*Item{},
			Exits:       []string{"домой"},
		},
	}

	player := &Player{
		CurrentRoom: "кухня",
		Inventory:   []*Item{},
		HasBackpack: false,
	}

	doors := map[string]bool{
		"дверь": false, // дверь закрыта
	}

	game = &Game{
		Rooms:  rooms,
		Items:  items,
		Player: player,
		Doors:  doors,
	}
}

func handleCommand(cmd string) string {
	parts := strings.Split(cmd, " ")
	action := parts[0]

	switch action {
	case "осмотреться":
		return lookAround()
	case "идти":
		if len(parts) < 2 {
			return "куда идти?"
		}
		return goTo(parts[1])
	case "надеть":
		if len(parts) < 2 {
			return "что надеть?"
		}
		return wear(parts[1])
	case "взять":
		if len(parts) < 2 {
			return "что взять?"
		}
		return take(parts[1])
	case "применить":
		if len(parts) < 3 {
			return "что и к чему применить?"
		}
		return apply(parts[1], parts[2])
	default:
		return "неизвестная команда"
	}
}

func lookAround() string {
	room := game.Rooms[game.Player.CurrentRoom]

	switch room.Name {
	case "кухня":
		if hasItemInRoom("чай") {
			if game.Player.HasBackpack {
				return "ты находишься на кухне, на столе: чай, надо идти в универ. можно пройти - коридор"
			}
			return "ты находишься на кухне, на столе: чай, надо собрать рюкзак и идти в универ. можно пройти - коридор"
		}
		return "кухня, ничего интересного. можно пройти - коридор"
	case "комната":
		return describeRoom()
	case "коридор":
		return "ничего интересного. можно пройти - кухня, комната, улица"
	case "улица":
		return "на улице весна. можно пройти - домой"
	default:
		return room.Description + ". можно пройти - " + strings.Join(room.Exits, ", ")
	}
}

func describeRoom() string {
	room := game.Rooms["комната"]

	tableItems := make([]string, 0)
	chairItems := make([]string, 0)

	for _, item := range room.Items {
		if item.Location == "table" {
			tableItems = append(tableItems, item.Name)
		} else if item.Location == "chair" {
			chairItems = append(chairItems, item.Name)
		}
	}

	var description strings.Builder

	if len(tableItems) > 0 {
		description.WriteString("на столе: " + strings.Join(tableItems, ", "))
	}

	if len(chairItems) > 0 {
		if description.Len() > 0 {
			description.WriteString(", ")
		}
		description.WriteString("на стуле: " + strings.Join(chairItems, ", "))
	}

	if description.Len() == 0 {
		description.WriteString("пустая комната")
	}

	description.WriteString(". можно пройти - коридор")

	return description.String()
}

func goTo(direction string) string {
	room := game.Rooms[game.Player.CurrentRoom]

	validExit := false
	for _, exit := range room.Exits {
		if exit == direction {
			validExit = true
			break
		}
	}

	if !validExit {
		return "нет пути в " + direction
	}

	if direction == "улица" {
		if !game.Doors["дверь"] {
			return "дверь закрыта"
		}
	}

	game.Player.CurrentRoom = direction

	switch direction {
	case "кухня":
		if hasItemInRoom("чай") {
			if game.Player.HasBackpack {
				return "кухня, ничего интересного. можно пройти - коридор"
			}
			return "ты находишься на кухне, на столе: чай, надо собрать рюкзак и идти в универ. можно пройти - коридор"
		}
		return "кухня, ничего интересного. можно пройти - коридор"
	case "комната":
		return "ты в своей комнате. можно пройти - коридор"
	case "коридор":
		return "ничего интересного. можно пройти - кухня, комната, улица"
	case "улица":
		return "на улице весна. можно пройти - домой"
	default:
		return game.Rooms[direction].Description + ". можно пройти - " + strings.Join(game.Rooms[direction].Exits, ", ")
	}
}

func wear(itemName string) string {
	if itemName != "рюкзак" {
		return "нельзя надеть " + itemName
	}

	if game.Player.HasBackpack {
		return "рюкзак уже надет"
	}

	room := game.Rooms[game.Player.CurrentRoom]
	for i, item := range room.Items {
		if item.Name == "рюкзак" {
			room.Items = append(room.Items[:i], room.Items[i+1:]...)
			game.Player.HasBackpack = true
			return "вы надели: рюкзак"
		}
	}

	return "нет рюкзака"
}

func take(itemName string) string {
	if !game.Player.HasBackpack {
		return "некуда класть"
	}

	room := game.Rooms[game.Player.CurrentRoom]

	for i, item := range room.Items {
		if item.Name == itemName {
			room.Items = append(room.Items[:i], room.Items[i+1:]...)
			game.Player.Inventory = append(game.Player.Inventory, item)
			return "предмет добавлен в инвентарь: " + itemName
		}
	}

	return "нет такого"
}

func apply(itemName, target string) string {
	hasItem := false
	for _, item := range game.Player.Inventory {
		if item.Name == itemName {
			hasItem = true
			break
		}
	}

	if !hasItem {
		return "нет предмета в инвентаре - " + itemName
	}

	if target == "дверь" && itemName == "ключи" {
		game.Doors["дверь"] = true
		return "дверь открыта"
	}

	return "не к чему применить"
}

func hasItemInRoom(itemName string) bool {
	room := game.Rooms[game.Player.CurrentRoom]
	for _, item := range room.Items {
		if item.Name == itemName {
			return true
		}
	}
	return false
}

func main() {
	//
	initGame()
	fmt.Println(handleCommand("осмотреться"))
	fmt.Println(handleCommand("идти коридор"))
	fmt.Println(handleCommand("идти комната"))
	fmt.Println(handleCommand("осмотреться"))
	fmt.Println(handleCommand("надеть рюкзак"))
	fmt.Println(handleCommand("взять ключи"))
	fmt.Println(handleCommand("взять конспекты"))
	fmt.Println(handleCommand("идти коридор"))
	fmt.Println(handleCommand("применить ключи дверь"))
	fmt.Println(handleCommand("идти улица"))

	initGame()
	fmt.Println(handleCommand("осмотреться"))
	fmt.Println(handleCommand("завтракать"))
	fmt.Println(handleCommand("идти комната"))
	fmt.Println(handleCommand("идти коридор"))
	fmt.Println(handleCommand("применить ключи дверь"))
	fmt.Println(handleCommand("идти комната"))
	fmt.Println(handleCommand("осмотреться"))
	fmt.Println(handleCommand("взять ключи"))
	fmt.Println(handleCommand("надеть рюкзак"))
	fmt.Println(handleCommand("осмотреться"))
	fmt.Println(handleCommand("взять ключи"))
	fmt.Println(handleCommand("взять телефон"))
	fmt.Println(handleCommand("взять ключи"))
	fmt.Println(handleCommand("осмотреться"))
	fmt.Println(handleCommand("взять конспекты"))
	fmt.Println(handleCommand("осмотреться"))
	fmt.Println(handleCommand("идти коридор"))
	fmt.Println(handleCommand("идти кухня"))
	fmt.Println(handleCommand("осмотреться"))
	fmt.Println(handleCommand("идти коридор"))
	fmt.Println(handleCommand("идти улица"))
	fmt.Println(handleCommand("применить ключи дверь"))
	fmt.Println(handleCommand("применить телефон шкаф"))
	fmt.Println(handleCommand("применить ключи шкаф"))
	fmt.Println(handleCommand("идти улица"))
}
