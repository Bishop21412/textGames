package main

import (
	"fmt"
	"strings"
)

type Player struct {
	location    string
	hasBackpack bool // рюкзак
	inventory   []string
}

type Room struct {
	name        string
	description string
	items       []string // предметы
	exits       []string
	doorLocked  bool
}

type gameCase struct {
	step    int
	command string
	answer  string
}

var game0cases = [][]gameCase{
	{
		{1, "осмотреться", "ты находишься на кухне, на столе: чай, надо собрать рюкзак и идти в универ. можно пройти - коридор"},
		{2, "идти коридор", "ничего интересного. можно пройти - кухня, комната, улица"},
		{3, "идти комната", "ты в своей комнате. можно пройти - коридор"},
		{4, "осмотреться", "на столе: ключи, конспекты, на стуле: рюкзак. можно пройти - коридор"},
		{5, "надеть рюкзак", "вы надели: рюкзак"},
		{6, "взять ключи", "предмет добавлен в инвентарь: ключи"},
		{7, "взять конспекты", "предмет добавлен в инвентарь: конспекты"},
		{8, "идти коридор", "ничего интересного. можно пройти - кухня, комната, улица"},
		{9, "применить ключи дверь", "дверь открыта"},
		{11, "идти улица", "на улице весна. можно пройти - домой"},
	},
	{
		{1, "осмотреться", "ты находишься на кухне, на столе: чай, надо собрать рюкзак и идти в универ. можно пройти - коридор"},
		{2, "завтракать", "неизвестная команда"},
		{3, "идти комната", "нет пути в комната"},
		{4, "идти коридор", "ничего интересного. можно пройти - кухня, комната, улица"},
		{5, "применить ключи дверь", "нет предмета в инвентаре - ключи"},
		{6, "идти комната", "ты в своей комнате. можно пройти - коридор"},
		{7, "осмотреться", "на столе: ключи, конспекты, на стуле: рюкзак. можно пройти - коридор"},
		{8, "взять ключи", "некуда класть"},
		{9, "надеть рюкзак", "вы надели: рюкзак"},
		{10, "осмотреться", "на столе: ключи, конспекты. можно пройти - коридор"},
		{11, "взять ключи", "предмет добавлен в инвентарь: ключи"},
		{12, "взять телефон", "нет такого"},
		{13, "взять ключи", "нет такого"},
		{14, "осмотреться", "на столе: конспекты. можно пройти - коридор"},
		{15, "взять конспекты", "предмет добавлен в инвентарь: конспекты"},
		{16, "осмотреться", "пустая комната. можно пройти - коридор"},
		{17, "идти коридор", "ничего интересного. можно пройти - кухня, комната, улица"},
		{18, "идти кухня", "кухня, ничего интересного. можно пройти - коридор"},
		{19, "осмотреться", "ты находишься на кухне, на столе: чай, надо идти в универ. можно пройти - коридор"},
		{20, "идти коридор", "ничего интересного. можно пройти - кухня, комната, улица"},
		{21, "идти улица", "дверь закрыта"},
		{22, "применить ключи дверь", "дверь открыта"},
		{23, "применить телефон шкаф", "нет предмета в инвентаре - телефон"},
		{24, "применить ключи шкаф", "не к чему применить"},
		{25, "идти улица", "на улице весна. можно пройти - домой"},
	},
}

var player *Player
var world map[string]*Room

func (p *Player) lookAround() string { // осмотреться
	currentRoom := world[p.location]

	itemsStr := ""

	if len(currentRoom.items) > 0 {
		itemsStr = "на столе: " + strings.Join(currentRoom.items, ", ")
	} else {
		itemsStr = "пустая строка"
	}

	exitsStr := strings.Join(currentRoom.exits, ", ")

	switch p.location {
	case "кухня":
		if !p.hasBackpack {
			return fmt.Sprintf("ты находишься на кухне, %s, надо"+
				"собрать рюкзак и идти в универ. можно пройти - %s", itemsStr, exitsStr)
		}

		return fmt.Sprintf("ты находишься на кухне, %s, надо"+
			"идти в универ. можно пройти - %s", itemsStr, exitsStr)
	case "комната":
		if !p.hasBackpack {
			itemsStr = "на столе: ключи, конспекты, на стуле: рюкзак"
		}

		return fmt.Sprintf("ты в своей комнате. %s. можно пройти - %s", itemsStr, exitsStr)
	case "коридор":
		return fmt.Sprintf("ничего интересного. можно пройти - %s", exitsStr)
	case "улица":
		return "на улице весна. можно пройти - домой"
	default:
		return "неизвестное место"
	}
}

func (p *Player) move(direction string) string { // направление движения
	currentRoom := world[p.location]

	for _, exit := range currentRoom.exits {
		if exit == direction {
			if direction == "улица" && world["коридор"].doorLocked {
				return "дверь закрыта"
			}
			p.location = direction
			return world[direction].description
		}
	}

	return "нет пути в " + direction
}

func (p *Player) wear(item string) string {
	if item == "рюкзак" && p.location == "комната" {
		if !p.hasBackpack {
			p.hasBackpack = true
			// Убираем рюкзак из комнаты
			room := world["комната"]
			newItems := []string{}
			for _, i := range room.items {
				if i != "рюкзак" {
					newItems = append(newItems, i)
				}
			}
			room.items = newItems
			return "вы надели: рюкзак"
		}
	}

	return "неизвестная команда"
}

func (p *Player) take(items string) string { //брать
	if !p.hasBackpack {
		return "некуда класть"
	}

	currentRoom := world[p.location]
	for i, roomItem := range currentRoom.items {
		if roomItem == items {
			p.inventory = append(p.inventory, items)
			// Добавлен в инвентарь, убран из комнаты

			currentRoom.items = append(currentRoom.items[:i], currentRoom.items[i+1:]...)
			return "предмет добавлен в интвентарь" + items
		}
	}

	return "нет такого"
}

func(p *Player) apply(items,target string)string{
	// Проверяем наличие предмета
	hasItem := false
	for _,,invItems := range p.inventory{
		if invItems == items{
			hasItem = true
			break
		}
	}

	if !hasItem{
		return "нет предмета в инвентаре - " + items
	}

	// Цель применения
	if items == "ключи" && target == "дверь" && (p.location == "коридор" || world[p.location].exits[0]== "коридор"){
		world["коридор"].doorLocked = false
		return "дверь открыта"
	}

	return "не к чему применить"
}

func initGame(){
	player = Player{
		location: "кухня",
		hasBackpack: false,
		inventory: []string{},
	}

	world = make(map[string]*Room)

	world["кухня"] = &Room{
		name: "кухня",
		description: "кухня,ничего интересного",
		items: []string{"чай"},
		exits: []string{"коридор"},
		doorLocked: false,
	}

	world["комната"] = &Room{
		name: "комната",
		description: "ты в своей комнате",
		items: []string{"ключи","конспекты","рюкзак"},
		exits: []string{"коридор"},
		doorLocked: false,
	}

	world["коридор"] = &Room{
		name: "коридор",
		description: "ничего интересного",
		items: []string{},
		exits: []string{"кухня","комната","улица"},
		doorLocked: true,
	}

	world["улица"] = &Room{
		name: "улица",
		description: "на улице весна",
		items: []string{},
		exits: []string{"домой"},
		doorLocked: false,
	}
}

func handleCommand(command string)string{
	parts := strings.Split(command," ")

	switch parts[0]{
	case "осмотреться":
		return player.lookAround()
	case "идти":
		if len(parts) > 1{
			return
		}
	}
}