package fs

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

func IsExists(fp string) (bool, error) {
	_, err := os.Stat(fp)

	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		} else {
			return false, err
		}
	}

	return true, nil
}

func IsDir(fp string) (bool, error) {
	exists, err := IsExists(fp)
	if err != nil || !exists {
		return false, err
	}

	fi, err := os.Stat(fp)
	if err != nil {
		return false, err
	}

	return fi.IsDir(), nil

}

func EnsureDir(fp string) (err error) {
	// New directory
	var exists bool = false
	exists, err = IsExists(fp)
	if err != nil {
		return err
	} else if !exists {
		err = os.Mkdir(fp, FS_PERM)
		if err != nil {
			return err
		}
		return nil
	}

	// Existing directory
	var isDir bool
	isDir, err = IsDir(fp)
	if err != nil {
		return err
	} else if !isDir {
		return fmt.Errorf("Can't create directory when file with same name exists (%s)", fp)
	}
	return nil
}

// Does not overwrite destination. If that is desired, delete the destination beforehand
func Move(src string, dest string) (err error) {
	var exists bool = false

	exists, err = IsExists(src)
	if err != nil {
		return err
	} else if !exists { // Source must exist
		return fmt.Errorf("Attempted move from non-existant source: %s", src)
	}

	exists, err = IsExists(dest)
	if err != nil {
		return err
	} else if exists { // Destination must not exist
		return fmt.Errorf("Attempted move to existing destination: %s", dest)
	}

	err = os.Rename(src, dest)
	return err
}

// Destination must exist as a directory
func Copy(src string, dest string) (err error) {
	var srcFI, destFI os.FileInfo

	srcFI, err = os.Stat(src)
	if err != nil {
		return err
	}
	destFI, err = os.Stat(dest)
	if err != nil {
		return err
	}

	if !destFI.IsDir() {
		return fmt.Errorf("Attempted copy to non-directory (%s)", dest)
	}

	if srcFI.IsDir() {
		err = os.CopyFS(dest, os.DirFS(src))
		if err != nil {
			return err
		}
	} else {
		var data []byte
		data, err = os.ReadFile(src)
		if err != nil {
			return err
		}
		err = os.WriteFile(filepath.Join(dest, filepath.Base(src)), data, FS_PERM)
		if err != nil {
			return err
		}
	}

	return nil
}

func Delete(target string) (err error) {
	absTarget, err := filepath.Abs(target)
	if err != nil {
		return nil
	} else if len(absTarget) == 0 || absTarget == "/" {
		return fmt.Errorf("Attempted to delete root from target path: %s", target)
	}

	err = os.RemoveAll(absTarget)
	return err
}

func ListFiles(fp string) (filesToRead []string, err error) {
	targetFI, err := os.Stat(fp)
	if err != nil {
		return nil, err
	}

	if !targetFI.IsDir() {
		return []string{fp}, nil
	}

	err = filepath.WalkDir(fp, func(path string, d fs.DirEntry, err error) error {
		fi, err := os.Stat(path)
		if err != nil {
			return err
		} else if !fi.IsDir() {
			filesToRead = append(filesToRead, path)
		}
		return nil
	})
	return filesToRead, err
}

func GetMBSize(target string) (totalSize uint, err error) {
	files, err := ListFiles(target)
	if err != nil {
		return 0, err
	}

	totalSize = 0
	for _, filepath := range files {
		stat, err := os.Stat(filepath)
		if err != nil {
			return 0, err
		}
		totalSize += uint(stat.Size() / MBSIZE)
	}
	return totalSize, err
}
