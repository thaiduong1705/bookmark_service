package bookmark

import (
	"bookmark-management/internal/domain"
	"context"
	"encoding/json"
	"fmt"
)

func (s *service) ImportBookmark(ctx context.Context, bs []*domain.ImportBookmark, userID string) error {
	batches := SplitIntoBatches[*domain.ImportBookmark](bs, 10)
	for _, batch := range batches {
		message := domain.ImportMessage{
			Uid:       userID,
			Bookmarks: batch,
		}
		bytes, err := json.Marshal(message)
		if err != nil {
			return fmt.Errorf("json marshalling error: %w", err)
		}

		err = s.rabbitRepo.PushMessage(ctx, bytes, domain.QueueName)
		if err != nil {
			return fmt.Errorf("publishing error: %w", err)
		}
	}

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
