// Two players' record against each other. Needs a paid plan.
//
// Run: TENNIS_API_KEY=... go run ./examples/head-to-head zverev shelton
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/TennisDatabaseAPI/go-sdk"
)

func main() {
	ctx := context.Background()
	tennis := tennisdatabaseapi.NewClient("")
	names := []string{"zverev", "shelton"}
	if len(os.Args) > 2 {
		names = os.Args[1:3]
	}
	var players []tennisdatabaseapi.Row
	for _, name := range names {
		found, err := tennis.Players.Search(ctx, name, nil)
		if err != nil {
			log.Fatal(err)
		}
		// Several players share a surname: take the one ranked highest now.
		var best tennisdatabaseapi.Row
		for _, p := range found.Rows() {
			rank := p.Int("ranking.current")
			if best == nil || rank > 0 && (best.Int("ranking.current") == 0 || rank < best.Int("ranking.current")) {
				best = p
			}
		}
		if best == nil {
			log.Fatalf("No player found for %s", name)
		}
		players = append(players, best)
	}

	one, two := players[0], players[1]
	meetings, err := tennis.Players.HeadToHead(ctx, one.String("id"), two.String("id"), nil)
	if err != nil {
		log.Fatal(err)
	}
	wins := meetings.Meta.Row("wins")
	fmt.Printf("%s %d - %d %s\n\n", one.String("full_name"), wins.Int(one.String("id")), wins.Int(two.String("id")), two.String("full_name"))
	for m, err := range meetings.All(ctx) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%s  %s  %s %s\n", m.String("date"), m.String("tournament.name"), m.String("winner.name"), m.String("score"))
	}
}
