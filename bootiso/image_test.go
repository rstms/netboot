package bootiso

import (
	"github.com/rstms/netboot/files"
	"github.com/rstms/netboot/template"
	"github.com/stretchr/testify/require"
	"log"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"testing"
)

const NETBOOT_IPXE_IMG = "rstms-netboot.img.gz"
const NETBOOT_IPXE_ISO = "rstms-netboot.iso.gz"
const NETBOOT_IPXE_EFI = "rstms-netboot.efi.gz"

var imageFile string

func initTestConfig(t *testing.T) {
	configFile := filepath.Join("testdata", "config.yaml")
	Init("netboot", Version, configFile)
}

func extractOpenBSDISO(t *testing.T) string {
	sourceImage, err := filepath.Abs(filepath.Join("testdata", "openbsd.iso"))
	require.Nil(t, err)
	if IsFile(sourceImage) {
		err = os.Remove(sourceImage)
		require.Nil(t, err)
	}
	err = files.UnzipFileFromFS(sourceImage, path.Join("ipxe", "openbsd-8.0-amd64.iso.gz"), template.Ipxe)
	require.Nil(t, err)
	return sourceImage
}

func TestBootISOListFiles(t *testing.T) {
	initTestConfig(t)
	sourceImage := extractOpenBSDISO(t)
	require.NotEmpty(t, sourceImage)
}

func TestCreateNetbootISO(t *testing.T) {
	initTestConfig(t)

	outputImage, err := filepath.Abs(filepath.Join("testdata", "output.iso"))
	require.Nil(t, err)
	if IsFile(outputImage) {
		err = os.Remove(outputImage)
		require.Nil(t, err)
	}

	sourceImage, err := filepath.Abs(filepath.Join("testdata", NETBOOT_IPXE_ISO))
	require.Nil(t, err)
	if IsFile(sourceImage) {
		err = os.Remove(sourceImage)
		require.Nil(t, err)
	}
	err = files.UnzipFileFromFS(sourceImage, path.Join("ipxe", NETBOOT_IPXE_ISO), template.Ipxe)
	require.Nil(t, err)

	efiImage, err := filepath.Abs(filepath.Join("testdata", "BOOTX64.EFI"))
	require.Nil(t, err)
	if IsFile(efiImage) {
		err = os.Remove(efiImage)
		require.Nil(t, err)
	}
	err = files.UnzipFileFromFS(efiImage, path.Join("ipxe", NETBOOT_IPXE_EFI), template.Ipxe)
	require.Nil(t, err)

	autoexecFile, err := filepath.Abs(filepath.Join("testdata", "autoexec.ipxe"))
	require.Nil(t, err)
	if IsFile(autoexecFile) {
		err = os.Remove(autoexecFile)
		require.Nil(t, err)
	}
	err = files.CopyFileFromFS(autoexecFile, path.Join("ipxe", "openbsd-autoexec.ipxe"), template.Ipxe)
	require.Nil(t, err)

	rootFiles := []string{autoexecFile}
	err = CreateNetbootISO(outputImage, sourceImage, efiImage, rootFiles)
	require.Nil(t, err)
}

func TestCreateOpenBSDISO(t *testing.T) {
	initTestConfig(t)

	outputImage, err := filepath.Abs(filepath.Join("testdata", "output.iso"))
	require.Nil(t, err)
	if IsFile(outputImage) {
		err = os.Remove(outputImage)
		require.Nil(t, err)
	}

	sourceImage := extractOpenBSDISO(t)
	/*
		sourceImage, err := filepath.Abs(filepath.Join("testdata", "openbsd.iso"))
		require.Nil(t, err)
		if IsFile(sourceImage) {
			err = os.Remove(sourceImage)
			require.Nil(t, err)
		}
		err = files.UnzipFileFromFS(sourceImage, path.Join("ipxe", "openbsd-8.0-amd64.iso.gz"), template.Ipxe)
		require.Nil(t, err)
	*/

	efiImage, err := filepath.Abs(filepath.Join("testdata", "BOOTX64.EFI"))
	require.Nil(t, err)
	if IsFile(efiImage) {
		err = os.Remove(efiImage)
		require.Nil(t, err)
	}
	err = files.UnzipFileFromFS(efiImage, path.Join("ipxe", NETBOOT_IPXE_EFI), template.Ipxe)
	require.Nil(t, err)

	autoexecFile, err := filepath.Abs(filepath.Join("testdata", "autoexec.ipxe"))
	require.Nil(t, err)
	if IsFile(autoexecFile) {
		err = os.Remove(autoexecFile)
		require.Nil(t, err)
	}
	err = files.CopyFileFromFS(autoexecFile, path.Join("ipxe", "openbsd-autoexec.ipxe"), template.Ipxe)
	require.Nil(t, err)

	fooFile := filepath.Join("testdata", "foo")
	writeTestFile(t, fooFile)

	rootFiles := []string{autoexecFile, fooFile}
	err = CreateNetbootISO(outputImage, sourceImage, efiImage, rootFiles)
	require.Nil(t, err)
}

func writeTestFile(t *testing.T, filename string) {
	data, err := exec.Command("fortune").Output()
	require.Nil(t, err)
	err = os.WriteFile(filename, data, 0600)
	require.Nil(t, err)
}

func TestCreateISO(t *testing.T) {
	initTestConfig(t)
	srcDir := filepath.Join("testdata", "isofiles")
	if !IsDir(srcDir) {
		err := os.Mkdir(srcDir, 0700)
		require.Nil(t, err)
		err = os.MkdirAll(filepath.Join(srcDir, "foo", "bar", "baz"), 0700)
		require.Nil(t, err)
		writeTestFile(t, filepath.Join(srcDir, "test1"))
		writeTestFile(t, filepath.Join(srcDir, "foo", "test2"))
		writeTestFile(t, filepath.Join(srcDir, "bar", "test3"))
		writeTestFile(t, filepath.Join(srcDir, "baz", "test4"))
	}
	isoFile := filepath.Join("testdata", "out.iso")
	if IsFile(isoFile) {
		err := os.Remove(isoFile)
		require.Nil(t, err)
	}
	err := CreateISO(isoFile, srcDir, "test_iso", true)
	require.Nil(t, err)
	info, err := exec.Command("isoinfo", "-d", "-i", isoFile).Output()
	require.Nil(t, err)
	log.Println(string(info))
}
