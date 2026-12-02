package feature_test

import (
	"testing"

	"app/tests"
)

func TestPostingToAMissingPageReturnsNotFound(t *testing.T) {
	client := tests.New(t)

	client.
		WithHeader("Sec-Fetch-Site", "cross-site").
		Post("/missing", nil).
		AssertNotFound()
}
