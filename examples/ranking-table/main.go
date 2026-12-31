// The top of the singles rankings, with Elo beside it. Works on the free key.
//
// Run: TENNIS_API_KEY=... go run ./examples/ranking-table women
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/TennisDatabaseAPI/go-sdk"
)

func main() {
	tour := "men"
	if len(os.Args) > 1 {
		tour = os.Args[1]
	}
	table, err := tennisdatabaseapi.NewClient("").Rankings.Current(context.Background(), &tennisdatabaseapi.RankingsCurrentParams{Tour: tour, Limit: 20})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s\n\n", tour)
	for _, row := range table.Rows() {
		fmt.Printf("%3d  %-26s highest %3s, Elo %s\n", row.Int("rank"), row.String("player.name"), row.String("highest"), row.String("elo"))
	}
}
