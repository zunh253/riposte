package github

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// errWrite is the answer to a request that could change something.
var errWrite = errors.New("refused to send this: Riposte only reads from GitHub")

// readOnly is the last thing a request passes before it leaves. It lets through queries and nothing else, so a mistake
// anywhere in the program can't change a pull request.
type readOnly struct {
	next http.RoundTripper
}

func (r readOnly) RoundTrip(request *http.Request) (*http.Response, error) {
	if err := inspect(request); err != nil {
		return nil, err
	}
	return r.next.RoundTrip(request) //nolint:wrapcheck // a transport has to pass errors on as they are
}

func inspect(request *http.Request) error {
	if request.Method != http.MethodPost || request.URL.String() != endpoint || request.Body == nil {
		return errWrite
	}
	body, err := io.ReadAll(request.Body)
	_ = request.Body.Close()
	if err != nil {
		return fmt.Errorf("read the query: %w", err)
	}
	request.Body = io.NopCloser(bytes.NewReader(body))

	var content struct {
		Query string `json:"query"`
	}
	if err := json.Unmarshal(body, &content); err != nil {
		return errWrite
	}
	// All queries are constants in this package, so a simple test is enough. What others wrote is only in variables.
	query := strings.TrimSpace(content.Query)
	if !strings.HasPrefix(query, "query") || strings.Contains(query, "mutation") || strings.Contains(query, "subscription") {
		return errWrite
	}
	return nil
}
