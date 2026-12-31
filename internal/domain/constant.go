package domain

// RandomLength is the length of generated short codes.
const RandomLength = 7

// BookmarkCodePrefix b-
const BookmarkCodePrefix = "b-"

// ImportBookmarkMaxSize 10MB
const ImportBookmarkMaxSize = 10 * 1024 * 1024

// AllowTypes lists the content types accepted for a bookmark import file.
var AllowTypes = []string{"application/csv", "text/csv", "text/plain"}

const QueueName = "bookmarks.import"
