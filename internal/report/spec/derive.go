package spec

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var (
	scenarioSlotPattern = regexp.MustCompile(`^(ac|pp|fc|pl)[1-4]$`)
	shiftPattern        = regexp.MustCompile(`^[1-9]\d* (day|week|month|quarter|year)$`)
	rollingPattern      = regexp.MustCompile(`^([1-9]\d{0,3}) (day|week|month|quarter|year)s?$`)
	deriveGrains        = []string{"day", "week", "month", "quarter", "year"}
	cumulateResets      = []string{"year", "quarter", "month", "none"}
	slotFamilies        = map[string]string{"ac": "an actual", "pp": "a previous period", "fc": "a forecast", "pl": "a plan"}
)

// DeriveError is a fault in the derive of a DataSet that is known without data.
type DeriveError struct {
	// Slot is the derived slot, and Field the field of its entry, if it is one.
	Slot, Field string
	Message     string
}

func (e DeriveError) Error() string { return e.Message }

// CheckDerive returns what is wrong with the derive of a DataSet, in the order
// of the slots.
func CheckDerive(derive map[string]DeriveDeclaration) []DeriveError {
	var errs []DeriveError
	for _, slot := range slices.Sorted(maps.Keys(derive)) {
		if field, message := checkDeriveEntry(slot, derive[slot]); message != "" {
			errs = append(errs, DeriveError{Slot: slot, Field: field, Message: message})
		}
	}
	if len(errs) > 0 {
		return errs
	}
	if _, circle := DeriveOrder(derive); len(circle) > 0 {
		steps := make([]string, 0, len(circle))
		for _, slot := range circle {
			steps = append(steps, slot+" from "+derive[slot].From)
		}
		errs = append(errs, DeriveError{Slot: circle[0], Field: "from",
			Message: "derive: these slots read each other in a circle: " + strings.Join(steps, ", ")})
		return errs
	}
	return checkGrains(derive)
}

// AddsUp reports whether derive has a running total or a rolling sum.
func AddsUp(derive map[string]DeriveDeclaration) bool {
	for _, d := range derive {
		if d.Cumulate != "" || d.Rolling != "" {
			return true
		}
	}
	return false
}

// checkGrains wants one grain when a step can read rows that another step has
// added: with a longer one, two of them can be in the same period, and a value
// counts twice.
func checkGrains(derive map[string]DeriveDeclaration) (errs []DeriveError) {
	chain := AddsUp(derive)
	for _, d := range derive {
		_, derived := derive[d.From]
		chain = chain || derived
	}
	slots := slices.Sorted(maps.Keys(derive))
	for _, slot := range slots {
		if first := slots[0]; chain && derive[slot].Grain != derive[first].Grain {
			errs = append(errs, DeriveError{Slot: slot, Field: "grain", Message: fmt.Sprintf(
				"derive %s: has the grain %s, but %s has the grain %s. All entries need the same grain when one of them adds up a slot or reads another derived one",
				slot, derive[slot].Grain, first, derive[first].Grain)})
		}
	}
	return errs
}

// checkDeriveEntry returns the field with the fault and the message, or nothing.
func checkDeriveEntry(slot string, d DeriveDeclaration) (field, message string) {
	fail := func(field, format string, args ...any) (string, string) {
		return field, "derive " + slot + ": " + fmt.Sprintf(format, args...)
	}
	var forms []string
	for _, form := range [][2]string{{"shift", d.Shift}, {"cumulate", d.Cumulate}, {"rolling", d.Rolling}} {
		if form[1] != "" {
			forms = append(forms, form[0])
		}
	}
	isSlot, isPP := scenarioSlotPattern.MatchString(slot), strings.HasPrefix(slot, "pp")
	switch {
	case len(forms) == 1 && forms[0] == "shift" && (!isSlot || !isPP):
		return "", fmt.Sprintf("derive: %q is not a previous-period slot (pp1..pp4), and shift fills only these", slot)
	case !isSlot:
		return "", fmt.Sprintf("derive: %q is not a scenario slot (ac1..ac4, pp1..pp4, fc1..fc4, pl1..pl4)", slot)
	case !scenarioSlotPattern.MatchString(d.From):
		return fail("from", "from %q is not a scenario slot", d.From)
	case d.From == slot:
		return fail("from", "from is the slot itself")
	case len(forms) == 0:
		return fail("", "needs one of shift, cumulate and rolling")
	case len(forms) > 1:
		return fail(forms[1], "has %s, use only one of them", strings.Join(forms, " and "))
	case d.Shift != "" && !shiftPattern.MatchString(d.Shift):
		return fail("shift", "shift %q must be '<n> <day|week|month|quarter|year>'", d.Shift)
	case d.Shift == "" && slot[:2] != d.From[:2]:
		family := d.From[:2]
		return fail("from", "a sum of %s is %s and not %s, use one of the slots %s1 to %s4", d.From, slotFamilies[family], slotFamilies[slot[:2]], family, family)
	case d.Cumulate != "" && !slices.Contains(cumulateResets, d.Cumulate):
		return fail("cumulate", "cumulate %q must be one of %s", d.Cumulate, strings.Join(cumulateResets, ", "))
	case d.Rolling != "" && !rollingPattern.MatchString(d.Rolling):
		return fail("rolling", "rolling %q must be a number from 1 to 9999 and one of %s, for example '12 months'", d.Rolling, strings.Join(deriveGrains, ", "))
	case !slices.Contains(deriveGrains, d.Grain):
		return fail("grain", "grain %q must be one of %s", d.Grain, strings.Join(deriveGrains, ", "))
	}
	if use := rollingFit(d.Rolling, d.Grain); use != "" {
		return fail("rolling", "rolling %q does not fit grain %s, use %s", d.Rolling, d.Grain, use)
	}
	return "", ""
}

// rollingFit returns the windows to use when this one is not a whole number of
// periods of the grain. bino_rolling has the same rule.
func rollingFit(rolling, grain string) string {
	m := rollingPattern.FindStringSubmatch(rolling)
	if m == nil {
		return ""
	}
	n, err := strconv.Atoi(m[1])
	if err != nil {
		return ""
	}
	days := map[string]int{"day": n, "week": 7 * n}[m[2]]
	months := map[string]int{"month": n, "quarter": 3 * n, "year": 12 * n}[m[2]]
	switch {
	case grain == "week" && (days == 0 || days%7 != 0):
		return "weeks, or days in steps of 7"
	case grain == "month" && months == 0:
		return "months, quarters or years"
	case grain == "quarter" && (months == 0 || months%3 != 0):
		return "quarters, years, or months in steps of 3"
	case grain == "year" && (months == 0 || months%12 != 0):
		return "years, quarters in steps of 4, or months in steps of 12"
	}
	return ""
}

// DeriveOrder returns the derived slots in the order in which they can be made:
// a slot comes after the one it reads, and by name where that leaves a choice.
// When slots read each other in a circle, circle has them and order is not
// complete.
func DeriveOrder(derive map[string]DeriveDeclaration) (order, circle []string) {
	left := slices.Sorted(maps.Keys(derive))
	for len(left) > 0 {
		i := slices.IndexFunc(left, func(slot string) bool { return !slices.Contains(left, derive[slot].From) })
		if i < 0 {
			break
		}
		order = append(order, left[i])
		left = slices.Delete(left, i, i+1)
	}
	if len(left) == 0 {
		return order, nil
	}
	// Each slot that is left reads another one that is left, so the walk ends in
	// a circle.
	slot := left[0]
	for !slices.Contains(circle, slot) {
		circle = append(circle, slot)
		slot = derive[slot].From
	}
	circle = circle[slices.Index(circle, slot):]
	first := slices.Index(circle, slices.Min(circle))
	return order, append(slices.Clone(circle[first:]), circle[:first]...)
}
