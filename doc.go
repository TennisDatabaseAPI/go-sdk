/*
Package tennisdatabaseapi is the official Go client for the Tennis Database API: tennis results since 1877,
live scores, fixtures, rankings, Elo, serve and return statistics, point by point, draws and head to head.

Get a free key at https://tennisdatabaseapi.com/documentation/quick-start, then:

	tennis := tennisdatabaseapi.NewClient("your key") // or set TENNIS_API_KEY
	results, err := tennis.Matches.Yesterday(ctx, nil)
	if err != nil {
		return err
	}
	for match, err := range results.All(ctx) {
		if err != nil {
			return err
		}
		fmt.Println(match.String("winner.name"), "beat", match.String("loser.name"), match.String("score"))
	}

The documentation shows the fields of each answer: https://tennisdatabaseapi.com/documentation
*/
package tennisdatabaseapi
