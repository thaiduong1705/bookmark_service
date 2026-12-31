package csv

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/textproto"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// CreateMultipartRequest builds a multipart body holding one file in the form field
// fieldName, declared as contentType.
func CreateMultipartRequest(t *testing.T, fieldName, contentType, content string) (*multipart.Writer, *bytes.Buffer) {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	// CreateFormFile always declares application/octet-stream, so build the part by hand.
	header := textproto.MIMEHeader{}
	header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="%s"; filename="test.csv"`, fieldName))
	header.Set("Content-Type", contentType)
	part, err := writer.CreatePart(header)
	assert.NoError(t, err)

	_, err = io.Copy(part, strings.NewReader(content))
	assert.NoError(t, err)

	err = writer.Close()
	assert.NoError(t, err)

	return writer, body
}
