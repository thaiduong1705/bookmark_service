package domain

type ImportMessage struct {
	Uid       string
	Bookmarks []*ImportBookmark
}
