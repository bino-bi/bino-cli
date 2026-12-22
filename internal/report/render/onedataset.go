package render

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"bino.bi/bino/internal/report/spec"
)

// OneDatasetKinds are the kinds that draw exactly one dataset. Text, the label
// of a Tree node and plugin kinds may read several.
var OneDatasetKinds = []string{
	"Table", "ChartStructure", "ChartTime", "ChartScatter", "ChartBubble", "ChartBullet", "SmallMultiple",
}

// SeveralDatasetsProblem says what is wrong when a component of a
// OneDatasetKinds kind lists several datasets, "" when nothing is. The engine
// would draw the one that arrives last, so the numbers would be random.
func SeveralDatasetsProblem(kind string, specRaw json.RawMessage) string {
	if !slices.Contains(OneDatasetKinds, kind) {
		return ""
	}
	var payload struct {
		Dataset spec.DatasetList `json:"dataset"`
	}
	if json.Unmarshal(specRaw, &payload) != nil {
		return "" // the kind's own parser reports a broken spec
	}
	var names []string
	// The engine splits the attribute at the comma, so "a,b" in one string counts as two.
	for _, name := range strings.Split(payload.Dataset.Join(","), ",") {
		if name = strings.TrimSpace(name); name != "" && !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	if len(names) < 2 {
		return ""
	}
	return fmt.Sprintf("dataset lists %d datasets (%s), but a %s draws only one; combine the rows in one DataSet with SQL over the DataSources (UNION ALL or JOIN)",
		len(names), strings.Join(names, ", "), kind)
}

// CheckOneDataset returns SeveralDatasetsProblem as an error. It wants the
// effective spec, after ref, overrides and params.
func CheckOneDataset(kind, name string, specRaw json.RawMessage) error {
	if problem := SeveralDatasetsProblem(kind, specRaw); problem != "" {
		return fmt.Errorf("%s %q: %s", kind, name, problem)
	}
	return nil
}
