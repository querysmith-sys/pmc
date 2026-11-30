package response

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

func ResponseHandler(resp *http.Response, err error, timeTaken time.Duration) (string, string, http.Header, string, int64, int, time.Duration, error) {

	if err != nil {
		return "", "", nil, "", 0, 0, 0, err
	}

	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", "", nil, "", 0, 0, 0, fmt.Errorf("failed to read response body: %w", err)
	}

	body := string(data)
	return body, resp.Status, resp.Header, resp.Request.Method, resp.ContentLength, resp.StatusCode, timeTaken, nil
}
