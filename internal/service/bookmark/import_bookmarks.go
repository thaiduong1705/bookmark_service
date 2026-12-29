package bookmark

import (
	"bookmark-management/internal/domain"
	"context"
)

func (s *service) ImportBookmark(ctx context.Context, bs []*domain.ImportBookmark) error {
	batches := SplitIntoBatches[*domain.ImportBookmark](bs, 10)
	return nil
}

func SplitIntoBatches[T any](target []T, size int) [][]T {
	batches := make([][]T, 0, (len(target)+size-1)/size)
	for size < len(target) {
		batches = append(batches, target[0:size:size])
		target = target[size:]
	}
	batches = append(batches, target)
	return batches
}
