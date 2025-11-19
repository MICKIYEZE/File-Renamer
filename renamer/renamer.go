package renamer

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"file-renamer/model"
)

// The backend of the renaming logic
func RenameFile(path, action, p1, p2 string) (*model.RenameResult, error) {
	dir := filepath.Dir(path)
	base := filepath.Base(path)
	ext := filepath.Ext(base)
	name := strings.TrimSuffix(base, ext)

	var newName string

	switch action {
	case "prefix":
		newName = p1 + base

	case "suffix":
		newName = name + p1 + ext

	case "replace":
		newName = strings.ReplaceAll(base, p1, p2)

	case "extension":
		newName = name + "." + p1

	case "lowercase":
		newName = strings.ToLower(base)

	case "uppercase":
		newName = strings.ToUpper(base)

	default:
		return nil, fmt.Errorf("unknown action: %s", action)
	}

	newPath := filepath.Join(dir, newName)

	err := os.Rename(path, newPath)
	if err != nil {
		return nil, err
	}

	return &model.RenameResult{
		OldName: base,
		NewName: newName,
	}, nil
}
