package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
)

type GameConfig struct {
	Title string `json:"title"`
	Level []struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	} `json:"level"`
	Controls struct {
		MoveUp    string `json:"move_up"`
		MoveDown  string `json:"move_down"`
		MoveLeft  string `json:"move_left"`
		MoveRight string `json:"move_right"`
	} `json:"controls"`
}

type Game struct {
	Config GameConfig
	Level  int
}

func NewGame(configPath string) (*Game, error) {
	configData, err := ioutil.ReadFile(configPath)
	if err != nil {
		return nil, err
	}

	var config GameConfig
	err = json.Unmarshal(configData, &config)
	if err != nil {
		return nil, err
	}

	return &Game{
		Config: config,
		Level:  0,
	}, nil
}

func (g *Game) Start() {
	fmt.Println("Game started:", g.Config.Title)
	fmt.Println("Level:", g.Config.Level[g.Level].Name)
	fmt.Println("Description:", g.Config.Level[g.Level].Description)
}

func (g *Game) Update() {
	// implement game logic here
}

func main() {
	game, err := NewGame("config.json")
	if err != nil {
		log.Fatal(err)
	}

	game.Start()

	// implement game loop here
}