package chrome

import (
	"context"
	"fmt"

	"github.com/chromedp/chromedp"

	"bino.bi/bino/internal/report/reviewmap"
	"bino.bi/bino/internal/web"
)

// prepareReviewMap loads the review-map script and waits until the layout
// stops moving, so the boxes fit the images captured after it.
func prepareReviewMap(ctx context.Context) error {
	script, err := web.ReviewMapScript()
	if err != nil {
		return fmt.Errorf("read review map script: %w", err)
	}
	if err := chromedp.Do(ctx, chromedp.Evaluate[chromedp.Void](string(script))); err != nil {
		return fmt.Errorf("evaluate review map script: %w", err)
	}
	if _, err := chromedp.Run(ctx, chromedp.Evaluate[bool](`binoReviewMap.waitForSettle(15000)`, chromedp.EvalAwaitPromise)); err != nil {
		return fmt.Errorf("wait for the layout: %w", err)
	}
	return nil
}

// captureReviewMap returns what is where in the element at selector, nil when
// it is not on the page.
func captureReviewMap(ctx context.Context, selector string) ([]byte, error) {
	expr := fmt.Sprintf("binoReviewMap.captureReviewMap(%s, %d)", jsString(selector), reviewmap.MaxAreas)
	raw, err := chromedp.Run(ctx, chromedp.Evaluate[[]byte](expr, chromedp.EvalAwaitPromise))
	if err != nil {
		return nil, fmt.Errorf("evaluate review map: %w", err)
	}
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	return raw, nil
}
