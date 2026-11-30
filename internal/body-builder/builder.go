package bodybuilder

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"

	"pmc/internal/headers"
)

func Bodybuilder(filePath string, header string, body string) (io.Reader, map[string]string, error) {
	headerData, err := headers.Parse(header)
	if err != nil {
		return nil, nil, err
	}

	// checking if user set the content type or not
	hasContentType := false
	for k := range headerData {
		if strings.EqualFold(k, "content-type") {
			hasContentType = true
			break
		}
	}

	// choice, if file is given use formdata for request if not use json
	if filePath != "" {
		file, err := os.Open(filePath)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to open file: %w", err)
		}
		defer file.Close()

		// we will transform raw stream of data to form data format
		buf := &bytes.Buffer{}             // a container for formdata
		writer := multipart.NewWriter(buf) // this  start writting the formdata structure such as boundary.
		part, err := writer.CreateFormFile("file", filepath.Base(filePath))
		if err != nil {
			return nil, nil, fmt.Errorf("failed to create form file: %w", err)
		}
		if _, err := io.Copy(part, file); err != nil {
			return nil, nil, fmt.Errorf("failed to copy file: %w", err)
		}

		if body != "" {
			var bodyMap map[string]interface{}
			if err := json.Unmarshal([]byte(body), &bodyMap); err != nil {
				return nil, nil, fmt.Errorf("invalid body JSON: %w", err)
			}
			for k, v := range bodyMap {
				if err := writer.WriteField(k, fmt.Sprintf("%v", v)); err != nil {
					return nil, nil, fmt.Errorf("failed to write form field: %w", err)
				}
			}
		}
		if err := writer.Close(); err != nil {
			return nil, nil, fmt.Errorf("failed to finalize form data: %w", err)
		}
		if !hasContentType {
			headerData["Content-Type"] = writer.FormDataContentType()
		}
		return buf, headerData, nil
	}

	if body != "" {
		if !hasContentType {
			headerData["Content-Type"] = "application/json"
		}
		return strings.NewReader(body), headerData, nil
	}

	return nil, headerData, nil
}
