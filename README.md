# Tennis Database API: Go client

The official Go client for the [Tennis Database API](https://tennisdatabaseapi.com): tennis results back to 1877 for men and women, live scores, fixtures, rankings, Elo, serve and return statistics, point by point, draws, head to head and closing prices.

[Website](https://tennisdatabaseapi.com) · [Documentation](https://tennisdatabaseapi.com/documentation) · [Get a free key](https://tennisdatabaseapi.com/documentation/quick-start) · [Plans](https://tennisdatabaseapi.com/pricing) · [Support](https://tennisdatabaseapi.com/support)

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/TennisDatabaseAPI/go-sdk"
)

func main() {
	tennis := tennisdatabaseapi.NewClient("your key")

	results, err := tennis.Matches.Yesterday(context.Background(), nil)
	if err != nil {
		log.Fatal(err)
	}
	for _, match := range results.Rows() {
		fmt.Println(match.String("winner.name"), "beat", match.String("loser.name"), match.String("score"), "at", match.String("tournament.name"))
	}
}
```

That runs on the free key.

## Contents

- [What the data covers](#what-the-data-covers)
- [Install](#install)
- [Quick start](#quick-start)
- [What the free key opens](#what-the-free-key-opens)
- [Recipes](#recipes): [find a player](#find-a-player) · [head to head](#head-to-head) · [serve and return statistics](#serve-and-return-statistics) · [rankings and Elo](#rankings-and-elo) · [a Grand Slam draw](#a-grand-slam-draw) · [fixtures and live scores](#fixtures-and-live-scores) · [point by point](#point-by-point) · [several calls at once](#several-calls-at-once)
- [Every endpoint](#every-endpoint)
- [Paging](#paging)
- [Errors](#errors)
- [Limits and retries](#limits-and-retries)
- [Settings](#settings)
- [Questions](#questions)

## What the data covers

| | |
|---|---|
| **Results** | More than 2.3 million matches from 1877 to today, from Grand Slams and tour events to challengers and ITF tournaments, singles and doubles |
| **Statistics** | Aces, double faults, first serve, break points, points won on serve and return and more, for the match and each set |
| **Point by point** | Every game in order, with who served, breaks, break points and set points |
| **Players** | Profiles, records by season and surface, titles, and head to head |
| **Rankings** | The lists now and by week, men from 1973 and women from 2003, and an Elo rating before every match |
| **Tournaments** | Every season held, with its matches, draw and champions |
| **Closing prices** | The market's closing and opening prices for matches already played, and how often the favourite won |
| **Now** | Fixtures up to two days ahead, and live scores read every 15 seconds |

Older and lower-level matches have fewer details than recent tour matches. The [coverage page](https://tennisdatabaseapi.com/coverage) counts what is held, season by season.

## Install

```bash
go get github.com/TennisDatabaseAPI/go-sdk
```

Go 1.23 or newer. It uses the standard library and nothing else.

## Quick start

1. Get a [free key](https://tennisdatabaseapi.com/documentation/quick-start). No card is needed.
2. Set it as `TENNIS_API_KEY`, or pass it to `tennisdatabaseapi.NewClient("your key")`.
3. Ask for something:

```go
table, err := tennis.Rankings.Current(ctx, &tennisdatabaseapi.RankingsCurrentParams{Tour: "women", Limit: 10})
if err != nil {
	return err
}
for _, row := range table.Rows() {
	fmt.Println(row.Int("rank"), row.String("player.name"), row.String("elo"))
}
```

One client is enough for a whole program, and many goroutines can use it at once. An answer holds the data, and also tells you about the call. A dot in a name goes inside: `String("winner.name")`. A field that is missing comes back empty, and never stops the program:

```go
answer, err := tennis.Players.Get(ctx, "pl_f560sfd7")
if err != nil {
	return err
}
player := answer.Row()
fmt.Println(player.String("full_name"), "won", player.Int("record.all.won"), "matches")
fmt.Println(answer.Meta)                    // paging, and what your plan left out
fmt.Println(tennis.Limits().QuotaRemaining) // calls left

var own struct {
	FullName string `json:"full_name"`
	Country  string `json:"country"`
}
err = answer.Decode(&own) // or read it into a type of your own
if err != nil {
	return err
}
```

What a call must have goes first. Everything else is a field of its `Params`, such as `&tennisdatabaseapi.PlayersMatchesParams{Surface: "clay"}`, and `nil` when there is nothing to choose. `tennisdatabaseapi.Day` turns a `time.Time` into a date, and `tennisdatabaseapi.Moment` into a time.

There are more ready-to-run programs in [`examples/`](examples). The shorter pieces below stand inside a function that returns an error.

## What the free key opens

26 of the 46 endpoints here, marked **Free** in [the table below](#every-endpoint), at 10 calls a minute and 50 a day. Matches on it run from yesterday to two days ahead. Rankings, Elo, player profiles, titles and champions are open too.

A call your plan does not reach gives `ErrUpgradeRequired`, which says which plan opens it. A single field your plan does not include is still there and empty, and `Meta.Value("held_back")` says so.

## Recipes

### Find a player

```go
found, err := tennis.Players.Search(ctx, "zverev", &tennisdatabaseapi.PlayersSearchParams{Tour: "men"})
if err != nil {
	return err
}
for _, p := range found.Rows() {
	fmt.Println(p.String("id"), p.String("full_name"), p.String("country"))
}
```

Every list and match gives the same `id`, so you only look it up once.

### Head to head

```go
meetings, err := tennis.Players.HeadToHead(ctx, "pl_f560sfd7", "pl_3vde2gfg", nil)
if err != nil {
	return err
}
wins := meetings.Meta.Row("wins") // wins of each, by id
fmt.Println(wins.Int("pl_f560sfd7"), "-", wins.Int("pl_3vde2gfg"))
for m, err := range meetings.All(ctx) {
	if err != nil {
		return err
	}
	fmt.Println(m.String("date"), m.String("tournament.name"), m.String("winner.name"), m.String("score"))
}
```

### Serve and return statistics

```go
// One match, or one set of it
match, err := tennis.Matches.Statistics(ctx, "mt_9e5aq213")
if err != nil {
	return err
}
stats := match.Row().Row("stats")
fmt.Println(stats.Int("match.aces.winner"), "aces to", stats.Int("match.aces.loser"))
fmt.Println(stats.Value("set_1.break_points_won"))

// A player's season on one surface, beside the opponents
clay, err := tennis.Players.Statistics(ctx, "pl_f560sfd7", &tennisdatabaseapi.PlayersStatisticsParams{Season: 2026, Surface: "clay"})
if err != nil {
	return err
}
held := clay.Row().Row("stats.service_games_won")
fmt.Println("Held serve in", held.String("player.pct"), "%, opponents in", held.String("opponents.pct"), "%")

// Season by season
seasons, err := tennis.Players.SeasonStatistics(ctx, "pl_f560sfd7", &tennisdatabaseapi.PlayersSeasonStatisticsParams{FromSeason: 2024})
if err != nil {
	return err
}
for _, s := range seasons.Row().Rows("seasons") {
	fmt.Println(s.Int("season"), s.Int("matches_played"), "matches,", s.String("stats.aces.player.per_match"), "aces a match")
}
```

### Rankings and Elo

```go
now, err := tennis.Rankings.Current(ctx, &tennisdatabaseapi.RankingsCurrentParams{Tour: "men", Limit: 10})
if err != nil {
	return err
}
for _, row := range now.Rows() {
	fmt.Println(row.Int("rank"), row.String("player.name"), row.String("elo"))
}

// The list of a week in the past, and the best on clay
then, err := tennis.Rankings.OnDate(ctx, "2015-06-01", &tennisdatabaseapi.RankingsOnDateParams{Tour: "men", Limit: 1})
if err != nil {
	return err
}
clay, err := tennis.Rankings.Elo(ctx, &tennisdatabaseapi.RankingsEloParams{Tour: "women", Surface: "clay", Limit: 1})
if err != nil {
	return err
}
for _, row := range append(then.Rows(), clay.Rows()...) {
	fmt.Println(row.String("player.name"))
}

weeks, err := tennis.Players.Rankings(ctx, "pl_f560sfd7", &tennisdatabaseapi.PlayersRankingsParams{From: "2026-01-01"})
if err != nil {
	return err
}
for w, err := range weeks.All(ctx) {
	if err != nil {
		return err
	}
	fmt.Println(w.String("week"), w.Int("rank"), w.String("points"))
}
```

### A Grand Slam draw

```go
draw, err := tennis.Tournaments.Draw(ctx, "tn_1d50xrzv", 2026) // the men's US Open
if err != nil {
	return err
}
for _, r := range draw.Row().Rows("rounds") {
	fmt.Println(r.String("round"), len(r.Rows("matches")), "matches")
}

finals, err := tennis.Tournaments.Champions(ctx, "tn_1d50xrzv")
if err != nil {
	return err
}
for _, f := range finals.Row().Rows("champions") {
	fmt.Println(f.Int("season"), f.String("champion.name"), f.String("score"))
}
```

`Tournaments.Search` finds the ids by name. The men's and women's events have one each.

### Fixtures and live scores

```go
fixtures, err := tennis.Matches.Fixtures(ctx, &tennisdatabaseapi.MatchesFixturesParams{Tier: "tour"})
if err != nil {
	return err
}
for f, err := range fixtures.All(ctx) {
	if err != nil {
		return err
	}
	fmt.Println(f.String("start_time"), f.String("player_1.player.name"), "v", f.String("player_2.player.name"))
}

live, err := tennis.Matches.Live(ctx, nil)
if err != nil {
	return err
}
for _, m := range live.Rows() {
	fmt.Println(m.String("id"), m.String("score"), m.Int("age_seconds"), "seconds old")
}

// The last 15 minutes, and then only what came after
news, err := tennis.Matches.LiveChanges(ctx, &tennisdatabaseapi.MatchesLiveChangesParams{Tour: "men"})
if err != nil {
	return err
}
later, err := tennis.Matches.LiveChanges(ctx, &tennisdatabaseapi.MatchesLiveChangesParams{Tour: "men", Since: news.Meta.String("next_cursor")})
if err != nil {
	return err
}
fmt.Println(len(news.Rows()), "changes, then", len(later.Rows()), "more")
```

### Point by point

```go
match, err := tennis.Matches.Points(ctx, "mt_9e5aq213")
if err != nil {
	return err
}
for _, g := range match.Row().Rows("games") {
	// g.Value("points") has the score after each point
	fmt.Println("Set", g.Int("set"), "game", g.Int("game"), "served by the", g.String("server"), "break:", g.Bool("break"))
}
```

### Several calls at once

Every call takes a `context.Context`, so several can run side by side and stop together. When the minute's limit is reached, each waits and tries again:

```go
ids := []string{"pl_f560sfd7", "pl_3vde2gfg"}
players, failed := make([]*tennisdatabaseapi.Response, len(ids)), make([]error, len(ids))
var wg sync.WaitGroup
for i, id := range ids {
	wg.Add(1)
	go func() {
		defer wg.Done()
		players[i], failed[i] = tennis.Players.Get(ctx, id)
	}()
}
wg.Wait()
if err := errors.Join(failed...); err != nil {
	return err
}
for _, p := range players {
	fmt.Println(p.Row().String("full_name"))
}
```

## Every endpoint

Each endpoint links to its own page in the documentation, with every parameter. **Paid** is any paid plan, **Live** a plan with live scores.

### Matches, results and live scores

| Call | Endpoint | What it gives | Plan |
|---|---|---|---|
| `Matches.OnDay` | [`GET /v1/matches`](https://tennisdatabaseapi.com/documentation/endpoints/matches) | Every singles match of a day, with scores and closing prices | Free |
| `Matches.Yesterday` | [`GET /v1/results/yesterday`](https://tennisdatabaseapi.com/documentation/endpoints/results-yesterday) | Yesterday's results | Free |
| `Matches.Fixtures` | [`GET /v1/fixtures`](https://tennisdatabaseapi.com/documentation/endpoints/fixtures) | Matches under way and up to two days ahead, with start time, rankings and Elo | Free |
| `Matches.Live` | [`GET /v1/live`](https://tennisdatabaseapi.com/documentation/endpoints/live) | Singles matches in play, read every 15 seconds, and those just finished | Live |
| `Matches.LiveMatch` | [`GET /v1/live/{id}`](https://tennisdatabaseapi.com/documentation/endpoints/live-match) | One match in play, point by point | Live |
| `Matches.LiveStatistics` | [`GET /v1/live/{id}/statistics`](https://tennisdatabaseapi.com/documentation/endpoints/live-statistics) | Running serve and return figures of a match in play | Live |
| `Matches.LiveChanges` | [`GET /v1/live/changes`](https://tennisdatabaseapi.com/documentation/endpoints/live-changes) | Only what is new in live matches since the last call: each point, game and set | Live |
| `Matches.Get` | [`GET /v1/matches/{id}`](https://tennisdatabaseapi.com/documentation/endpoints/match) | One match in full, with statistics, prices, court, weather and every point | Free |
| `Matches.Statistics` | [`GET /v1/matches/{id}/statistics`](https://tennisdatabaseapi.com/documentation/endpoints/match-statistics) | Serve and return figures for the match and each set | Free |
| `Matches.Points` | [`GET /v1/matches/{id}/points`](https://tennisdatabaseapi.com/documentation/endpoints/match-points) | Every game and point, with who served and who broke | Free |
| `Matches.Prices` | [`GET /v1/matches/{id}/odds`](https://tennisdatabaseapi.com/documentation/endpoints/match-odds) | Closing and opening prices, and the games, sets and score markets | Free |
| `Matches.PriceMoves` | [`GET /v1/matches/{id}/moves`](https://tennisdatabaseapi.com/documentation/endpoints/match-moves) | Each change of the match price before the start, timed | Free |

### Players

| Call | Endpoint | What it gives | Plan |
|---|---|---|---|
| `Players.Search` | [`GET /v1/players`](https://tennisdatabaseapi.com/documentation/endpoints/players) | Find players by at least 3 letters of a name | Free |
| `Players.Get` | [`GET /v1/players/{id}`](https://tennisdatabaseapi.com/documentation/endpoints/player) | A player's profile, with wins and losses by surface | Free |
| `Players.Matches` | [`GET /v1/players/{id}/matches`](https://tennisdatabaseapi.com/documentation/endpoints/player-matches) | A player's matches, newest first | Paid |
| `Players.Seasons` | [`GET /v1/players/{id}/seasons`](https://tennisdatabaseapi.com/documentation/endpoints/player-seasons) | Won and lost by season, and by surface within each | Free |
| `Players.Statistics` | [`GET /v1/players/{id}/statistics`](https://tennisdatabaseapi.com/documentation/endpoints/player-statistics) | Serve and return figures over many matches, beside those of the opponents | Paid |
| `Players.SeasonStatistics` | [`GET /v1/players/{id}/statistics/seasons`](https://tennisdatabaseapi.com/documentation/endpoints/player-statistics-seasons) | Serve and return figures season by season, beside those of the opponents | Paid |
| `Players.Titles` | [`GET /v1/players/{id}/titles`](https://tennisdatabaseapi.com/documentation/endpoints/player-titles) | Every final won and lost, by level | Free |
| `Players.Rankings` | [`GET /v1/players/{id}/rankings`](https://tennisdatabaseapi.com/documentation/endpoints/player-rankings) | Ranking and points week by week, newest first | Paid |
| `Players.Elo` | [`GET /v1/players/{id}/elo`](https://tennisdatabaseapi.com/documentation/endpoints/player-elo) | The Elo rating now, and before every match | Paid |
| `Players.HeadToHead` | [`GET /v1/h2h/{a}/{b}`](https://tennisdatabaseapi.com/documentation/endpoints/h2h) | Every meeting of two players | Paid |
| `Players.HeadToHeadStatistics` | [`GET /v1/h2h/{a}/{b}/statistics`](https://tennisdatabaseapi.com/documentation/endpoints/h2h-statistics) | Two players' serve and return figures over their matches against each other | Paid |

### Rankings and Elo

| Call | Endpoint | What it gives | Plan |
|---|---|---|---|
| `Rankings.Current` | [`GET /v1/rankings`](https://tennisdatabaseapi.com/documentation/endpoints/rankings) | The singles rankings now, with each player's highest ranking and Elo | Free |
| `Rankings.OnDate` | [`GET /v1/rankings/{date}`](https://tennisdatabaseapi.com/documentation/endpoints/rankings-date) | The list of the week of a date, men from 1973 and women from 2003 | Paid |
| `Rankings.Elo` | [`GET /v1/elo`](https://tennisdatabaseapi.com/documentation/endpoints/elo) | The players Elo rates highest, overall or on one surface | Free |

### Tournaments

| Call | Endpoint | What it gives | Plan |
|---|---|---|---|
| `Tournaments.Search` | [`GET /v1/tournaments`](https://tennisdatabaseapi.com/documentation/endpoints/tournaments) | Tournaments by name, tour or tier | Free |
| `Tournaments.Get` | [`GET /v1/tournaments/{id}`](https://tennisdatabaseapi.com/documentation/endpoints/tournament) | A tournament and every season held | Free |
| `Tournaments.Champions` | [`GET /v1/tournaments/{id}/champions`](https://tennisdatabaseapi.com/documentation/endpoints/tournament-champions) | The final of every season, and who has won it most | Free |
| `Tournaments.Season` | [`GET /v1/tournaments/{id}/{season}`](https://tennisdatabaseapi.com/documentation/endpoints/tournament-season) | Every match of one season | Paid |
| `Tournaments.Draw` | [`GET /v1/tournaments/{id}/{season}/draw`](https://tennisdatabaseapi.com/documentation/endpoints/tournament-draw) | One season round by round, with seeds and entry | Paid |
| `Tournaments.Calendar` | [`GET /v1/calendar`](https://tennisdatabaseapi.com/documentation/endpoints/calendar) | The events played in the week of a date, this week when left out | Free |

### Doubles

| Call | Endpoint | What it gives | Plan |
|---|---|---|---|
| `Doubles.OnDay` | [`GET /v1/doubles`](https://tennisdatabaseapi.com/documentation/endpoints/doubles) | Every doubles match of a day, yesterday when left out, with both pairs and the score | Paid |
| `Doubles.Statistics` | [`GET /v1/doubles/matches/{id}/statistics`](https://tennisdatabaseapi.com/documentation/endpoints/doubles-statistics) | Each pair's serve and return figures, where the match has them | Paid |
| `Doubles.Points` | [`GET /v1/doubles/matches/{id}/points`](https://tennisdatabaseapi.com/documentation/endpoints/doubles-points) | Every game and point, where the match has them | Paid |
| `Doubles.Pair` | [`GET /v1/doubles/pairs/{id}`](https://tennisdatabaseapi.com/documentation/endpoints/doubles-pair) | A pair's record together | Paid |

### Closing prices

| Call | Endpoint | What it gives | Plan |
|---|---|---|---|
| `Markets.Accuracy` | [`GET /v1/markets/accuracy`](https://tennisdatabaseapi.com/documentation/endpoints/markets-accuracy) | How often the closing favourite won, by price, level, surface and season | Free |
| `Markets.Upsets` | [`GET /v1/markets/upsets`](https://tennisdatabaseapi.com/documentation/endpoints/markets-upsets) | The biggest upsets at Grand Slam and tour level, by closing price | Free |
| `Markets.Margins` | [`GET /v1/markets/margins`](https://tennisdatabaseapi.com/documentation/endpoints/markets-margins) | Each bookmaker's average margin since the start of last year | Paid |

### Records

| Call | Endpoint | What it gives | Plan |
|---|---|---|---|
| `Records.AllTime` | [`GET /v1/records`](https://tennisdatabaseapi.com/documentation/endpoints/records) | The most matches won and the most titles, all time | Free |
| `Records.Season` | [`GET /v1/records/{season}`](https://tennisdatabaseapi.com/documentation/endpoints/records-season) | The most matches won and the most titles in one season | Free |

### Search and coverage

| Call | Endpoint | What it gives | Plan |
|---|---|---|---|
| `Database.Search` | [`GET /v1/search`](https://tennisdatabaseapi.com/documentation/endpoints/search) | Players and tournaments together, by at least 2 letters of a name | Free |
| `Database.Coverage` | [`GET /v1/meta/coverage`](https://tennisdatabaseapi.com/documentation/endpoints/coverage) | What is held, season by season | Free |
| `Database.Freshness` | [`GET /v1/freshness`](https://tennisdatabaseapi.com/documentation/endpoints/freshness) | The newest day held of each kind of data | Free |
| `Database.Changes` | [`GET /v1/changes`](https://tennisdatabaseapi.com/documentation/endpoints/changes) | Which matches were added, corrected or removed since a time | Paid |

### Your key

| Call | Endpoint | What it gives | Plan |
|---|---|---|---|
| `Account.Usage` | [`GET /v1/usage`](https://tennisdatabaseapi.com/documentation/endpoints/usage) | Your plan, calls used, limits and the dates it reads | Free |

## Paging

Lists come a page at a time, up to 50 rows each. `Rows` gives the page you have. `All` goes through every page, each asked for as it is reached, and `Collect` gives the first so many:

```go
matches, err := tennis.Players.Matches(ctx, "pl_f560sfd7", nil)
if err != nil {
	return err
}
fmt.Println(len(matches.Rows())) // this page

last, err := matches.Collect(ctx, 100) // the last 100, or 0 for every one
if err != nil {
	return err
}
fmt.Println(len(last))
```

Each page is one call.

## Errors

Every error can be told apart with `errors.Is`. Those the API sends are also an `*APIError`, with `Status`, `Code`, `RequestID` and everything the API said in `Details`, such as `docs`, a link that explains it.

| Error | When |
|---|---|
| `ErrAuthentication` | No key, or one the API does not know |
| `ErrUpgradeRequired` | The endpoint or the dates are on a bigger plan, which `PlanNeeded` names |
| `ErrNotFound` | No such player, match, tournament or pair |
| `ErrInvalid` | A parameter is missing, malformed or unknown; the message names it |
| `ErrRateLimited` | Too many calls this minute, and the retries ran out |
| `ErrQuotaExceeded` | The day's or month's calls are spent |
| `ErrServer` | Something went wrong on the API's side |
| `ErrNoAnswer` | No answer came back |

```go
match, err := tennis.Matches.Get(ctx, "mt_9e5aq213")
var said *tennisdatabaseapi.APIError
switch {
case errors.Is(err, tennisdatabaseapi.ErrNotFound):
	fmt.Println("no such match")
case errors.Is(err, tennisdatabaseapi.ErrUpgradeRequired) && errors.As(err, &said):
	fmt.Println(said.Message, "Plan needed:", said.PlanNeeded)
case err != nil:
	return err // anything else, a lost connection included
default:
	fmt.Println(match.Row().String("winner.name"))
}
```

The API's own list is on the [errors page](https://tennisdatabaseapi.com/documentation/errors).

## Limits and retries

- Over the minute's limit, the client waits as long as the API asks, then tries again.
- Server errors and lost connections are tried twice more, with a growing wait.
- A spent quota, a bad request or a missing plan is an error at once.
- `tennis.Limits()` holds the limits from the last answer, and `tennis.Account.Usage` reads them in full without counting as a call.

The limits for each plan are on the [plans page](https://tennisdatabaseapi.com/pricing).

## Settings

```go
patient := tennisdatabaseapi.NewClient("",
	tennisdatabaseapi.WithTimeout(30*time.Second), // for one call
	tennisdatabaseapi.WithMaxRetries(2),
	tennisdatabaseapi.WithMaxRetryDelay(time.Minute), // a longer wait is an error instead
)
fmt.Println(patient)
```

`WithTransport` sends the calls through a transport of your own, such as one that logs or keeps answers.

Any path can also be asked for directly:

```go
seasons, err := tennis.Get(ctx, "/v1/players/{id}/seasons", tennisdatabaseapi.Params{"id": "pl_f560sfd7"})
if err != nil {
	return err
}
fmt.Println(len(seasons.Row().Rows("seasons")), "seasons")
```

## Questions

**Is there a free tennis API?** Yes. A [free key](https://tennisdatabaseapi.com/documentation/quick-start) reads yesterday's results, the next two days' fixtures, the rankings, player profiles and champions, with no card.

**Does it have live tennis scores?** Yes, on the plans with live scores, through `tennis.Matches.Live`. Each match says how many seconds old its score is.

**Does it cover the men's and the women's game?** Both, from Grand Slams to ITF events. Most calls take `Tour: "men"` or `Tour: "women"`.

**How far back do results go?** To the first Wimbledon in 1877. Matches with full statistics run mostly from 1991 for men and from 2017 for women.

**Which fields does an answer have?** Each call's page in the [documentation](https://tennisdatabaseapi.com/documentation) shows a real answer. Read it with `String`, `Int`, `Float` and `Bool`, or into a type of your own with `Decode`.

**Can several goroutines share a client?** Yes. Make one and pass it around.

**Is there a client for another language?** Yes: [Python](https://github.com/TennisDatabaseAPI/python-sdk), [JavaScript](https://github.com/TennisDatabaseAPI/javascript-sdk), [PHP](https://github.com/TennisDatabaseAPI/php-sdk) and [R](https://github.com/TennisDatabaseAPI/r-sdk).

**Can an AI assistant use it?** Yes. The API has its own [MCP server](https://tennisdatabaseapi.com/documentation/mcp) for Claude and other assistants.

**Something is wrong or missing.** For the data or your account, use the [support page](https://tennisdatabaseapi.com/support). For this client, open an [issue](https://github.com/TennisDatabaseAPI/go-sdk/issues).

## Licence

The code is MIT licensed, see [LICENSE](LICENSE). The data is under the [API's terms](https://tennisdatabaseapi.com/terms).
