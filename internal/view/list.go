package view

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// Listed is one row of a list by rule, as the API gives it.
type Listed struct {
	Address  string   `json:"address"`
	Name     string   `json:"name"`
	Kind     string   `json:"kind"`
	Revision Revision `json:"revision"`
	// Fields holds what the artifact says, by the name of the field: a number
	// for a number, and else a text. A correction does not change it.
	Fields map[string]any `json:"fields"`
	// Corrections are those of this revision, the oldest first.
	Corrections []Feedback `json:"corrections"`
}

// ruleOf reads the rule of a query:
//
//	kind=advisory-score&where=severity:important&sort=-severity,-time
//
// A second where narrows the list further.
func ruleOf(q url.Values) (kernel.Rule, error) {
	rule := kernel.Rule{Kind: q.Get("kind")}
	for _, w := range q["where"] {
		field, value, ok := strings.Cut(w, ":")
		if !ok {
			return rule, errors.New("where is a field and its value, such as where=severity:important, and not " + w)
		}
		rule.Where = append(rule.Where, kernel.FieldIs{Field: field, Value: value})
	}
	for _, part := range strings.Split(q.Get("sort"), ",") {
		if field, down := strings.CutPrefix(part, "-"); part != "" {
			rule.Sort = append(rule.Sort, kernel.SortBy{Field: field, Down: down})
		}
	}
	return rule, nil
}

// list answers the newest revision of each artifact that a rule chooses, and
// the fields that the kind declares: GET /api/artifacts?kind=&where=&sort=.
// A field that the kind does not declare is refused with 400.
func (s Server) list(w http.ResponseWriter, r *http.Request) {
	rule, err := ruleOf(r.URL.Query())
	if err != nil {
		refuse(w, err.Error(), http.StatusBadRequest)
		return
	}
	rows, decl, err := s.Store.ListByRule(rule)
	if errors.Is(err, kernel.ErrRuleRefused) {
		refuse(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err != nil {
		refuse(w, err.Error(), http.StatusInternalServerError)
		return
	}
	out := make([]Listed, 0, len(rows))
	for _, row := range rows {
		v := row.Revision
		l := Listed{Address: kernel.Address(v.Artifact), Name: v.Artifact, Kind: v.Kind, Revision: s.revisionBy(v, row.Author),
			Fields: map[string]any{}, Corrections: make([]Feedback, 0, len(row.Corrections))}
		for _, f := range row.Fields {
			l.Fields[f.Name] = f.Value
			if f.Type == kernel.FieldNumber {
				l.Fields[f.Name] = json.Number(f.Value)
			}
		}
		for _, c := range row.Corrections {
			f, err := s.feedbackOf(c)
			if err != nil {
				refuse(w, "feedback "+c.ID+": "+err.Error(), http.StatusInternalServerError)
				return
			}
			l.Corrections = append(l.Corrections, f)
		}
		out = append(out, l)
	}
	if decl.Fields == nil {
		decl.Fields = map[string]kernel.KindField{}
	}
	writeJSON(w, map[string]any{"artifacts": out, "fields": decl.Fields})
}
