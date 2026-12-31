// One season of a tournament, round by round. Needs a paid plan.
//
// Run: TENNIS_API_KEY=... go run ./examples/tournament-draw tn_1d50xrzv 2026
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/TennisDatabaseAPI/go-sdk"
)

func main() {
	id, season := "tn_1d50xrzv", 2026
	if len(os.Args) > 2 {
		year, err := strconv.Atoi(os.Args[2])
		if err != nil {
			log.Fatalf("%s is not a season such as 2026", os.Args[2])
		}
		id, season = os.Args[1], year
	}
	answer, err := tennisdatabaseapi.NewClient("").Tournaments.Draw(context.Background(), id, season)
	if err != nil {
		log.Fatal(err)
	}
	draw := answer.Row()
	fmt.Println(draw.String("tournament.name"), draw.Int("season"))
	if draw.Has("champion.name") {
		fmt.Println("Won by", draw.String("champion.name"))
	}
	for _, r := range draw.Rows("rounds") {
		matches := r.Rows("matches")
		fmt.Printf("\n%s: %d matches\n", strings.ReplaceAll(r.String("round"), "_", " "), len(matches))
		for _, m := range matches[:min(4, len(matches))] {
			fmt.Printf("  %s beat %s  %s\n", m.String("winner.name"), m.String("loser.name"), m.String("score"))
		}
	}
}
