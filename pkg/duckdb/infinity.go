package duckdb

import (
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

// NormalizeInfinity returns "infinity" or "-infinity", the text DuckDB
// prints, when v is an infinite DATE or TIMESTAMP, and v unchanged otherwise.
// encoding/json cannot write the infinite times because their year is
// outside [0,9999]. LIST and STRUCT values are rewritten in place; MAP and
// UNION values are copied, since their contents cannot be set in place.
func NormalizeInfinity(v any) any {
	var t time.Time
	switch val := v.(type) {
	case time.Time:
		t = val
	case []any:
		for i := range val {
			val[i] = NormalizeInfinity(val[i])
		}
		return v
	case map[string]any:
		for k := range val {
			val[k] = NormalizeInfinity(val[k])
		}
		return v
	case duckdbdriver.OrderedMap:
		var out duckdbdriver.OrderedMap
		values := val.Values()
		for i, k := range val.Keys() {
			out.Set(NormalizeInfinity(k), NormalizeInfinity(values[i]))
		}
		return out
	case duckdbdriver.Union:
		return duckdbdriver.Union{Value: NormalizeInfinity(val.Value), Tag: val.Tag}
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
