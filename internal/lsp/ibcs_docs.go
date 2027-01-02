package lsp

import "strings"

// scenarioDoc maps an IBCS scenario prefix to its meaning. This is the only IBCS
// knowledge the LSP carries; it powers hover and completion documentation for
// scenario/variance tokens.
var scenarioDoc = map[string]string{
	"ac": "Actual - measured/realized values." + sumDoc,
	"pp": "Previous Period - the comparable prior period. What a pp slot compares against (shift and grain) is declared per DataSet in derive:/assert:; captioned PY by default, PP when the shift unit is not year. It can read another derived slot, for example the year to date one year ago." + sumDoc,
	"fc": "Forecast - expected values for the remaining horizon." + sumDoc,
	"pl": "Plan - budgeted/target values." + sumDoc,
}

// sumDoc is the same for each scenario: a sum stays in its family.
const sumDoc = " derive: in the DataSet can fill a slot with a running total (cumulate: year is the year to date) or a rolling sum (rolling: 12 months) of a slot of the same scenario."

// varianceSentiment documents the sentiment suffix of the variance grammar.
var varianceSentiment = map[string]string{
	"pos":   "positive sentiment - more is better (e.g. revenue).",
	"neg":   "negative sentiment - more is worse (e.g. cost).",
	"neu":   "neutral sentiment - no inherent good/bad direction.",
	"op":    "operation sentiment - the color follows the contribution to the result. In a Table of type opt or optnototal, rows with operation \"+\" and sum rows act like pos, rows with operation \"-\" act like neg (thereof rows use the operation of their parent). Elsewhere the values carry the sign, so it acts like pos.",
	"opinv": "inverse operation sentiment - the inverse of op, for reports whose main measure is a cost. In a Table of type opt or optnototal, rows with operation \"+\" and sum rows act like neg, rows with operation \"-\" act like pos. Elsewhere it acts like neg.",
}

// scenarioMeaning returns hover documentation for a scenario slot like "ac1" or
// "pp2", or "" when the token is not a recognised scenario.
func scenarioMeaning(slot string) string {
	if len(slot) < 2 {
		return ""
	}
	if doc, ok := scenarioDoc[slot[:2]]; ok {
		return doc
	}
	return ""
}

// varianceMeaning explains a variance token of the grammar d{B}_{A}_{sentiment}
// (or relative dr_...), or "" when it does not parse.
func varianceMeaning(token string) string {
	t := token
	rel := false
	switch {
	case strings.HasPrefix(t, "dr"):
		rel = true
		t = strings.TrimPrefix(t, "dr")
	case strings.HasPrefix(t, "d"):
		t = strings.TrimPrefix(t, "d")
	default:
		return ""
	}
	parts := strings.Split(strings.TrimPrefix(t, "_"), "_")
	if len(parts) != 3 {
		return ""
	}
	base, cmp, sent := parts[0], parts[1], parts[2]
	kind := "absolute"
	if rel {
		kind = "relative (%)"
	}
	b := strings.Builder{}
	b.WriteString(kind)
	b.WriteString(" variance of ")
	b.WriteString(cmp)
	b.WriteString(" vs ")
	b.WriteString(base)
	if s, ok := varianceSentiment[sent]; ok {
		b.WriteString("; ")
		b.WriteString(s)
	}
	return b.String()
}
