package commands

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestFetchLatestVersion(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		delay := 10 * time.Millisecond
		if r.URL.Path == "/slow" {
			delay = 2 * time.Second
		}
		select {
		case <-r.Context().Done():
			return
		case <-time.After(delay):
			_, _ = io.WriteString(w, `{"tag_name":"v1.2.3"}`)
		}
	}))
	defer server.Close()

	t.Run("delayed response", func(t *testing.T) {
		version, err := fetchLatestVersion(context.Background(), server.URL, updateCheckTimeout)
		assert.NoError(t, err)
		assert.Equal(t, "v1.2.3", version)
	})

	t.Run("client timeout", func(t *testing.T) {
		_, err := fetchLatestVersion(context.Background(), server.URL+"/slow", 50*time.Millisecond)
		assert.ErrorIs(t, err, context.DeadlineExceeded)
	})

	t.Run("command canceled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := fetchLatestVersion(ctx, server.URL, updateCheckTimeout)
		assert.ErrorIs(t, err, context.Canceled)
	})
}
