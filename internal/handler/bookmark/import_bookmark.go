package bookmark

import (
	"bookmark-management/internal/domain"
	"bookmark-management/pkg/csv"
	"fmt"
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/rs/zerolog/log"
	"github.com/thaiduong1705/common_pkgs/jwt"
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
	userID := c.GetString(jwt.UserIDKey)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, response.NewErrorResponse("Unauthorized", ""))
		return
	}

	// max size
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, domain.ImportBookmarkMaxSize)

	// get source
	source, err := c.FormFile("file")
	if err != nil {
		log.Error().Err(err).Msg("invalid form file")
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid file", ""))
		return
	}

	fileType := source.Header.Get("Content-Type")
	if !slices.Contains(domain.AllowTypes, fileType) {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid file", ""))
		return
	}

	// parse
	importData, err := csv.ParseCsvFile[domain.ImportBookmark](source)
	if err != nil {
		log.Error().Err(err).Msg("invalid parse")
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
			c.JSON(http.StatusBadRequest, response.NewErrorResponse("Input Error", fmt.Sprintf("line %d: %s", i+2, response.ParseBindingError(err).Detail)))
			return
		}
	}

	// queue
	err = h.svc.ImportBookmark(c, importData, userID)
	if err != nil {
		log.Error().Err(err).Msg("import queue got error")
		c.JSON(http.StatusInternalServerError, response.InternalServerError)
		return
	}

	c.JSON(http.StatusOK, response.NewMessage("Successfully sent bookmark imports to queue!"))
	return
}
