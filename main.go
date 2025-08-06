package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/lorenc326/pixelwars/game"
	"github.com/lorenc326/pixelwars/gamemap"
)

func main() {
	players := []gamemap.Player{
		{Name: "red", URL: "http://192.168.0.153:5012/next"}, // TODO hardcoded - change!
		{Name: "blue", URL: "http://192.168.0.76:8080/next"}, // TODO hardcoded - change!
	}

	g := game.New(players)

	http.Handle("/", http.FileServer(http.Dir("static")))
	http.HandleFunc("/state", func(w http.ResponseWriter, r *http.Request) {
		res, _ := json.Marshal(map[string]any{
			"data":   g.Map.Grid,
			"turn":   g.Turn,
			"scores": g.Scores(),
			"end":    g.Map.TotalEnergyLeft() == 0,
		})
		w.Header().Set("Content-Type", "application/json")
		w.Write(res)
	})

	go http.ListenAndServe(":8080", nil)

	time.Sleep(2 * time.Second)
	g.Run(nil)
}
