package kernel

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
)

// What a run cost is worked out when somebody asks, from the usage and the
// prices that the end entry of each model call holds. It is stored nowhere: a
// stored sum stays wrong when its formula was wrong.

// Cost is what the model calls of one run or of several cost, at list prices.
type Cost struct {
	// Cost is the sum in US dollars, or nil when the cost of one call is not
	// known. It is never 0 for that reason.
	Cost *float64 `json:"cost"`
	// Known is the sum of the calls whose cost is known.
	Known float64 `json:"known_cost"`
	Calls int     `json:"calls"` // that have ended
	// Open are the calls of runs at work that have not ended. No sum holds
	// them yet.
	Open    int           `json:"open_calls"`
	Unknown []UnknownCost `json:"unknown"`
}

// UnknownCost are the calls to one model whose cost is not known for one
// reason.
type UnknownCost struct {
	Model string `json:"model"` // empty when that is not known either
	Calls int    `json:"calls"`
	Why   string `json:"why"`
}

func (c *Cost) add(o Cost) {
	c.Known += o.Known
	c.Calls += o.Calls
	c.Open += o.Open
	for _, u := range o.Unknown {
		c.addUnknown(u)
	}
}

func (c *Cost) addUnknown(u UnknownCost) {
	for i, have := range c.Unknown {
		if have.Model == u.Model && have.Why == u.Why {
			c.Unknown[i].Calls += u.Calls
			return
		}
	}
	c.Unknown = append(c.Unknown, u)
}

// settled gives the cost as a reader gets it, to a billionth of a dollar: the
// rest is what floating point leaves.
func (c Cost) settled() Cost {
	c.Known = math.Round(c.Known*1e9) / 1e9
	if c.Unknown == nil {
		c.Unknown = []UnknownCost{}
		known := c.Known
		c.Cost = &known
	}
	return c
}

// String says the cost in one line, for a person.
func (c Cost) String() string {
	line := fmt.Sprintf("$%.4f", c.Known)
	if len(c.Unknown) > 0 {
		var calls int
		var why []string
		for _, u := range c.Unknown {
			calls += u.Calls
			why = append(why, strings.TrimPrefix(u.Model+": "+u.Why, ": "))
		}
		line = fmt.Sprintf("not known: %d of %s with no known cost (%s), and %s for the rest", calls, modelCalls(c.Calls), strings.Join(why, "; "), line)
	} else {
		line += " for " + modelCalls(c.Calls)
	}
	if c.Open > 0 {
		line += fmt.Sprintf(" so far, and %s at work", modelCalls(c.Open))
	}
	return line
}

func modelCalls(n int) string {
	if n == 1 {
		return "1 model call"
	}
	return fmt.Sprintf("%d model calls", n)
}

// Why the cost of a call is not known.
const (
	whyNoPrice   = "the list of prices does not name the model"
	whyNoPrices  = "the call was recorded before Loom kept prices"
	whyBrokenOff = "the reply did not end, so its tokens are not all counted"
	whyNoReply   = "no reply came, so nobody can say whether it was paid for"
	whyNoUsage   = "the reply does not say how many tokens it took"
	whyNoEnd     = "the end of the call was not recorded"
	whyNoCalls   = "the run is from before Loom recorded model calls, and each of its conversations counts as one here"
	whyTier      = "the call was not made at list price"
	whyFast      = "the list has no price for fast mode of the model"
	whySearch    = "the model searched the web itself, and the list has no price for that"
)

// endedCall is what the end entry of a model call says about its cost.
type endedCall struct {
	Model      string `json:"model"`
	HTTPStatus int    `json:"http_status"`
	StopReason string `json:"stop_reason"`
	Error      string `json:"error"`
	Usage      *struct {
		Input      int64 `json:"input_tokens"`
		Output     int64 `json:"output_tokens"`
		CacheRead  int64 `json:"cache_read_input_tokens"`
		CacheWrite int64 `json:"cache_creation_input_tokens"`
		ByLifetime *struct {
			FiveMinutes int64 `json:"ephemeral_5m_input_tokens"`
			OneHour     int64 `json:"ephemeral_1h_input_tokens"`
		} `json:"cache_creation"`
		Tier   string `json:"service_tier"`
		Speed  string `json:"speed"`
		Geo    string `json:"inference_geo"`
		Server *struct {
			WebSearches int64 `json:"web_search_requests"`
		} `json:"server_tool_use"`
	} `json:"usage"`
	Prices *struct {
		Known     bool   `json:"known"`
		Model     string `json:"model"`
		PerTokens int64  `json:"per_tokens"`
		prices
	} `json:"prices"`
}

// cost works out what the call cost, or says why nobody can.
func (c endedCall) cost() (dollars float64, why string) {
	u := c.Usage
	switch {
	case c.HTTPStatus == 0 && strings.Contains(c.Error, "dial "):
		return 0, "" // it never reached the model API
	case c.HTTPStatus == 0:
		return 0, whyNoReply
	case c.HTTPStatus < 200 || c.HTTPStatus > 299:
		return 0, "" // an error reply is not paid for
	case u == nil:
		return 0, whyNoUsage
	case c.StopReason == "":
		// The output is counted only at the end of a reply.
		return 0, whyBrokenOff
	case c.Prices == nil:
		return 0, whyNoPrices
	case !c.Prices.Known || c.Prices.PerTokens == 0:
		return 0, whyNoPrice
	case u.Tier != "" && u.Tier != "standard":
		return 0, whyTier
	case u.Server != nil && u.Server.WebSearches > 0:
		return 0, whySearch
	}
	p := c.Prices.tokenPrices
	// The length of a prompt holds its cached part too, and each call is
	// priced on its own.
	if long := c.Prices.LongPrompt; long != nil && u.Input+u.CacheRead+u.CacheWrite > long.OverTokens {
		p = long.tokenPrices
	}
	if u.Speed == "fast" {
		if c.Prices.Fast == nil {
			return 0, whyFast
		}
		p = *c.Prices.Fast
	}
	// With no lifetime said, a write is one of five minutes: the default.
	write5m, write1h := u.CacheWrite, int64(0)
	if u.ByLifetime != nil {
		write5m, write1h = u.ByLifetime.FiveMinutes, u.ByLifetime.OneHour
	}
	sum := float64(u.Input)*p.Input + float64(write5m)*p.CacheWrite5m + float64(write1h)*p.CacheWrite1h +
		float64(u.CacheRead)*p.CacheRead + float64(u.Output)*p.Output
	if u.Geo == "us" && c.Prices.USMultiplier != 0 {
		sum *= c.Prices.USMultiplier
	}
	return sum / float64(c.Prices.PerTokens), ""
}

// CostQuery picks the runs whose cost is asked for. The zero value picks every
// run.
type CostQuery struct {
	Run   string    // only this run
	Kind  string    // only runs that an actor of this kind started
	Name  string    // and of this name, when it is not empty
	Since time.Time // only runs that were started at this time or later
}

// RunCost is what one run cost, with all of its inner runs.
type RunCost struct {
	Run       string `json:"run"`
	Workflow  string `json:"workflow"`
	Status    Status `json:"status"`
	Started   string `json:"started"` // RFC 3339
	StartedBy Actor  `json:"started_by"`
	Cost
}

// Costs returns what the runs of the query cost, the newest first, and the sum
// of them. An inner run counts in its outer run, and has a row only when the
// query names it. An unknown run gives ErrRunNotFound.
func (s *SQLite) Costs(q CostQuery) (Cost, []RunCost, error) {
	starters, err := s.Starters()
	if err != nil {
		return Cost{}, nil, err
	}
	inner, err := s.AllInner()
	if err != nil {
		return Cost{}, nil, err
	}
	inside := map[string][]string{}
	for id, in := range inner {
		inside[in.Parent.Run] = append(inside[in.Parent.Run], id)
	}
	all, err := s.runsForCost()
	if err != nil {
		return Cost{}, nil, err
	}
	status := map[string]Status{}
	rows, found := []RunCost{}, false
	for _, r := range all {
		status[r.Run] = r.Status
		r.StartedBy = starters[r.Run]
		found = found || r.Run == q.Run
		if q.Run != "" && r.Run != q.Run || q.Kind != "" && r.StartedBy.Kind != q.Kind || q.Name != "" && r.StartedBy.Name != q.Name {
			continue
		}
		if _, isInner := inner[r.Run]; isInner && q.Run == "" {
			continue
		}
		if started, err := time.Parse(time.RFC3339Nano, r.Started); err != nil {
			return Cost{}, nil, fmt.Errorf("run %s: %w", r.Run, err)
		} else if started.Before(q.Since) {
			continue
		}
		rows = append(rows, r)
	}
	if q.Run != "" && !found {
		return Cost{}, nil, fmt.Errorf("run %s: %w", q.Run, ErrRunNotFound)
	}
	// The conversations of a step that ended before the first model call of the
	// store are the only trace of what it called.
	var first int64
	if err := s.db.QueryRow(`SELECT COALESCE(MIN(seq), ?) FROM journal WHERE event = ?`, int64(math.MaxInt64), EventModelCallStart).Scan(&first); err != nil {
		return Cost{}, nil, err
	}
	read, err := s.db.Prepare(`SELECT event, step, attrs, CASE WHEN event = '` + EventStepEnd + `' AND seq < ` + strconv.FormatInt(first, 10) + `
			THEN COALESCE(json_array_length(body, '$.conversations'), 0) ELSE 0 END
		FROM journal WHERE run_id = ? AND event IN ('` + strings.Join([]string{EventModelCallStart, EventModelCallEnd, EventStepEnd, EventRetry}, "', '") + `') ORDER BY seq`)
	if err != nil {
		return Cost{}, nil, err
	}
	defer read.Close()
	var total Cost
	for i := range rows {
		var sum Cost
		ids := []string{rows[i].Run}
		for len(ids) > 0 {
			id := ids[0]
			ids = append(ids[1:], inside[id]...)
			own, err := costOfRun(read, id, status[id])
			if err != nil {
				return Cost{}, nil, fmt.Errorf("run %s: %w", id, err)
			}
			sum.add(own)
		}
		total.add(sum)
		rows[i].Cost = sum.settled()
	}
	slices.Reverse(rows)
	return total.settled(), rows, nil
}

// runsForCost returns every run in the order in which they were created, with
// no cost and no starter yet.
func (s *SQLite) runsForCost() ([]RunCost, error) {
	rows, err := s.db.Query(`SELECT id, workflow, status, created FROM runs ORDER BY rowid`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []RunCost
	for rows.Next() {
		var r RunCost
		if err := rows.Scan(&r.Run, &r.Workflow, &r.Status, &r.Started); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// costOfRun adds up the calls that stand in the journal of one run, without
// its inner runs. A call with no end is open while its launch is at work. Once
// the step or the run has ended, or the step was launched again, nobody knows
// what the call cost.
func costOfRun(read *sql.Stmt, run string, status Status) (Cost, error) {
	rows, err := read.Query(run)
	if err != nil {
		return Cost{}, err
	}
	defer rows.Close()
	var sum Cost
	type started struct {
		model, step string
		lost        bool // its launch has ended
	}
	open := map[string]*started{} // each call that has not ended
	var order []string
	for rows.Next() {
		var event, step, attrs string
		var conversations int
		if err := rows.Scan(&event, &step, &attrs, &conversations); err != nil {
			return Cost{}, err
		}
		if event == EventStepEnd || event == EventRetry {
			for _, call := range open {
				call.lost = call.lost || call.step == step
			}
			if conversations > 0 {
				sum.Calls += conversations
				sum.addUnknown(UnknownCost{Calls: conversations, Why: whyNoCalls})
			}
			continue
		}
		var call struct {
			Call string `json:"call"`
			endedCall
		}
		if err := json.Unmarshal([]byte(attrs), &call); err != nil {
			return Cost{}, fmt.Errorf("a model call cannot be read: %w", err)
		}
		if event == EventModelCallStart {
			open[call.Call] = &started{model: call.Model, step: step}
			order = append(order, call.Call)
			continue
		}
		delete(open, call.Call)
		sum.Calls++
		dollars, why := call.cost()
		if why != "" {
			model := call.Model
			if call.Prices != nil && call.Prices.Model != "" {
				model = call.Prices.Model // the one that answered
			}
			sum.addUnknown(UnknownCost{Model: model, Calls: 1, Why: why})
			continue
		}
		sum.Known += dollars
	}
	if err := rows.Err(); err != nil {
		return Cost{}, err
	}
	for _, id := range order {
		call, isOpen := open[id]
		switch {
		case !isOpen:
		case call.lost || status.Final():
			sum.Calls++
			sum.addUnknown(UnknownCost{Model: call.model, Calls: 1, Why: whyNoEnd})
		default:
			sum.Open++
		}
	}
	return sum, nil
}

// CheckStarterKind refuses a kind of actor that starts no run from outside.
func CheckStarterKind(kind string) error {
	if !slices.Contains(outsideKinds, kind) {
		return errors.New("the kind of an actor that starts a run is one of " + strings.Join(outsideKinds, ", ") + ", not " + fmt.Sprintf("%q", kind))
	}
	return nil
}
