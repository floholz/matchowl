package h2h

import (
	"net/http"
	"time"

	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"

	"github.com/floholz/matchowl/internal/clock"
	"github.com/floholz/matchowl/internal/pools"
	"github.com/floholz/matchowl/internal/tournaments"
)

// person is the member slice the client renders; nil = the Ghost.
type person struct {
	UserID       string `json:"userId"`
	Name         string `json:"name"`
	Avatar       string `json:"avatar"`
	AvatarPreset string `json:"avatarPreset"`
	Role         string `json:"role"`
}

type people struct {
	app   core.App
	cache map[string]*person
}

func (p *people) get(uid string) *person {
	if uid == Ghost {
		return nil
	}
	if v, ok := p.cache[uid]; ok {
		return v
	}
	u, err := p.app.FindRecordById("users", uid)
	v := &person{UserID: uid, Name: "Former member"}
	if err == nil {
		v.Name, v.Avatar, v.AvatarPreset, v.Role = u.GetString("name"), u.GetString("avatar"), u.GetString("avatarPreset"), u.GetString("role")
	}
	p.cache[uid] = v
	return v
}

func iso(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

// roundView renders one round. Open rounds carry provisional results
// computed now; closed rounds their frozen ones. withBreakdown adds the
// per-member, per-match points (the round page).
func roundView(app core.App, lg *core.Record, row *core.Record, pp *people, withBreakdown bool) map[string]any {
	res := ResultsOf(row)
	if res == nil {
		if r, err := Compute(app, lg, row); err == nil {
			res = r
		} else {
			res = &Results{}
		}
	}
	closed := row.GetString("status") == "closed"
	shown := revealed(app, res.Picks, closed)
	pairs := make([]map[string]any, 0, len(res.Pairs))
	for _, p := range res.Pairs {
		var savesA, savesB int
		if up := shown[p.A]; up != nil {
			savesA = len(up.Saves)
		}
		if up := shown[p.B]; up != nil {
			savesB = len(up.Saves)
		}
		pairs = append(pairs, map[string]any{
			"a": pp.get(p.A), "b": pp.get(p.B),
			"scoreA": p.ScoreA, "scoreB": p.ScoreB, "ptsA": p.PtsA, "ptsB": p.PtsB,
			// Revealed picks, each on the side of whoever played them: save
			// calls that have kicked off, and whether their ban is out.
			"savesA": savesA, "savesB": savesB,
			"banUsedA": p.B != Ghost && shown[p.A] != nil && shown[p.A].Ban != "",
			"banUsedB": shown[p.B] != nil && shown[p.B].Ban != "",
		})
	}
	var ids []string
	_ = row.UnmarshalJSONField("matches", &ids)
	v := map[string]any{
		"key":          row.GetString("key"),
		"label":        row.GetString("label"),
		"num":          row.GetInt("num"),
		"ordinal":      row.GetInt("ordinal"),
		"status":       row.GetString("status"),
		"firstKickoff": iso(row.GetDateTime("firstKickoff").Time()),
		"closesAt":     iso(row.GetDateTime("closesAt").Time()),
		"pairs":        pairs,
		"matches":      len(ids),
		"counted":      len(res.Counted),
		"ghost":        res.Ghost,
		// false: kicked off before the pool's startDate — off the table.
		"counts": Counts(lg, row),
	}
	if withBreakdown {
		v["matchIds"] = ids
		v["countedIds"] = res.Counted
		v["breakdown"] = res.Breakdown
		v["picks"] = shown
	}
	return v
}

// picksView is the picks panel for one member and round: the round's
// matches with the member's own save calls and ban, what the rival has
// revealed, and the allowance left.
func picksView(app core.App, lg *core.Record, uid string, r tournaments.Round, pp *people) map[string]any {
	now := clock.Now(app)
	all := picksFor(app, lg.Id, r.Key)
	mine := all[uid]
	if mine == nil {
		mine = &UserPicks{Saves: []string{}}
	}
	rival, in := rivalOf(app, lg, r.Key, uid)
	var rivalPicks *UserPicks
	if in && rival != Ghost {
		rivalPicks = revealed(app, all, false)[rival]
	}
	closed := false
	status := "upcoming"
	// My duel points per counted match (save calls and the rival's ban
	// applied), once the round has opened.
	var points map[string]int
	counted := map[string]bool{}
	if row, _ := app.FindFirstRecordByFilter("h2h_rounds", "pool = {:p} && key = {:k}",
		map[string]any{"p": lg.Id, "k": r.Key}); row != nil {
		status = row.GetString("status")
		closed = status == "closed"
		res := ResultsOf(row)
		if res == nil {
			res, _ = Compute(app, lg, row)
		}
		if res != nil {
			points = res.Breakdown[uid]
			for _, id := range res.Counted {
				counted[id] = true
			}
		}
	}
	structures := tournaments.NewStructureCache(app)
	matches := make([]map[string]any, 0, len(r.MatchIDs))
	for _, id := range r.MatchIDs {
		m, err := app.FindRecordById("matches", id)
		if err != nil {
			continue
		}
		v := matchView(app, m, now)
		v["knockout"] = structures.IsKnockoutMatch(m)
		if counted[id] {
			v["points"] = points[id] // missing = 0
		}
		if t, err := app.FindFirstRecordByFilter("tips", "user = {:u} && match = {:m}",
			map[string]any{"u": uid, "m": id}); err == nil {
			v["tip"] = map[string]any{"ftHome": t.GetInt("ftHome"), "ftAway": t.GetInt("ftAway")}
		} else {
			v["tip"] = nil
		}
		v["saved"] = mine.saved(id)
		v["banned"] = mine.Ban == id
		v["rivalSaved"] = rivalPicks != nil && rivalPicks.saved(id)
		v["rivalBanned"] = rivalPicks != nil && rivalPicks.Ban == id
		matches = append(matches, v)
	}
	allow := lg.GetInt("saveCalls")
	if allow < 1 {
		allow = 1
	}
	out := map[string]any{
		"round": map[string]any{
			"key": r.Key, "label": r.Label, "num": r.Num, "status": status,
			"firstKickoff": iso(r.First), "closesAt": iso(r.Last.Add(CloseGrace)),
		},
		"saveCalls":     allow,
		"saveCallsLeft": allow - len(mine.Saves),
		"mine":          mine,
		"paired":        in,
		"rival":         pp.get(rival), // nil = the Ghost (or not paired)
		"ghost":         in && rival == Ghost,
		"closed":        closed,
		"matches":       matches,
	}
	return out
}

// nextView previews the round that opens next: which matchday, when, and
// its pairings (the kept preview, next.go) — the "who do I play next".
func nextView(app core.App, lg *core.Record, rows []*core.Record, pp *people) map[string]any {
	if r := nextRound(app, lg, rows, clock.Now(app)); r != nil {
		pairs := make([]map[string]any, 0)
		for _, p := range upcoming(app, lg, len(rows)) {
			pairs = append(pairs, map[string]any{"a": pp.get(p.A), "b": pp.get(p.B)})
		}
		return map[string]any{
			"key": r.Key, "label": r.Label, "num": r.Num,
			"firstKickoff": iso(r.First), "closesAt": iso(r.Last.Add(CloseGrace)),
			"matches": len(r.MatchIDs), "pairs": pairs,
		}
	}
	return nil
}

// matchPoolView is one head-to-head pool's take on one match for a
// member: the allowance left, the member's own picks on it, and who the
// rival is — what the tip drawer needs to offer the star and the ban.
func matchPoolView(app core.App, lg *core.Record, uid string, m *core.Record, r tournaments.Round, pp *people) map[string]any {
	now := clock.Now(app)
	all := picksFor(app, lg.Id, r.Key)
	mine := all[uid]
	if mine == nil {
		mine = &UserPicks{Saves: []string{}}
	}
	rival, in := rivalOf(app, lg, r.Key, uid)
	closed := false
	if row, _ := app.FindFirstRecordByFilter("h2h_rounds", "pool = {:p} && key = {:k}",
		map[string]any{"p": lg.Id, "k": r.Key}); row != nil {
		closed = row.GetString("status") == "closed"
	}
	allow := lg.GetInt("saveCalls")
	if allow < 1 {
		allow = 1
	}
	locked := !now.Before(m.GetDateTime("kickoff").Time())
	v := map[string]any{
		"poolId":        lg.Id,
		"name":          lg.GetString("name"),
		"round":         RoundName(r.Label, r.Num),
		"saveCalls":     allow,
		"saveCallsLeft": allow - len(mine.Saves),
		"saved":         mine.saved(m.Id),
		"banned":        mine.Ban == m.Id,
		"banElsewhere":  mine.Ban != "" && mine.Ban != m.Id,
		"paired":        in,
		"ghost":         in && rival == Ghost,
		"rival":         pp.get(rival),
		"locked":        locked,
		"closed":        closed,
	}
	if locked && in && rival != Ghost {
		if rp := revealed(app, all, closed)[rival]; rp != nil {
			v["rivalSaved"] = rp.saved(m.Id)
			v["rivalBanned"] = rp.Ban == m.Id
		}
	}
	return v
}

// Register wires the head-to-head routes and the job.
func Register(app core.App, se *core.ServeEvent) {
	app.Cron().MustAdd("h2h-tick", "*/5 * * * *", func() { Tick(app) })
	registerMe(app, se)
	registerRosterHooks(app)

	// GET /api/h2h/match/{id} — the caller's head-to-head pools that play
	// this match's season, each with the caller's picks on the match. Empty
	// when none: the tip drawer then shows nothing extra.
	se.Router.GET("/api/h2h/match/{id}", func(e *core.RequestEvent) error {
		m, err := app.FindRecordById("matches", e.Request.PathValue("id"))
		if err != nil {
			return e.JSON(http.StatusNotFound, map[string]string{"error": "no such match"})
		}
		mems, _ := app.FindRecordsByFilter("pool_members", "user = {:u}", "", 0, 0,
			map[string]any{"u": e.Auth.Id})
		pp := &people{app: app, cache: map[string]*person{}}
		out := make([]map[string]any, 0)
		for _, mem := range mems {
			lg, err := app.FindRecordById("pools", mem.GetString("pool"))
			if err != nil || lg.GetString("mode") != pools.ModeH2H || pools.Season(lg) != m.GetString("tournament") {
				continue
			}
			r, err := roundOf(app, lg, m)
			if err != nil {
				continue // a matchday this pool does not play
			}
			out = append(out, matchPoolView(app, lg, e.Auth.Id, m, *r, pp))
		}
		return e.JSON(http.StatusOK, map[string]any{"pools": out})
	}).Bind(apis.RequireAuth())

	member := func(e *core.RequestEvent) (*core.Record, error) {
		id := e.Request.PathValue("id")
		if _, err := app.FindFirstRecordByFilter("pool_members", "pool = {:l} && user = {:u}",
			map[string]any{"l": id, "u": e.Auth.Id}); err != nil {
			return nil, e.JSON(http.StatusForbidden, map[string]string{"error": "not a member of this pool"})
		}
		lg, err := app.FindRecordById("pools", id)
		if err != nil {
			return nil, e.JSON(http.StatusNotFound, map[string]string{"error": "pool not found"})
		}
		if lg.GetString("mode") != pools.ModeH2H {
			return nil, e.JSON(http.StatusBadRequest, map[string]string{"error": "this pool is not head-to-head"})
		}
		return lg, nil
	}

	g := se.Router.Group("/api/pools/{id}/h2h")
	g.Bind(apis.RequireAuth())

	// GET /api/pools/{id}/h2h — the table, every round (open ones with
	// provisional scores), the round to show first (an opened round's key,
	// or the next round's once it has the focus), and the next pairing.
	g.GET("", func(e *core.RequestEvent) error {
		lg, err := member(e)
		if err != nil {
			return err
		}
		_ = TickPool(app, lg)
		rows, err := roundRows(app, lg.Id)
		if err != nil {
			return err
		}
		pp := &people{app: app, cache: map[string]*person{}}
		// The round to headline: the earliest open one (a round can open
		// early when one of its matches was pulled forward), else the last
		// closed one.
		views := make([]map[string]any, 0, len(rows))
		current, firstOpen := "", ""
		for _, row := range rows {
			views = append(views, roundView(app, lg, row, pp, false))
			current = row.GetString("key")
			if firstOpen == "" && row.GetString("status") == "open" {
				firstOpen = current
			}
		}
		if firstOpen != "" {
			current = firstOpen
		} else if now := clock.Now(app); focusNext(rows, nextRound(app, lg, rows, now), now) {
			// Between rounds the next duel takes over (focus.go).
			current = nextRound(app, lg, rows, now).Key
		}
		var first tournaments.Round
		if pr := playable(app, lg, pools.Season(lg)); len(pr) > 0 {
			first = pr[0]
		}
		return e.JSON(http.StatusOK, map[string]any{
			"table":      Table(app, lg, rows),
			"rounds":     views,
			"current":    current,
			"next":       nextView(app, lg, rows, pp),
			"firstRound": map[string]any{"key": first.Key, "label": first.Label, "firstKickoff": iso(first.First)},
			"saveCalls":  lg.GetInt("saveCalls"),
		})
	})

	// GET /api/pools/{id}/h2h/picks?round=<key> — my save calls and ban for
	// a round (default: the headline round, else the next one), with what
	// the rival has revealed.
	g.GET("/picks", func(e *core.RequestEvent) error {
		lg, err := member(e)
		if err != nil {
			return err
		}
		key := e.Request.URL.Query().Get("round")
		var round *tournaments.Round
		for _, r := range playable(app, lg, pools.Season(lg)) {
			if key == "" {
				// Default: the earliest round that has not closed.
				row, _ := app.FindFirstRecordByFilter("h2h_rounds", "pool = {:p} && key = {:k}",
					map[string]any{"p": lg.Id, "k": r.Key})
				if row == nil || row.GetString("status") != "closed" {
					round = &r
					break
				}
			} else if r.Key == key {
				round = &r
				break
			}
		}
		if round == nil {
			return e.JSON(http.StatusNotFound, map[string]string{"error": "no such matchday"})
		}
		pp := &people{app: app, cache: map[string]*person{}}
		return e.JSON(http.StatusOK, picksView(app, lg, e.Auth.Id, *round, pp))
	})

	// POST /api/pools/{id}/h2h/picks { "match", "kind": "save"|"ban", "on": true|false }
	g.POST("/picks", func(e *core.RequestEvent) error {
		lg, err := member(e)
		if err != nil {
			return err
		}
		var body struct {
			Match string `json:"match"`
			Kind  string `json:"kind"`
			On    *bool  `json:"on"`
		}
		if err := e.BindBody(&body); err != nil {
			return e.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}
		on := body.On == nil || *body.On
		if err := SetPick(app, lg, e.Auth.Id, body.Match, body.Kind, on); err != nil {
			if pe, ok := err.(*PickError); ok {
				return e.JSON(pe.Status, map[string]string{"error": pe.Msg})
			}
			return err
		}
		m, _ := app.FindRecordById("matches", body.Match)
		var round *tournaments.Round
		if m != nil {
			round, _ = roundOf(app, lg, m)
		}
		if round == nil {
			return e.JSON(http.StatusOK, map[string]any{"ok": true})
		}
		pp := &people{app: app, cache: map[string]*person{}}
		return e.JSON(http.StatusOK, picksView(app, lg, e.Auth.Id, *round, pp))
	})

	// GET /api/pools/{id}/h2h/round?key=<stage|label> — one round with the
	// per-match breakdown behind every score.
	g.GET("/round", func(e *core.RequestEvent) error {
		lg, err := member(e)
		if err != nil {
			return err
		}
		row, err := app.FindFirstRecordByFilter("h2h_rounds", "pool = {:p} && key = {:k}",
			map[string]any{"p": lg.Id, "k": e.Request.URL.Query().Get("key")})
		if err != nil {
			return e.JSON(http.StatusNotFound, map[string]string{"error": "no such round"})
		}
		pp := &people{app: app, cache: map[string]*person{}}
		return e.JSON(http.StatusOK, roundView(app, lg, row, pp, true))
	})
}
