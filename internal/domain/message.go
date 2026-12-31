package domain

type ImportMessage struct {
	Uid       string            `json:"uid"`
	Bookmarks []*ImportBookmark `json:"bookmarks"`
}
