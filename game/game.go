package game

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/lorenc326/pixelwars/gamemap"
	"github.com/sirupsen/logrus"
)

const MapSize = 20
const InitialEnergyCells = 30
const MaxEnergyInCell = 10
const BotsPerPlayer = 5

type Game struct {
	Turn    int
	Players []gamemap.Player
	Map     *gamemap.GameMap
}

func New(players []gamemap.Player) *Game {
	return &Game{
		Players: players,
		Map: gamemap.New(players, gamemap.Options{
			Size:               MapSize,
			InitialEnergyCells: InitialEnergyCells,
			MaxEnergyInCell:    MaxEnergyInCell,
			BotsPerPlayer:      BotsPerPlayer,
		}),
	}
}

func (g *Game) Run() {
	for g.Map.TotalEnergyLeft() > 0 {
		player := g.Players[g.Turn%len(g.Players)]
		log.Printf("Turn %d — %s", g.Turn, player.Name)
		g.handleTurn(player)
		g.Turn++
		time.Sleep(time.Millisecond * 300)
	}

	log.Println("Game over!")
}

func (g *Game) Scores() map[string]int {
	scores := map[string]int{}
	for id, energy := range g.Map.BotEnergy {
		player, ok := g.Map.BotOwner[id]
		if !ok {
			log.Printf("unknown bot id %d", id)
			continue
		}
		scores[player] += energy
	}
	return scores
}

func (g *Game) handleTurn(player gamemap.Player) {
	body, _ := g.Map.ToJSON()

	resp, err := http.Post(player.URL, "application/json", bytes.NewReader(body))
	if err != nil {
		log.Printf("Error for player %s: %v", player.Name, err)
		return
	}
	defer resp.Body.Close()

	var result struct {
		Actions []gamemap.Action `json:"actions"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		log.Printf("Decode error from %s: %v", player.Name, err)
		return
	}
	log.Printf("Actions: %d", len(result.Actions))
	logrus.Info(result.Actions)
	for _, action := range result.Actions {
		g.Map.ExecuteAction(player.Name, action)
	}
}
