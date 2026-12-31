package bookmark

import (
	"bookmark-management/internal/domain"
	bookmarkRepository "bookmark-management/internal/repository/bookmark"
	"bookmark-management/internal/repository/queue"
	"context"

	"github.com/thaiduong1705/common_pkgs/utils"
)

// Service contains the bookmark business logic.
type Service interface {
	CreateBookmark(ctx context.Context, b *domain.Bookmark) (*domain.Bookmark, error)
	GetBookmarkByCode(ctx context.Context, code string) (*domain.Bookmark, error)
	GetBookmarks(ctx context.Context, userID string, filter domain.BookmarkFilter) ([]*domain.Bookmark, int, error)
	UpdateBookmark(ctx context.Context, b *domain.Bookmark) error
	DeleteBookmark(ctx context.Context, id, userID string) error
	ImportBookmark(ctx context.Context, bs []*domain.ImportBookmark, userID string) error
}

type service struct {
	repo       bookmarkRepository.Repository
	strGenUtil utils.StringGenerator
	rabbitRepo queue.Repository
}

// NewService creates a bookmark Service.
func NewService(repo bookmarkRepository.Repository, strGenUtil utils.StringGenerator, rabbitRepo queue.Repository) Service {
	return &service{
		repo:       repo,
		strGenUtil: strGenUtil,
		rabbitRepo: rabbitRepo,
	}
}
