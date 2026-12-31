package bookmark

import (
	"errors"
	"fmt"
	"testing"

	"bookmark-management/internal/domain"
	repo_mocks "bookmark-management/internal/repository/mocks"

	"github.com/stretchr/testify/assert"
	utils_mocks "github.com/thaiduong1705/common_pkgs/utils/mocks"
)

func TestService_ImportBookmark(t *testing.T) {
	t.Parallel()

	const userID = "user-id-1"
	errQueue := errors.New("queue error")

	rows := func(n int) []*domain.ImportBookmark {
		bs := make([]*domain.ImportBookmark, n)
		for i := range bs {
			bs[i] = &domain.ImportBookmark{URL: fmt.Sprintf("https://example.com/%d", i)}
		}
		return bs
	}

	input := rows(25)

	testcases := []struct {
		name        string
		input       []*domain.ImportBookmark
		setupQueue  func(t *testing.T) *repo_mocks.QueueRepository
		expectedErr error
	}{
		{
			name:  "fewer rows than a batch",
			input: input[:3],
			setupQueue: func(t *testing.T) *repo_mocks.QueueRepository {
				mockQueue := repo_mocks.NewQueueRepository(t)
				mockQueue.On("PushMessage", t.Context(), input[:3], domain.QueueName).Return(nil).Once()
				return mockQueue
			},
		},
		{
			name:  "exactly one batch",
			input: input[:10],
			setupQueue: func(t *testing.T) *repo_mocks.QueueRepository {
				mockQueue := repo_mocks.NewQueueRepository(t)
				mockQueue.On("PushMessage", t.Context(), input[:10], domain.QueueName).Return(nil).Once()
				return mockQueue
			},
		},
		{
			name:  "split into several batches",
			input: input,
			setupQueue: func(t *testing.T) *repo_mocks.QueueRepository {
				mockQueue := repo_mocks.NewQueueRepository(t)
				mockQueue.On("PushMessage", t.Context(), input[:10], domain.QueueName).Return(nil).Once()
				mockQueue.On("PushMessage", t.Context(), input[10:20], domain.QueueName).Return(nil).Once()
				mockQueue.On("PushMessage", t.Context(), input[20:], domain.QueueName).Return(nil).Once()
				return mockQueue
			},
		},
		{
			name:  "first publish fails",
			input: input,
			setupQueue: func(t *testing.T) *repo_mocks.QueueRepository {
				mockQueue := repo_mocks.NewQueueRepository(t)
				mockQueue.On("PushMessage", t.Context(), input[:3], domain.QueueName).Return(errQueue).Once()
				return mockQueue
			},
			expectedErr: errQueue,
		},
		{
			name:  "later publish fails and stops the rest",
			input: input,
			setupQueue: func(t *testing.T) *repo_mocks.QueueRepository {
				mockQueue := repo_mocks.NewQueueRepository(t)
				mockQueue.On("PushMessage", t.Context(), input[:10], domain.QueueName).Return(nil).Once()
				mockQueue.On("PushMessage", t.Context(), input[10:20], domain.QueueName).Return(errQueue).Once()
				return mockQueue
			},
			expectedErr: errQueue,
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			mockQueue := tc.setupQueue(t)
			// Import only publishes, so the bookmark repository is not needed.
			svc := NewService(nil, utils_mocks.NewStringGenerator(t), mockQueue)

			err := svc.ImportBookmark(t.Context(), tc.input, userID)
			assert.ErrorIs(t, err, tc.expectedErr)
		})
	}
}
