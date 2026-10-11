package bootiso

import (
	"github.com/stretchr/testify/require"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestPatchExtract(t *testing.T) {
	initTestConfig(t)
	srcIso := filepath.Join("testdata", "devuan.iso")
	require.FileExists(t, srcIso)
	dstDir := filepath.Join("testdata", "devuan")
	if IsFile(dstDir) || IsDir(dstDir) {
		err := os.RemoveAll(dstDir)
		require.Nil(t, err)
	}
	err := Extract(srcIso, dstDir)
	require.Nil(t, err)
	require.FileExists(t, dstDir)
	err = exec.Command("find", dstDir).Run()
	require.Nil(t, err)
}
