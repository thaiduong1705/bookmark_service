package bookmark

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bookmark-management/internal/domain"
	svc_mocks "bookmark-management/internal/service/mocks"
	"bookmark-management/pkg/csv"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/thaiduong1705/common_pkgs/jwt"
	"github.com/thaiduong1705/common_pkgs/response"
)

func TestBookmarkHandler_ImportBookmark(t *testing.T) {
	t.Parallel()

	const (
		userID    = "user-id-1"
		validFile = "url,description\nhttps://www.google.com,gg"
	)
	validRows := []*domain.ImportBookmark{{URL: "https://www.google.com", Description: "gg"}}
	invalidFile := response.NewErrorResponse("Invalid file", "")

	// noCall is for requests that must be rejected before reaching the service.
	noCall := func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
		return svc_mocks.NewBookmarkService(t)
	}

	testcases := []struct {
		name         string
		userID       string
		fieldName    string
		contentType  string
		fileContent  string
		setupMockSvc func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService
		expectedCode int
		expectedResp any
	}{
		{
			name:        "success",
			userID:      userID,
			fieldName:   "file",
			contentType: "text/csv",
			fileContent: validFile,
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				mockSvc := svc_mocks.NewBookmarkService(t)
				mockSvc.On("ImportBookmark", ctx, validRows, userID).Return(nil).Once()
				return mockSvc
			},
			expectedCode: http.StatusOK,
			expectedResp: response.NewMessage("Successfully sent bookmark imports to queue!"),
		},
		{
			name:         "missing user id in context",
			fieldName:    "file",
			contentType:  "text/csv",
			fileContent:  validFile,
			setupMockSvc: noCall,
			expectedCode: http.StatusUnauthorized,
			expectedResp: response.NewErrorResponse("Unauthorized", ""),
		},
		{
			name:         "file sent in the wrong form field",
			userID:       userID,
			fieldName:    "upload",
			contentType:  "text/csv",
			fileContent:  validFile,
			setupMockSvc: noCall,
			expectedCode: http.StatusBadRequest,
			expectedResp: invalidFile,
		},
		{
			name:         "content type not allowed",
			userID:       userID,
			fieldName:    "file",
			contentType:  "image/png",
			fileContent:  validFile,
			setupMockSvc: noCall,
			expectedCode: http.StatusBadRequest,
			expectedResp: invalidFile,
		},
		{
			name:         "file larger than the limit",
			userID:       userID,
			fieldName:    "file",
			contentType:  "text/csv",
			fileContent:  strings.Repeat("a", domain.ImportBookmarkMaxSize+1),
			setupMockSvc: noCall,
			expectedCode: http.StatusBadRequest,
			expectedResp: invalidFile,
		},
		{
			name:         "empty file",
			userID:       userID,
			fieldName:    "file",
			contentType:  "text/csv",
			fileContent:  "",
			setupMockSvc: noCall,
			expectedCode: http.StatusBadRequest,
			expectedResp: invalidFile,
		},
		{
			name:         "row with the wrong number of fields",
			userID:       userID,
			fieldName:    "file",
			contentType:  "text/csv",
			fileContent:  "url,description\nhttps://www.google.com,gg,extra",
			setupMockSvc: noCall,
			expectedCode: http.StatusBadRequest,
			expectedResp: invalidFile,
		},
		{
			name:         "header only",
			userID:       userID,
			fieldName:    "file",
			contentType:  "text/csv",
			fileContent:  "url,description\n",
			setupMockSvc: noCall,
			expectedCode: http.StatusBadRequest,
			expectedResp: response.NewErrorResponse("Input Error", "Empty data"),
		},
		{
			name:         "missing url",
			userID:       userID,
			fieldName:    "file",
			contentType:  "text/csv",
			fileContent:  "url,description\n,gg",
			setupMockSvc: noCall,
			expectedCode: http.StatusBadRequest,
			expectedResp: response.NewErrorResponse("Input Error", "line 2: URL is invalid (required)"),
		},
		{
			name:         "invalid url on a later line",
			userID:       userID,
			fieldName:    "file",
			contentType:  "text/csv",
			fileContent:  validFile + "\njavascript:alert(1),bad",
			setupMockSvc: noCall,
			expectedCode: http.StatusBadRequest,
			expectedResp: response.NewErrorResponse("Input Error", "line 3: URL is invalid (http_url)"),
		},
		{
			name:        "service error",
			userID:      userID,
			fieldName:   "file",
			contentType: "text/csv",
			fileContent: validFile,
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				mockSvc := svc_mocks.NewBookmarkService(t)
				mockSvc.On("ImportBookmark", ctx, validRows, userID).Return(serviceError).Once()
				return mockSvc
			},
			expectedCode: http.StatusInternalServerError,
			expectedResp: response.InternalServerError,
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			writer, body := csv.CreateMultipartRequest(t, tc.fieldName, tc.contentType, tc.fileContent)

			rec := httptest.NewRecorder()
			ginCtx, _ := gin.CreateTestContext(rec)
			ginCtx.Request = httptest.NewRequest(http.MethodPost, "/v1/bookmarks/import", body)
			ginCtx.Request.Header.Set("Content-Type", writer.FormDataContentType())
			if tc.userID != "" {
				ginCtx.Set(jwt.UserIDKey, tc.userID)
			}

			NewHandler(tc.setupMockSvc(t, ginCtx)).ImportBookmark(ginCtx)

			expected, err := json.Marshal(tc.expectedResp)
			assert.NoError(t, err)
			assert.Equal(t, tc.expectedCode, rec.Code)
			assert.JSONEq(t, string(expected), rec.Body.String())
		})
	}
}
