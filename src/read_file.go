package src

import (
	"fmt"
	"os"
)

func validateFile(filePath string) error {
	file, err := os.Open(filePath)
	if err != nil {
		if os.IsPermission(err) {
			return fmt.Errorf("File is protected or not accessible: %w\n", err)
		}

		return fmt.Errorf("%w", err)
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return fmt.Errorf("Could not stat file %s: %w\n", filePath, err)
	}

	mode := info.Mode()
	if mode.IsDir() {
		return fmt.Errorf("%s is a directory\n", filePath)
	}

	return nil
}
