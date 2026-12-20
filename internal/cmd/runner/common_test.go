package runner_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/berquerant/git-iter-go/internal/cmd/parse"
	cmdRunner "github.com/berquerant/git-iter-go/internal/cmd/runner"
	"github.com/berquerant/git-iter-go/internal/config"
	"github.com/berquerant/git-iter-go/internal/output"
	iterRunner "github.com/berquerant/git-iter-go/internal/runner"
	"github.com/berquerant/git-iter-go/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type blockingRunner struct{}

func (blockingRunner) Run(ctx context.Context, _ string, _ []string, _, _ io.Writer) error {
	<-ctx.Done()
	return ctx.Err()
}

func TestRunGrep_FailFastPreservesTaskError(t *testing.T) {
	t.Parallel()

	boom := errors.New("boom")
	finder := &testutil.FakeFinder{Paths: []string{"/repos/a", "/repos/b"}}
	cfg := &config.Config{ReposRoot: "/repos", MaxProcs: 1, FailFast: true}

	var stdout, stderr bytes.Buffer
	err := cmdRunner.RunGrep(
		context.Background(), cfg, "text",
		parse.GrepArgs{GitGrepArgs: []string{"needle"}},
		finder, &testutil.FakeRunner{Err: boom},
		&stdout, &stderr,
	)
	require.Error(t, err)
	assert.ErrorIs(t, err, boom)
	var taskErr *iterRunner.TaskError
	assert.True(t, errors.As(err, &taskErr))
}

func TestRunGrep_TimeoutRespectedInTextAndJSONModes(t *testing.T) {
	t.Parallel()

	finder := &testutil.FakeFinder{Paths: []string{"/repos/a"}}

	t.Run("text mode", func(t *testing.T) {
		t.Parallel()
		cfg := &config.Config{ReposRoot: "/repos", MaxProcs: 1, FailFast: true, Timeout: 20 * time.Millisecond}
		var stdout, stderr bytes.Buffer
		err := cmdRunner.RunGrep(
			context.Background(), cfg, "text",
			parse.GrepArgs{GitGrepArgs: []string{"needle"}},
			finder, blockingRunner{},
			&stdout, &stderr,
		)
		require.Error(t, err)
		assert.ErrorIs(t, err, context.DeadlineExceeded)
	})

	t.Run("json mode", func(t *testing.T) {
		t.Parallel()
		cfg := &config.Config{ReposRoot: "/repos", MaxProcs: 1, Timeout: 20 * time.Millisecond}
		var stdout, stderr bytes.Buffer
		err := cmdRunner.RunGrep(
			context.Background(), cfg, "json",
			parse.GrepArgs{GitGrepArgs: []string{"needle"}},
			finder, blockingRunner{},
			&stdout, &stderr,
		)
		require.NoError(t, err)
		var res output.Result
		require.NoError(t, json.Unmarshal(bytes.TrimSpace(stdout.Bytes()), &res))
		assert.NotEqual(t, 0, res.ExitCode)
	})
}
