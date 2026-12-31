// Yesterday's tennis results, tournament by tournament. Works on the free key.
//
// Run: TENNIS_API_KEY=... go run ./examples/quickstart
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/TennisDatabaseAPI/go-sdk"
)

func main() {
	ctx := context.Background()
	results, err := tennisdatabaseapi.NewClient("").Matches.Yesterday(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}
	var order []string
	held := map[string][]tennisdatabaseapi.Row{}
	for m, err := range results.All(ctx) {
		if err != nil {
			log.Fatal(err)
		}
		name := m.String("tournament.name")
		if held[name] == nil {
			order = append(order, name)
		}
		held[name] = append(held[name], m)
	}
	for _, name := range order {
		fmt.Printf("\n%s\n", name)
		for _, m := range held[name] {
			fmt.Printf("  %s beat %s  %s\n", m.String("winner.name"), m.String("loser.name"), m.String("score"))
		}
	}
	if len(order) == 0 {
		fmt.Println("No matches finished yesterday.")
	}
}
