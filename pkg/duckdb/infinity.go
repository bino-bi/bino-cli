package duckdb

import (
	"encoding/json"
	"math"
	"time"

	duckdbdriver "github.com/duckdb/duckdb-go/v2"
)

// The driver hands an infinite DATE or TIMESTAMP back as a time.Time at the
// storage type's reserved tick count: plus or minus MaxInt32 days, or plus or
// minus MaxInt64 seconds, milliseconds, microseconds or nanoseconds. Each of
// these instants lies outside every finite range, so matching the instant is
// enough and no column type is needed.
var (
	positiveInfinities = []time.Time{
		time.Unix(math.MaxInt32*86400, 0),
		time.Unix(math.MaxInt64, 0),
		time.UnixMilli(math.MaxInt64),
		time.UnixMicro(math.MaxInt64),
		time.Unix(0, math.MaxInt64),
	}
	negativeInfinities = []time.Time{
		time.Unix(-math.MaxInt32*86400, 0),
		time.Unix(-math.MaxInt64, 0),
		time.UnixMilli(-math.MaxInt64),
		time.UnixMicro(-math.MaxInt64),
		time.Unix(0, -math.MaxInt64),
	}
)

// NormalizeValue returns v as a value that encoding/json writes correctly. An
// infinite DATE or TIMESTAMP becomes "infinity" or "-infinity", the text DuckDB
// prints, because its year is outside [0,9999]. A DECIMAL becomes a number with
// all its digits, not the object of the driver. Any other value is unchanged.
// LIST and STRUCT values are rewritten in place; MAP and UNION values are
// copied, since their contents cannot be set in place.
func NormalizeValue(v any) any {
	var t time.Time
	switch val := v.(type) {
	case time.Time:
		t = val
	case duckdbdriver.Decimal:
		return json.Number(val.String())
	case []any:
		for i := range val {
			val[i] = NormalizeValue(val[i])
		}
		return v
	case map[string]any:
		for k := range val {
			val[k] = NormalizeValue(val[k])
		}
		return v
	case duckdbdriver.OrderedMap:
		var out duckdbdriver.OrderedMap
		values := val.Values()
		for i, k := range val.Keys() {
			out.Set(NormalizeValue(k), NormalizeValue(values[i]))
		}
		return out
	case duckdbdriver.Union:
		return duckdbdriver.Union{Value: NormalizeValue(val.Value), Tag: val.Tag}
	default:
		return v
	}
	for _, inf := range positiveInfinities {
		if t.Equal(inf) {
			return "infinity"
		}
	}
	for _, inf := range negativeInfinities {
		if t.Equal(inf) {
			return "-infinity"
		}
	}
	return v
}

// NormalizeColumnValue is NormalizeValue for a value of a column of DuckDB type
// typ. A DATE becomes "2006-01-02": a component filter compares it as text, and
// with the midnight of a time.Time it is not equal to the day. A DATE inside a
// LIST, STRUCT or MAP is unchanged.
func NormalizeColumnValue(v any, typ string) any {
	v = NormalizeValue(v)
	if t, ok := v.(time.Time); ok && typ == "DATE" {
		return t.Format(time.DateOnly)
	}
	return v
}
