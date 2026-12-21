package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/xpective/inpinity-pyramid/chain/x/creator/media"
)

func TestExternalMedia(t *testing.T) {
	dir := t.TempDir()
	data := strings.Repeat("data", 500000)
	var out bytes.Buffer
	put := []string{"put", dir, "application/octet-stream"}
	require.NoError(t, run(put, strings.NewReader(data), &out))
	var c media.Content
	require.NoError(t, json.Unmarshal(out.Bytes(), &c))
	check := func() error { return run([]string{"check", dir}, bytes.NewReader(out.Bytes()), &out) }
	require.NoError(t, check())
	for _, prefix := range []string{`{"Version":2,`, `{"extra":true,`} {
		ambiguous := prefix + out.String()[1:]
		require.Error(t, run([]string{"check", dir}, strings.NewReader(ambiguous), &bytes.Buffer{}))
	}
	require.NoError(t, run(put, strings.NewReader(data), &bytes.Buffer{}))
	require.Error(t, c.Verify(strings.NewReader(data+"x")))
	require.Error(t, c.Verify(strings.NewReader(data[1:])))
	path := filepath.Join(dir, c.Digest)
	require.NoError(t, os.WriteFile(path, []byte("x"+data[1:]), 0600))
	require.Error(t, check())
	require.Error(t, run(put, strings.NewReader(data), &bytes.Buffer{}))
	require.NoError(t, os.Remove(path))
	require.Error(t, check())
	require.Error(t, run(put, strings.NewReader(""), &out))
	files, err := os.ReadDir(dir)
	require.NoError(t, err)
	require.Empty(t, files)
}
