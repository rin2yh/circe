//go:build ruleguard

package gorules

import "github.com/quasilyte/go-ruleguard/dsl"

func rejectComments(m dsl.Matcher) {
	m.MatchComment(`(?s).+`).Report("comments are forbidden; use nolint:gocritic with a reason for exceptions")
}
