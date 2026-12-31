package tennisdatabaseapi

import (
	"context"
	"reflect"
)

// MatchesService holds the calls of the group Matches. Results, fixtures, live scores and everything held about one
// match.
type MatchesService struct{ service }

// MatchesOnDayParams are the choices of Matches.OnDay. Leave out what is not needed.
type MatchesOnDayParams struct {
	Date          string `api:"date"`           // a day, as such as 2026-01-31. Day writes a time.Time this way
	Tour          string `api:"tour"`           // men or women
	Tier          string `api:"tier"`           // the level: slam, tour, challenger, itf, utr, team or other
	Tournament    string `api:"tournament"`     // a tournament id
	From          string `api:"from"`           // the first day, as such as 2026-01-31. Day writes a time.Time this way
	To            string `api:"to"`             // the last day, as such as 2026-01-31. Day writes a time.Time this way
	HasPoints     *bool  `api:"has_points"`     // true for matches held point by point only
	HasStatistics *bool  `api:"has_statistics"` // true for matches with statistics only
	Limit         int    `api:"limit"`          // rows a page, up to 50
	Page          int    `api:"page"`           // which page
	Cursor        string `api:"cursor"`         // where a page starts, from Meta.String("next_cursor")
}

// OnDay gives every singles match of a day, with scores and closing prices. date can also be today or yesterday, and
// is today when left out. date_from and date_to read a range instead, up to 366 days. Opens with a free key.
//
// GET /v1/matches
func (s *MatchesService) OnDay(ctx context.Context, params *MatchesOnDayParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/matches", with(Params{}, params))
}

// MatchesYesterdayParams are the choices of Matches.Yesterday. Leave out what is not needed.
type MatchesYesterdayParams struct {
	Tour   string `api:"tour"`   // men or women
	Tier   string `api:"tier"`   // the level: slam, tour, challenger, itf, utr, team or other
	Limit  int    `api:"limit"`  // rows a page, up to 50
	Page   int    `api:"page"`   // which page
	Cursor string `api:"cursor"` // where a page starts, from Meta.String("next_cursor")
}

// Yesterday gives yesterday's results. Opens with a free key.
//
// GET /v1/results/yesterday
func (s *MatchesService) Yesterday(ctx context.Context, params *MatchesYesterdayParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/results/yesterday", with(Params{}, params))
}

// MatchesFixturesParams are the choices of Matches.Fixtures. Leave out what is not needed.
type MatchesFixturesParams struct {
	Tour       string `api:"tour"`       // men or women
	Tier       string `api:"tier"`       // the level: slam, tour, challenger, itf, utr, team or other
	Tournament string `api:"tournament"` // a tournament id
	Player     string `api:"player"`     // a player id
	Include    string `api:"include"`    // bookmakers, markets, or both as bookmakers,markets
	Limit      int    `api:"limit"`      // rows a page, up to 50
	Page       int    `api:"page"`       // which page
	Cursor     string `api:"cursor"`     // where a page starts, from Meta.String("next_cursor")
}

// Fixtures gives matches under way and up to two days ahead, with start time, rankings and Elo. Include is bookmakers,
// markets or both with a comma between. Opens with a free key.
//
// GET /v1/fixtures
func (s *MatchesService) Fixtures(ctx context.Context, params *MatchesFixturesParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/fixtures", with(Params{}, params))
}

// MatchesLiveParams are the choices of Matches.Live. Leave out what is not needed.
type MatchesLiveParams struct {
	Tour       string `api:"tour"`       // men or women
	Tier       string `api:"tier"`       // the level: slam, tour, challenger, itf, utr, team or other
	Tournament string `api:"tournament"` // a tournament id
	Status     string `api:"status"`     // keep to matches with this status
	Player     string `api:"player"`     // a player id
	MatchID    string `api:"match_id"`   // a match id, such as mt_9e5aq213
	Limit      int    `api:"limit"`      // rows a page, up to 50
	Page       int    `api:"page"`       // which page
	Cursor     string `api:"cursor"`     // where a page starts, from Meta.String("next_cursor")
}

// Live gives singles matches in play, read every 15 seconds, and those just finished. Status is live or finished.
//
// GET /v1/live
func (s *MatchesService) Live(ctx context.Context, params *MatchesLiveParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/live", with(Params{}, params))
}

// LiveMatch gives one match in play, point by point. The id starts with lv_ and comes from Live.
//
// GET /v1/live/{id}
func (s *MatchesService) LiveMatch(ctx context.Context, liveID string) (*Response, error) {
	return s.c.Get(ctx, "/v1/live/{id}", Params{"id": liveID})
}

// MatchesLiveStatisticsParams are the choices of Matches.LiveStatistics. Leave out what is not needed.
type MatchesLiveStatisticsParams struct {
	Period string `api:"period"` // match, set_1 to set_5, or current_set
}

// LiveStatistics gives running serve and return figures of a match in play. Period is match, set_1 to set_5 or
// current_set.
//
// GET /v1/live/{id}/statistics
func (s *MatchesService) LiveStatistics(ctx context.Context, liveID string, params *MatchesLiveStatisticsParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/live/{id}/statistics", with(Params{"id": liveID}, params))
}

// MatchesLiveChangesParams are the choices of Matches.LiveChanges. Leave out what is not needed.
type MatchesLiveChangesParams struct {
	Since   string `api:"since"`    // the cursor of the last answer, for only what came after it
	Match   string `api:"match"`    // a match id
	Player  string `api:"player"`   // a player id
	Tour    string `api:"tour"`     // men or women
	Tier    string `api:"tier"`     // the level: slam, tour, challenger, itf, utr, team or other
	PerPage int    `api:"per_page"` // rows a page, up to 50
}

// LiveChanges gives only what is new in live matches: each point, game and set. Pass the last answer's
// Meta.String("next_cursor") as since to get what came after it.
//
// GET /v1/live/changes
func (s *MatchesService) LiveChanges(ctx context.Context, params *MatchesLiveChangesParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/live/changes", with(Params{}, params))
}

// Get gives one match in full, with statistics, prices, court, weather and every point. Opens with a free key.
//
// GET /v1/matches/{id}
func (s *MatchesService) Get(ctx context.Context, matchID string) (*Response, error) {
	return s.c.Get(ctx, "/v1/matches/{id}", Params{"id": matchID})
}

// Statistics gives serve and return figures for the match and each set. Opens with a free key.
//
// GET /v1/matches/{id}/statistics
func (s *MatchesService) Statistics(ctx context.Context, matchID string) (*Response, error) {
	return s.c.Get(ctx, "/v1/matches/{id}/statistics", Params{"id": matchID})
}

// Points gives every game and point, with who served and who broke. Opens with a free key.
//
// GET /v1/matches/{id}/points
func (s *MatchesService) Points(ctx context.Context, matchID string) (*Response, error) {
	return s.c.Get(ctx, "/v1/matches/{id}/points", Params{"id": matchID})
}

// Prices gives closing and opening prices, and the games, sets and score markets. Opens with a free key.
//
// GET /v1/matches/{id}/odds
func (s *MatchesService) Prices(ctx context.Context, matchID string) (*Response, error) {
	return s.c.Get(ctx, "/v1/matches/{id}/odds", Params{"id": matchID})
}

// PriceMoves gives each change of the match price before the start, timed. Opens with a free key.
//
// GET /v1/matches/{id}/moves
func (s *MatchesService) PriceMoves(ctx context.Context, matchID string) (*Response, error) {
	return s.c.Get(ctx, "/v1/matches/{id}/moves", Params{"id": matchID})
}

// PlayersService holds the calls of the group Players. Players: search, profiles, results, statistics, titles,
// rankings and head to head.
type PlayersService struct{ service }

// PlayersSearchParams are the choices of Players.Search. Leave out what is not needed.
type PlayersSearchParams struct {
	Tour   string `api:"tour"`   // men or women
	Limit  int    `api:"limit"`  // rows a page, up to 50
	Page   int    `api:"page"`   // which page
	Cursor string `api:"cursor"` // where a page starts, from Meta.String("next_cursor")
}

// Search gives find players by at least 3 letters of a name. Opens with a free key.
//
// GET /v1/players
func (s *PlayersService) Search(ctx context.Context, search string, params *PlayersSearchParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/players", with(Params{"search": search}, params))
}

// Get gives a player's profile, with wins and losses by surface. Opens with a free key.
//
// GET /v1/players/{id}
func (s *PlayersService) Get(ctx context.Context, playerID string) (*Response, error) {
	return s.c.Get(ctx, "/v1/players/{id}", Params{"id": playerID})
}

// PlayersMatchesParams are the choices of Players.Matches. Leave out what is not needed.
type PlayersMatchesParams struct {
	Season          int    `api:"season"`            // a year, such as 2026
	From            string `api:"from"`              // the first day, as such as 2026-01-31. Day writes a time.Time this way
	To              string `api:"to"`                // the last day, as such as 2026-01-31. Day writes a time.Time this way
	Surface         string `api:"surface"`           // hard, clay, grass or carpet
	Tier            string `api:"tier"`              // the level: slam, tour, challenger, itf, utr, team or other
	Round           string `api:"round"`             // a round, such as final
	Opponent        string `api:"opponent"`          // a player id
	OpponentRankMax int    `api:"opponent_rank_max"` // keep to opponents ranked this high or higher that day
	Result          string `api:"result"`            // won or lost
	Status          string `api:"status"`            // keep to matches with this status
	HasPoints       *bool  `api:"has_points"`        // true for matches held point by point only
	HasStatistics   *bool  `api:"has_statistics"`    // true for matches with statistics only
	Limit           int    `api:"limit"`             // rows a page, up to 50
	Page            int    `api:"page"`              // which page
	Cursor          string `api:"cursor"`            // where a page starts, from Meta.String("next_cursor")
}

// Matches gives a player's matches, newest first. Result is won or lost, and OpponentRankMax 10 keeps to opponents
// ranked in the top ten that day.
//
// GET /v1/players/{id}/matches
func (s *PlayersService) Matches(ctx context.Context, playerID string, params *PlayersMatchesParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/players/{id}/matches", with(Params{"id": playerID}, params))
}

// Seasons gives won and lost by season, and by surface within each. Opens with a free key.
//
// GET /v1/players/{id}/seasons
func (s *PlayersService) Seasons(ctx context.Context, playerID string) (*Response, error) {
	return s.c.Get(ctx, "/v1/players/{id}/seasons", Params{"id": playerID})
}

// PlayersStatisticsParams are the choices of Players.Statistics. Leave out what is not needed.
type PlayersStatisticsParams struct {
	Season          int    `api:"season"`            // a year, such as 2026
	Surface         string `api:"surface"`           // hard, clay, grass or carpet
	From            string `api:"from"`              // the first day, as such as 2026-01-31. Day writes a time.Time this way
	To              string `api:"to"`                // the last day, as such as 2026-01-31. Day writes a time.Time this way
	Tier            string `api:"tier"`              // the level: slam, tour, challenger, itf, utr, team or other
	Round           string `api:"round"`             // a round, such as final
	Opponent        string `api:"opponent"`          // a player id
	OpponentRankMax int    `api:"opponent_rank_max"` // keep to opponents ranked this high or higher that day
	Result          string `api:"result"`            // won or lost
	Status          string `api:"status"`            // keep to matches with this status
	BeforeMatch     string `api:"before_match"`      // a match id: only matches completed before it started
	LastN           int    `api:"last_n"`            // keep to this many of the latest matches
}

// Statistics gives serve and return figures over many matches, beside those of the opponents. Surface is hard, clay,
// grass or carpet. last_n keeps to the latest matches, and before_match to those completed before one started.
//
// GET /v1/players/{id}/statistics
func (s *PlayersService) Statistics(ctx context.Context, playerID string, params *PlayersStatisticsParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/players/{id}/statistics", with(Params{"id": playerID}, params))
}

// PlayersSeasonStatisticsParams are the choices of Players.SeasonStatistics. Leave out what is not needed.
type PlayersSeasonStatisticsParams struct {
	FromSeason int    `api:"from_season"` // the first year
	ToSeason   int    `api:"to_season"`   // the last year
	Surface    string `api:"surface"`     // hard, clay, grass or carpet
}

// SeasonStatistics gives serve and return figures season by season, beside those of the opponents.
//
// GET /v1/players/{id}/statistics/seasons
func (s *PlayersService) SeasonStatistics(ctx context.Context, playerID string, params *PlayersSeasonStatisticsParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/players/{id}/statistics/seasons", with(Params{"id": playerID}, params))
}

// PlayersTitlesParams are the choices of Players.Titles. Leave out what is not needed.
type PlayersTitlesParams struct {
	Tier string `api:"tier"` // the level: slam, tour, challenger, itf, utr, team or other
}

// Titles gives every final won and lost, by level. Opens with a free key.
//
// GET /v1/players/{id}/titles
func (s *PlayersService) Titles(ctx context.Context, playerID string, params *PlayersTitlesParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/players/{id}/titles", with(Params{"id": playerID}, params))
}

// PlayersRankingsParams are the choices of Players.Rankings. Leave out what is not needed.
type PlayersRankingsParams struct {
	From   string `api:"from"`   // the first day, as such as 2026-01-31. Day writes a time.Time this way
	To     string `api:"to"`     // the last day, as such as 2026-01-31. Day writes a time.Time this way
	Limit  int    `api:"limit"`  // rows a page, up to 50
	Page   int    `api:"page"`   // which page
	Cursor string `api:"cursor"` // where a page starts, from Meta.String("next_cursor")
}

// Rankings gives ranking and points week by week, newest first. All goes through the weeks.
//
// GET /v1/players/{id}/rankings
func (s *PlayersService) Rankings(ctx context.Context, playerID string, params *PlayersRankingsParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/players/{id}/rankings", with(Params{"id": playerID}, params))
}

// PlayersEloParams are the choices of Players.Elo. Leave out what is not needed.
type PlayersEloParams struct {
	Limit  int    `api:"limit"`  // rows a page, up to 50
	Page   int    `api:"page"`   // which page
	Cursor string `api:"cursor"` // where a page starts, from Meta.String("next_cursor")
}

// Elo gives the Elo rating now, and before every match. All goes through the matches.
//
// GET /v1/players/{id}/elo
func (s *PlayersService) Elo(ctx context.Context, playerID string, params *PlayersEloParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/players/{id}/elo", with(Params{"id": playerID}, params))
}

// PlayersHeadToHeadParams are the choices of Players.HeadToHead. Leave out what is not needed.
type PlayersHeadToHeadParams struct {
	Limit  int    `api:"limit"`  // rows a page, up to 50
	Page   int    `api:"page"`   // which page
	Cursor string `api:"cursor"` // where a page starts, from Meta.String("next_cursor")
}

// HeadToHead gives every meeting of two players. Meta.Row("wins") has the count for each.
//
// GET /v1/h2h/{a}/{b}
func (s *PlayersService) HeadToHead(ctx context.Context, playerID string, opponentID string, params *PlayersHeadToHeadParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/h2h/{a}/{b}", with(Params{"a": playerID, "b": opponentID}, params))
}

// PlayersHeadToHeadStatisticsParams are the choices of Players.HeadToHeadStatistics. Leave out what is not needed.
type PlayersHeadToHeadStatisticsParams struct {
	Surface string `api:"surface"` // hard, clay, grass or carpet
	Season  int    `api:"season"`  // a year, such as 2026
	Tier    string `api:"tier"`    // the level: slam, tour, challenger, itf, utr, team or other
}

// HeadToHeadStatistics gives two players' serve and return figures added up over their matches against each other.
//
// GET /v1/h2h/{a}/{b}/statistics
func (s *PlayersService) HeadToHeadStatistics(ctx context.Context, playerID string, opponentID string, params *PlayersHeadToHeadStatisticsParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/h2h/{a}/{b}/statistics", with(Params{"a": playerID, "b": opponentID}, params))
}

// RankingsService holds the calls of the group Rankings. The ranking lists, now and on any date, and Elo.
type RankingsService struct{ service }

// RankingsCurrentParams are the choices of Rankings.Current. Leave out what is not needed.
type RankingsCurrentParams struct {
	Tour   string `api:"tour"`   // men or women
	Limit  int    `api:"limit"`  // rows a page, up to 50
	Page   int    `api:"page"`   // which page
	Cursor string `api:"cursor"` // where a page starts, from Meta.String("next_cursor")
}

// Current gives the singles rankings now, with each player's highest ranking and Elo. Opens with a free key.
//
// GET /v1/rankings
func (s *RankingsService) Current(ctx context.Context, params *RankingsCurrentParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/rankings", with(Params{}, params))
}

// RankingsOnDateParams are the choices of Rankings.OnDate. Leave out what is not needed.
type RankingsOnDateParams struct {
	Tour   string `api:"tour"`   // men or women
	List   string `api:"list"`   // singles or, for women, doubles
	Limit  int    `api:"limit"`  // rows a page, up to 50
	Page   int    `api:"page"`   // which page
	Cursor string `api:"cursor"` // where a page starts, from Meta.String("next_cursor")
}

// OnDate gives the list of the week of a date, men from 1973 and women from 2003. List is singles or, for women,
// doubles.
//
// GET /v1/rankings/{date}
func (s *RankingsService) OnDate(ctx context.Context, date string, params *RankingsOnDateParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/rankings/{date}", with(Params{"date": date}, params))
}

// RankingsEloParams are the choices of Rankings.Elo. Leave out what is not needed.
type RankingsEloParams struct {
	Tour    string `api:"tour"`    // men or women
	Surface string `api:"surface"` // hard, clay, grass or carpet
	Limit   int    `api:"limit"`   // rows a page, up to 50
	Page    int    `api:"page"`    // which page
	Cursor  string `api:"cursor"`  // where a page starts, from Meta.String("next_cursor")
}

// Elo gives the players Elo rates highest, overall or on one surface. Surface is all, hard, clay or grass. Opens with
// a free key.
//
// GET /v1/elo
func (s *RankingsService) Elo(ctx context.Context, params *RankingsEloParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/elo", with(Params{}, params))
}

// TournamentsService holds the calls of the group Tournaments. Tournaments, their seasons, draws and champions, and
// the week's calendar.
type TournamentsService struct{ service }

// TournamentsSearchParams are the choices of Tournaments.Search. Leave out what is not needed.
type TournamentsSearchParams struct {
	Search string `api:"search"` // part of a name
	Tour   string `api:"tour"`   // men or women
	Tier   string `api:"tier"`   // the level: slam, tour, challenger, itf, utr, team or other
	Limit  int    `api:"limit"`  // rows a page, up to 50
	Page   int    `api:"page"`   // which page
	Cursor string `api:"cursor"` // where a page starts, from Meta.String("next_cursor")
}

// Search gives tournaments by name, tour or tier. Opens with a free key.
//
// GET /v1/tournaments
func (s *TournamentsService) Search(ctx context.Context, params *TournamentsSearchParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/tournaments", with(Params{}, params))
}

// Get gives a tournament and every season held. Opens with a free key.
//
// GET /v1/tournaments/{id}
func (s *TournamentsService) Get(ctx context.Context, tournamentID string) (*Response, error) {
	return s.c.Get(ctx, "/v1/tournaments/{id}", Params{"id": tournamentID})
}

// Champions gives the final of every season, and who has won it most. Opens with a free key.
//
// GET /v1/tournaments/{id}/champions
func (s *TournamentsService) Champions(ctx context.Context, tournamentID string) (*Response, error) {
	return s.c.Get(ctx, "/v1/tournaments/{id}/champions", Params{"id": tournamentID})
}

// TournamentsSeasonParams are the choices of Tournaments.Season. Leave out what is not needed.
type TournamentsSeasonParams struct {
	HasPoints     *bool  `api:"has_points"`     // true for matches held point by point only
	HasStatistics *bool  `api:"has_statistics"` // true for matches with statistics only
	Limit         int    `api:"limit"`          // rows a page, up to 50
	Page          int    `api:"page"`           // which page
	Cursor        string `api:"cursor"`         // where a page starts, from Meta.String("next_cursor")
}

// Season gives every match of one season.
//
// GET /v1/tournaments/{id}/{season}
func (s *TournamentsService) Season(ctx context.Context, tournamentID string, season int, params *TournamentsSeasonParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/tournaments/{id}/{season}", with(Params{"id": tournamentID, "season": season}, params))
}

// Draw gives one season round by round, with seeds and entry.
//
// GET /v1/tournaments/{id}/{season}/draw
func (s *TournamentsService) Draw(ctx context.Context, tournamentID string, season int) (*Response, error) {
	return s.c.Get(ctx, "/v1/tournaments/{id}/{season}/draw", Params{"id": tournamentID, "season": season})
}

// TournamentsCalendarParams are the choices of Tournaments.Calendar. Leave out what is not needed.
type TournamentsCalendarParams struct {
	Date    string `api:"date"`    // a day, as such as 2026-01-31. Day writes a time.Time this way
	Tour    string `api:"tour"`    // men or women
	Tier    string `api:"tier"`    // the level: slam, tour, challenger, itf, utr, team or other
	Season  int    `api:"season"`  // a year, such as 2026
	From    string `api:"from"`    // the first day, as such as 2026-01-31. Day writes a time.Time this way
	To      string `api:"to"`      // the last day, as such as 2026-01-31. Day writes a time.Time this way
	Surface string `api:"surface"` // hard, clay, grass or carpet
	Limit   int    `api:"limit"`   // rows a page, up to 50
	Page    int    `api:"page"`    // which page
	Cursor  string `api:"cursor"`  // where a page starts, from Meta.String("next_cursor")
}

// Calendar gives the events played in the week of a date, this week when left out. season, or date_from and date_to,
// read further. Opens with a free key.
//
// GET /v1/calendar
func (s *TournamentsService) Calendar(ctx context.Context, params *TournamentsCalendarParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/calendar", with(Params{}, params))
}

// DoublesService holds the calls of the group Doubles. Doubles matches and pairs.
type DoublesService struct{ service }

// DoublesOnDayParams are the choices of Doubles.OnDay. Leave out what is not needed.
type DoublesOnDayParams struct {
	Date   string `api:"date"`   // a day, as such as 2026-01-31. Day writes a time.Time this way
	Tour   string `api:"tour"`   // men or women
	Tier   string `api:"tier"`   // the level: slam, tour, challenger, itf, utr, team or other
	Limit  int    `api:"limit"`  // rows a page, up to 50
	Page   int    `api:"page"`   // which page
	Cursor string `api:"cursor"` // where a page starts, from Meta.String("next_cursor")
}

// OnDay gives every doubles match of a day, yesterday when left out, with both pairs and the score.
//
// GET /v1/doubles
func (s *DoublesService) OnDay(ctx context.Context, params *DoublesOnDayParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/doubles", with(Params{}, params))
}

// Statistics gives each pair's serve and return figures, where the match has them.
//
// GET /v1/doubles/matches/{id}/statistics
func (s *DoublesService) Statistics(ctx context.Context, matchID string) (*Response, error) {
	return s.c.Get(ctx, "/v1/doubles/matches/{id}/statistics", Params{"id": matchID})
}

// Points gives every game and point, where the match has them.
//
// GET /v1/doubles/matches/{id}/points
func (s *DoublesService) Points(ctx context.Context, matchID string) (*Response, error) {
	return s.c.Get(ctx, "/v1/doubles/matches/{id}/points", Params{"id": matchID})
}

// DoublesPairParams are the choices of Doubles.Pair. Leave out what is not needed.
type DoublesPairParams struct {
	Limit  int    `api:"limit"`  // rows a page, up to 50
	Page   int    `api:"page"`   // which page
	Cursor string `api:"cursor"` // where a page starts, from Meta.String("next_cursor")
}

// Pair gives a pair's record together. All goes through their matches, newest first.
//
// GET /v1/doubles/pairs/{id}
func (s *DoublesService) Pair(ctx context.Context, pairID string, params *DoublesPairParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/doubles/pairs/{id}", with(Params{"id": pairID}, params))
}

// MarketsService holds the calls of the group Markets. What closing prices have said about results, counted over the
// whole archive.
type MarketsService struct{ service }

// Accuracy gives how often the closing favourite won, by price, level, surface and season. Opens with a free key.
//
// GET /v1/markets/accuracy
func (s *MarketsService) Accuracy(ctx context.Context) (*Response, error) {
	return s.c.Get(ctx, "/v1/markets/accuracy", nil)
}

// Upsets gives the biggest upsets at Grand Slam and tour level, by closing price. Opens with a free key.
//
// GET /v1/markets/upsets
func (s *MarketsService) Upsets(ctx context.Context) (*Response, error) {
	return s.c.Get(ctx, "/v1/markets/upsets", nil)
}

// Margins gives each bookmaker's average margin since the start of last year.
//
// GET /v1/markets/margins
func (s *MarketsService) Margins(ctx context.Context) (*Response, error) {
	return s.c.Get(ctx, "/v1/markets/margins", nil)
}

// RecordsService holds the calls of the group Records. Who has won most.
type RecordsService struct{ service }

// RecordsAllTimeParams are the choices of Records.AllTime. Leave out what is not needed.
type RecordsAllTimeParams struct {
	Tour string `api:"tour"` // men or women
}

// AllTime gives the most matches won and the most titles, all time. Opens with a free key.
//
// GET /v1/records
func (s *RecordsService) AllTime(ctx context.Context, params *RecordsAllTimeParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/records", with(Params{}, params))
}

// RecordsSeasonParams are the choices of Records.Season. Leave out what is not needed.
type RecordsSeasonParams struct {
	Tour string `api:"tour"` // men or women
}

// Season gives the most matches won and the most titles in one season. Opens with a free key.
//
// GET /v1/records/{season}
func (s *RecordsService) Season(ctx context.Context, season int, params *RecordsSeasonParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/records/{season}", with(Params{"season": season}, params))
}

// DatabaseService holds the calls of the group Database. What is held, how current it is, and one search over it all.
type DatabaseService struct{ service }

// Search gives players and tournaments together, by at least 2 letters of a name. Opens with a free key.
//
// GET /v1/search
func (s *DatabaseService) Search(ctx context.Context, q string) (*Response, error) {
	return s.c.Get(ctx, "/v1/search", Params{"q": q})
}

// DatabaseCoverageParams are the choices of Database.Coverage. Leave out what is not needed.
type DatabaseCoverageParams struct {
	Season int    `api:"season"` // a year, such as 2026
	Tour   string `api:"tour"`   // men or women
	Tier   string `api:"tier"`   // the level: slam, tour, challenger, itf, utr, team or other
}

// Coverage gives what is held, season by season. Opens with a free key.
//
// GET /v1/meta/coverage
func (s *DatabaseService) Coverage(ctx context.Context, params *DatabaseCoverageParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/meta/coverage", with(Params{}, params))
}

// Freshness gives the newest day held of each kind of data. Not counted as a call. Opens with a free key.
//
// GET /v1/freshness
func (s *DatabaseService) Freshness(ctx context.Context) (*Response, error) {
	return s.c.Get(ctx, "/v1/freshness", nil)
}

// DatabaseChangesParams are the choices of Database.Changes. Leave out what is not needed.
type DatabaseChangesParams struct {
	Since   string `api:"since"`    // a moment, such as 2026-01-31T19:00:00Z. Moment writes a time.Time this way
	Dataset string `api:"dataset"`  // matches, points, statistics or odds
	Tour    string `api:"tour"`     // men or women
	PerPage int    `api:"per_page"` // rows a page, up to 50
	Cursor  string `api:"cursor"`   // where a page starts, from Meta.String("next_cursor")
}

// Changes gives which matches were added, corrected or removed since a time in UTC, the last 24 hours when left out.
// Dataset is matches, points, statistics or odds.
//
// GET /v1/changes
func (s *DatabaseService) Changes(ctx context.Context, params *DatabaseChangesParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/changes", with(Params{}, params))
}

// AccountService holds the calls of the group Account. Your key.
type AccountService struct{ service }

// Usage gives your plan, calls used, limits and the dates it reads. Not counted as a call. Opens with a free key.
//
// GET /v1/usage
func (s *AccountService) Usage(ctx context.Context) (*Response, error) {
	return s.c.Get(ctx, "/v1/usage", nil)
}

// with adds the choices that were made to the parameters.
func with[T any](p Params, choices *T) Params {
	if choices == nil {
		return p
	}
	v := reflect.ValueOf(choices).Elem()
	for i := range v.NumField() {
		if f := v.Field(i); !f.IsZero() {
			p[v.Type().Field(i).Tag.Get("api")] = reflect.Indirect(f).Interface()
		}
	}
	return p
}
