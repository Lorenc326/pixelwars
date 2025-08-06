package gamemap

import (
	"encoding/json"
	"math/rand"

	"github.com/sirupsen/logrus"
)

const MapSize = 20
const InitialEnergyCells = 30
const MaxEnergyInCell = 10

type Cell struct {
	Type   string `json:"type"` // empty | bot | energy
	Energy int    `json:"energy"`
	Player string `json:"player,omitempty"`
	ID     int    `json:"id,omitempty"`
}

type Action struct {
	ID          int    `json:"id"`
	Type        string `json:"type"` // move | collect
	Destination [2]int `json:"destination"`
}

type Player struct {
	Name string
	URL  string
}

type GameMap struct {
	Grid      [MapSize][MapSize]Cell
	BotEnergy map[int]int
	BotOwner  map[int]string
}

func New(players []Player) *GameMap {
	gm := &GameMap{
		BotEnergy: make(map[int]int),
		BotOwner:  make(map[int]string),
	}

	for y := 0; y < MapSize; y++ {
		for x := 0; x < MapSize; x++ {
			gm.Grid[y][x] = Cell{Type: "empty"}
		}
	}

	placed := 0
	for placed < InitialEnergyCells {
		x, y := rand.Intn(MapSize), rand.Intn(MapSize)
		cell := &gm.Grid[y][x]
		if cell.Type == "empty" {
			cell.Type = "energy"
			cell.Energy = rand.Intn(MaxEnergyInCell) + 1
			placed++
		}
	}

	for _, p := range players {
		for i := 0; i < 5; i++ {
			for {
				x, y := rand.Intn(MapSize), rand.Intn(MapSize)
				cell := &gm.Grid[y][x]
				if cell.Type == "empty" {
					id := y*MapSize + x
					gm.Grid[y][x] = Cell{Type: "bot", Player: p.Name, ID: id, Energy: 1}
					gm.BotEnergy[id] = 1
					gm.BotOwner[id] = p.Name
					break
				}
			}
		}
	}

	return gm
}

func (gm *GameMap) ToJSON() ([]byte, error) {
	return json.Marshal(map[string]any{"data": gm.Grid})
}

func (gm *GameMap) TotalEnergyLeft() int {
	total := 0
	for _, row := range gm.Grid {
		for _, c := range row {
			if c.Type == "energy" {
				total += c.Energy
			}
		}
	}
	return total
}

func (gm *GameMap) ExecuteAction(player string, action Action) {
	for y := 0; y < MapSize; y++ {
		for x := 0; x < MapSize; x++ {
			cell := &gm.Grid[y][x]
			if cell.Type == "bot" && cell.ID == action.ID && cell.Player == player {
				logrus.Info("action triggered")
				dx, dy := action.Destination[0], action.Destination[1]
				if isValid(dx, dy, MapSize) {
					switch action.Type {
					case "move":
						logrus.Infof("move isAdjacent(x=%d, y=%d, dx=%d, dy=%d)", x, y, dx, dy)
						if isAdjacent(x, y, dx, dy) && gm.Grid[dy][dx].Type == "empty" {
							gm.Grid[dy][dx] = *cell
							gm.Grid[y][x] = Cell{Type: "empty"}
						}
					case "collect":
						target := &gm.Grid[dy][dx]
						logrus.Infof("collect isAdjacent(x=%d, y=%d, dx=%d, dy=%d) target.Type=%s", x, y, dx, dy, target.Type)
						if isAdjacent(x, y, dx, dy) && target.Type == "energy" && target.Energy > 0 {
							gm.BotEnergy[action.ID]++
							gm.Grid[y][x].Energy++

							gm.Grid[dy][dx].Energy--
							if gm.Grid[dy][dx].Energy == 0 {
								gm.Grid[dy][dx] = Cell{Type: "empty"}
							}
						}
					case "attack":
						target := &gm.Grid[dy][dx]
						logrus.Infof("collect isAdjacent(x=%d, y=%d, dx=%d, dy=%d) target.Type=%s", x, y, dx, dy, target.Type)
						if isAdjacent(x, y, dx, dy) && target.Type == "bot" && target.Energy > 0 {
							gm.BotEnergy[action.ID]++
							gm.Grid[y][x].Energy++

							gm.BotEnergy[target.ID] -= 2
							gm.Grid[dy][dx].Energy -= 2

							if gm.Grid[dy][dx].Energy <= 0 {
								gm.Grid[dy][dx] = Cell{Type: "empty"}
							}
						}

					}
				}
				return
			}
		}
	}
}
