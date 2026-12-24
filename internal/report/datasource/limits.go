package datasource

import (
	"context"
	"errors"
	"fmt"
	"time"

	"bino.bi/bino/internal/runtimecfg"
)

// queryLimits returns the limits of a DataSet query when opts asks for them.
// The zero value has no limits.
func queryLimits(opts *CollectOptions) runtimecfg.Config {
	if opts == nil || !opts.QueryLimits {
		return runtimecfg.Config{}
	}
	return runtimecfg.Current()
}

// DescribeQueryLimitError attributes a deadline-exceeded error to the
// configured query duration limit so users learn which knob to turn.
// DuckDB 2.0 can report the interrupt as a plain "Interrupted!" error that
// does not wrap the context error, so ctx is checked as well.
func DescribeQueryLimitError(ctx context.Context, err error, maxDuration time.Duration) error {
	if maxDuration > 0 && (errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded)) {
		return fmt.Errorf("exceeded max query duration %s (BNR_MAX_QUERY_DURATION_MS): %w", maxDuration, err)
	}
	return err
}

// CheckRowLimit returns an error when a query that has read count rows and has
// another one goes over maxRows. A maxRows of 0 means no limit.
func CheckRowLimit(count, maxRows int) error {
	if maxRows > 0 && count >= maxRows {
		return fmt.Errorf("query returned more than %d rows (BNR_MAX_QUERY_ROWS)", maxRows)
	}
	return nil
}
