package csv

import (
	"mime/multipart"

	"github.com/gocarina/gocsv"
)

// ParseCsvFile reads an uploaded CSV file into a slice of T, matching the header row
// against the "csv" struct tags of T.
func ParseCsvFile[T any](src *multipart.FileHeader) ([]*T, error) {
	file, err := src.Open()
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var ts []*T

	if err = gocsv.Unmarshal(file, &ts); err != nil {
		return nil, err
	}
	return ts, nil
}
