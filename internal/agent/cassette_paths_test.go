package agent

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"charm.land/fantasy"
	"github.com/stretchr/testify/require"
)

func TestTestEnvWorkingDirIsUniquePerRun(t *testing.T) {
	t.Parallel()

	var dirs []string
	for range 2 {
		t.Run("env", func(t *testing.T) {
			dirs = append(dirs, testEnv(t).workingDir)
		})
	}
	require.Len(t, dirs, 2)
	require.NotEqual(t, dirs[0], dirs[1])
	for _, d := range dirs {
		require.False(t, strings.HasPrefix(filepath.ToSlash(d), cassetteRoot+"/"),
			"working dir %q must not live under the shared cassette root", d)
	}
}

func TestPinCassettePathsRewritesToolInputAndOutput(t *testing.T) {
	t.Parallel()

	realDir := filepath.Join(t.TempDir(), "work")
	pinned := cassetteWorkingDir(t)

	var gotInput string
	echo := fantasy.NewAgentTool("echo", "echo the input",
		func(_ context.Context, _ struct{}, call fantasy.ToolCall) (fantasy.ToolResponse, error) {
			gotInput = call.Input
			return fantasy.NewTextResponse("wrote " + filepath.Join(realDir, "a.txt")), nil
		})

	tools := pinCassettePaths(t, realDir, []fantasy.AgentTool{echo})
	require.Len(t, tools, 1)
	require.Equal(t, "echo", tools[0].Info().Name)

	resp, err := tools[0].Run(t.Context(), fantasy.ToolCall{
		ID:    "1",
		Name:  "echo",
		Input: `{"file_path": "` + pinned + `/a.txt"}`,
	})
	require.NoError(t, err)
	require.Equal(t, `{"file_path": "`+filepath.ToSlash(realDir)+`/a.txt"}`, gotInput)
	require.Equal(t, "wrote "+pinned+"/a.txt", filepath.ToSlash(resp.Content))
}
