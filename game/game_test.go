package game

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/lorenc326/pixelwars/gamemap"
	"github.com/stretchr/testify/require"
)

// Simple end-to-end test with 3x3 map that covers all actions
func TestRun(t *testing.T) {
	empty := gamemap.Cell{Type: "empty"}
	size := 3
	turn := 1

	type Response struct {
		Actions []gamemap.Action `json:"actions"`
	}

	blueServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body []byte
		if turn == 1 {
			body, _ = json.Marshal(Response{
				Actions: []gamemap.Action{
					{ID: 2, Type: "collect", Destination: [2]int{1, 1}},
					{ID: 3, Type: "move", Destination: [2]int{2, 1}},
				},
			})
		}
		if turn == 3 {
			body, _ = json.Marshal(Response{
				Actions: []gamemap.Action{
					{ID: 2, Type: "collect", Destination: [2]int{1, 1}},
				},
			})
		}
		turn++
		w.Write(body)
	}))
	defer blueServer.Close()

	redServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body []byte
		if turn == 2 {
			body, _ = json.Marshal(Response{
				Actions: []gamemap.Action{
					{ID: 1, Type: "attack", Destination: [2]int{2, 1}},
				},
			})
		}
		turn++
		w.Write(body)
	}))
	defer redServer.Close()

	gmap := &gamemap.GameMap{
		Size: size,
		Grid: [][]gamemap.Cell{
			{empty, empty, redBot(1, 1)},
			{empty, energy(2), empty},
			{blueBot(2, 1), blueBot(3, 1), empty},
		},
	}

	game := Game{
		Turn: 1,
		Players: []gamemap.Player{
			{Name: "red", URL: redServer.URL},
			{Name: "blue", URL: blueServer.URL},
		},
		Map:  gmap,
		Tick: time.Millisecond,
	}
	game.Run(func(g *Game) {
		if g.Turn > 10 || turn > 10 {
			panic("game is still on! something went wrong")
		}
	})

	require.Equal(t, map[string]int{
		"blue": 3,
		"red":  2,
	}, game.Scores())
}

func energy(e int) gamemap.Cell {
	return gamemap.Cell{Type: "energy", Energy: e}
}

func blueBot(id, e int) gamemap.Cell {
	return gamemap.Cell{Type: "bot", Player: "blue", ID: id, Energy: e}
}

func redBot(id, e int) gamemap.Cell {
	return gamemap.Cell{Type: "bot", Player: "red", ID: id, Energy: e}
}
