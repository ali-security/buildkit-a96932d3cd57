//go:build linux

package runcexecutor

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/moby/buildkit/executor"
	"github.com/stretchr/testify/require"
)

func TestRunInvalidContainerID(t *testing.T) {
	tmpdir := t.TempDir()
	w := &runcExecutor{
		root:    filepath.Join(tmpdir, "executor"),
		running: make(map[string]chan error),
	}
	require.NoError(t, os.Mkdir(w.root, 0o711))

	for _, id := range []string{"../escape", "a/b", "a-b"} {
		_, err := w.Run(context.TODO(), id, executor.Mount{}, nil, executor.ProcessInfo{}, nil)
		require.ErrorContains(t, err, "invalid container id")
	}
	require.Empty(t, w.running)

	_, err := os.Stat(filepath.Join(tmpdir, "escape"))
	require.ErrorIs(t, err, os.ErrNotExist)
}
