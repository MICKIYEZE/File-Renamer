package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"

	"file-renamer/config"
	"file-renamer/renamer"
)

func main() {
	fmt.Println("=== File Renamer v1.0 ===")
	reader := bufio.NewReader(os.Stdin)

	// Directory
	fmt.Println("\nEnter the directory for renaming ( Default: ./test_files/):")
	fmt.Print("> ")
	dir, _ := reader.ReadString('\n')
	dir = config.CleanInput(dir)

	// File name entering with .jpg etc.
	fmt.Println("\nEnter a file pattern ([FILE_NAME].jpg):")
	fmt.Print("> ")
	pattern, _ := reader.ReadString('\n')
	pattern = config.CleanInput(pattern)

	// Action
	fmt.Println("\nChoose an action (prefix, suffix, replace, extension, lowercase, uppercase):")
	fmt.Print("> ")
	action, _ := reader.ReadString('\n')
	action = config.CleanInput(action)

	var param1, param2 string

	// Actions depending on user choice
	switch action {
	case "prefix":
		fmt.Println("\nEnter prefix value:")
		fmt.Print("> ")
		param1, _ = reader.ReadString('\n')
		param1 = config.CleanInput(param1)

	case "suffix":
		fmt.Println("\nEnter suffix value:")
		fmt.Print("> ")
		param1, _ = reader.ReadString('\n')
		param1 = config.CleanInput(param1)

	case "replace":
		fmt.Println("\nEnter the substring to replace:")
		fmt.Print("> ")
		param1, _ = reader.ReadString('\n')
		param1 = config.CleanInput(param1)

		fmt.Println("\nEnter the new substring:")
		fmt.Print("> ")
		param2, _ = reader.ReadString('\n')
		param2 = config.CleanInput(param2)

	case "extension":
		fmt.Println("\nEnter the new extension (without dot, e.g. png):")
		fmt.Print("> ")
		param1, _ = reader.ReadString('\n')
		param1 = config.CleanInput(param1)
	}

	files, _ := filepath.Glob(filepath.Join(dir, pattern))
	fmt.Printf("\n Files found: %d\n\n", len(files))

	successCount := 0

	for _, file := range files {
		result, err := renamer.RenameFile(file, action, param1, param2)
		if err != nil {
			fmt.Printf("Error renaming %s: %v\n", file, err)
			continue
		}

		fmt.Printf("• %s → %s\n", result.OldName, result.NewName)
		successCount++
	}

	fmt.Printf("\n Successfully renamed: %d files\n", successCount)
}
