package template

import (
	"github.com/stretchr/testify/require"
	"log"
	"os"
	"path/filepath"
	"testing"
)

func TestTemplateDistFiles(t *testing.T) {
	require.NotEmpty(t, DistFiles)
	for i, file := range DistFiles {
		log.Printf("%d\n%+v\n", i, file)
	}
}

func distRoot(t *testing.T) string {
	cache, err := os.UserCacheDir()
	require.Nil(t, err)
	return filepath.Join(cache, "netboot", "dist")
}

func TestTemplateDistNames(t *testing.T) {
	names, err := DistNames(distRoot(t))
	require.Nil(t, err)
	require.Len(t, names, 5)
	require.Contains(t, names, "alpine")
	require.Contains(t, names, "debian")
	require.Contains(t, names, "devuan")
	require.Contains(t, names, "openbsd")
	require.Contains(t, names, "windows")
	log.Printf("DistNames: %v\n", names)
}

func TestTemplateDistVersions(t *testing.T) {
	names := []string{"alpine", "debian", "devuan", "openbsd", "windows"}
	for _, name := range names {
		versions, err := DistVersions(distRoot(t), name)
		require.Nil(t, err)
		switch name {
		case "debian":
			require.Equal(t, []string{"bookworm", "trixie"}, versions)
		case "openbsd":
			require.Equal(t, []string{"7.8", "7.9", "8.0"}, versions)
		case "alpine":
			require.Equal(t, []string{"3.23.6", "3.24.2"}, versions)
		case "devuan":
			require.Equal(t, []string{"daedalus", "excalibur"}, versions)
		case "windows":
			require.Equal(t, []string{"11"}, versions)
		default:
			require.Truef(t, false, "unexpected OS name: %s", name)
		}
		log.Printf("os=%s versions=%v\n", name, versions)
	}
}

func TestTemplateMap(t *testing.T) {
	osmap := OSMap()
	log.Printf("osmap: %s\n", FormatJSON(osmap))
	require.NotZero(t, len(osmap))
}
