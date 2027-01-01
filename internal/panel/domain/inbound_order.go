package domain

import (
	"cmp"
	"slices"
)

// SortForSubscription applies a saved order to the rows that remain after filtering.
// Deleted IDs have no effect. New IDs follow the saved ones in creation order.
// An empty order preserves the caller's original order.
func SortForSubscription[T any](rows []T, order []int64, id func(T) int64) {
	if len(order) == 0 {
		return
	}
	rank := make(map[int64]int, len(order))
	for i, k := range order {
		rank[k] = i + 1
	}
	slices.SortStableFunc(rows, func(a, b T) int {
		x, y := id(a), id(b)
		r, s := rank[x], rank[y]
		switch {
		case r == 0 && s == 0:
			return cmp.Compare(x, y)
		case r == 0:
			return 1
		case s == 0:
			return -1
		default:
			return cmp.Compare(r, s)
		}
	})
}
