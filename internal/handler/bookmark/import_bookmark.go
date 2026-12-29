package bookmark

import (
	"bookmark-management/internal/domain"
	"fmt"
	"mime/multipart"
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/gocarina/gocsv"
	"github.com/thaiduong1705/common_pkgs/response"
)

// ImportBookmark parses an uploaded CSV file of bookmarks and returns its first row.
// The file is read from the "file" form field and needs a "url,description" header row.
// Nothing is saved yet.
//
// @Summary      Import bookmarks
// @Description  Upload a CSV file with the header "url,description". Currently returns the first parsed row only; no bookmark is saved.
// @Tags         bookmarks
// @Accept       multipart/form-data
// @Produce      json
// @Security     BearerAuth
// @Param        file  formData  file                    true  "CSV file of bookmarks"
// @Success      200   {object}  domain.ImportBookmark   "First row of the file"
// @Failure      400   {object}  map[string]string       "Missing or unreadable CSV file"
// @Failure      401   {object}  response.ErrorResponse  "Unauthorized"
// @Failure      429   {object}  response.ErrorResponse  "Too many requests"
// @Failure      500   {object}  response.ErrorResponse  "Internal server error"
// @Router       /v1/bookmarks/import [post]
func (h *handler) ImportBookmark(c *gin.Context) {
	_ = c.GetString("userId")

	// max size
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, domain.ImportBookmarkMaxSize)

	// get source
	source, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid file", ""))
		return
	}

	fileType := source.Header.Get("Content-Type")
	if !slices.Contains(domain.AllowTypes, fileType) {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid file", ""))
		return
	}

	// parse
	importData, err := ParseCsvFile[domain.ImportBookmark](source)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid file", ""))
		return
	}

	// validate
	if len(importData) == 0 {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Input Error", "Empty data"))
		return
	}
	for i, row := range importData {
		if err = binding.Validator.ValidateStruct(row); err != nil {
			c.JSON(http.StatusBadRequest, response.NewErrorResponse("Input Error", fmt.Sprintf("line %d: %s", i+1, response.ParseBindingError(err))))
			return
		}
	}

	c.JSON(http.StatusOK, importData[0])
	return
}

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
