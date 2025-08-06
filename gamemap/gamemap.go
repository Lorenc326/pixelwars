package gamemap

import (
	"encoding/json"
	"math/rand"

	"github.com/sirupsen/logrus"
)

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
	Size      int
	Grid      [][]Cell
	BotEnergy map[int]int
	BotOwner  map[int]string
}

type Options struct {
	Size               int
	InitialEnergyCells int
	MaxEnergyInCell    int
	BotsPerPlayer      int
}

func New(players []Player, options Options) *GameMap {
	gm := &GameMap{
		BotEnergy: make(map[int]int),
		BotOwner:  make(map[int]string),
		Size:      options.Size,
	}

	for y := 0; y < options.Size; y++ {
		for x := 0; x < options.Size; x++ {
			gm.Grid[y][x] = Cell{Type: "empty"}
		}
	}

	placed := 0
	for placed < options.InitialEnergyCells {
		x, y := rand.Intn(options.Size), rand.Intn(options.Size)
		cell := &gm.Grid[y][x]
		if cell.Type == "empty" {
			cell.Type = "energy"
			cell.Energy = rand.Intn(options.MaxEnergyInCell) + 1
			placed++
		}
	}

	for _, p := range players {
		for i := 0; i < options.BotsPerPlayer; i++ {
			for {
				x, y := rand.Intn(options.Size), rand.Intn(options.Size)
				cell := &gm.Grid[y][x]
				if cell.Type == "empty" {
					id := y*options.Size + x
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
	for y := 0; y < gm.Size; y++ {
		for x := 0; x < gm.Size; x++ {
			cell := &gm.Grid[y][x]
			if cell.Type == "bot" && cell.ID == action.ID && cell.Player == player {
				logrus.Info("action triggered")
				dx, dy := action.Destination[0], action.Destination[1]
				if isValid(dx, dy, gm.Size) {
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
