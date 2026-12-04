package bootiso

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func Extract(isoImage, targetDir string) error {
	if IsDir(targetDir) {
		return Fatalf("target directory exists: %s", targetDir)
	}
	fs, err := openImageFS(isoImage)
	if err != nil {
		return Fatal(err)
	}
	files, err := walkFS(fs, ".")
	if err != nil {
		return Fatal(err)
	}
	err = os.Mkdir(targetDir, 0700)
	if err != nil {
		return Fatal(err)
	}
	for _, file := range files {
		fmt.Printf("file=%s\n", file)
		targetPath := filepath.Join(targetDir, file)
		fmt.Printf("targetPath=%s\n", targetPath)
		if strings.HasSuffix(file, "/") {
			err := os.Mkdir(targetPath, 0700)
			if err != nil {
				return Fatal(err)
			}
		} else {
			err := copyFileFromImage(fs, targetPath, file)
			if err != nil {
				return Fatal(err)
			}
		}
	}
	return nil
}
