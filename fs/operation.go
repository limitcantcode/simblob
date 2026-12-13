package fs

import (
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
)

func GetBlobNameFromHash(hash []byte) string {
	return hex.EncodeToString(hash)
}

func GetPartitionNameFromString(fullName string) string {
	return fullName[:2]
}

func GetPartitionNameFromHash(hash []byte) string {
	var hashStr string = hex.EncodeToString(hash)
	return GetPartitionNameFromString(hashStr)
}

func GetPartitionDirPathFromName(fullName string, root string) (partPath string) {
	return filepath.Join(root, GetPartitionNameFromString(fullName))
}

func GetPartitionDirPathFromHash(hash []byte, root string) (partPath string) {
	return GetPartitionDirPathFromName(GetPartitionNameFromHash(hash), root)
}

func GetBlobDirPathFromName(fullName string, root string, isTemp bool) (blobPath string) {
	var partPath string = GetPartitionDirPathFromName(fullName, root)
	var dirName string
	if isTemp {
		dirName = "temp_" + fullName
	} else {
		dirName = fullName
	}
	blobPath = filepath.Join(partPath, dirName)
	return blobPath
}

func GetBlobDirPathFromHash(hash []byte, root string, isTemp bool) (blobPath string) {
	var blobName string = GetBlobNameFromHash(hash)
	return GetBlobDirPathFromName(blobName, root, isTemp)
}

// Returns path to blob dir. On error, don't return empty string just in case it can refer to root of fs aka "/"
// Does not overwrite. If desired, target must be deleted
func CreateBlobDirFromName(fullName string, root string, isTemp bool) (blobPath string, err error) {
	var partPath string = GetPartitionDirPathFromName(fullName, root)
	blobPath = GetBlobDirPathFromName(fullName, root, isTemp)

	err = EnsureDir(partPath)
	if err != nil {
		return ERROR_FP, err
	}

	exists, err := IsExists(blobPath)
	if err != nil {
		return ERROR_FP, err
	} else if exists {
		return ERROR_FP, fmt.Errorf("Attempted to overwrite existing path: %s", blobPath)
	}

	err = os.Mkdir(blobPath, FS_PERM)
	if err != nil {
		return ERROR_FP, err
	}

	return blobPath, err
}

func CreateBlobDirFromHash(hash []byte, root string, isTemp bool) (blobPath string, err error) {
	return CreateBlobDirFromName(GetBlobNameFromHash(hash), root, isTemp)
}

func CommitBlobDirFromName(fullName string, root string) (blobPath string, err error) {
	var (
		tempDir   string = GetBlobDirPathFromName(fullName, root, true)
		targetDir string = GetBlobDirPathFromName(fullName, root, false)
	)

	tempDirCheck, err := IsDir(tempDir)
	if err != nil {
		return ERROR_FP, err
	} else if !tempDirCheck {
		return ERROR_FP, fmt.Errorf("Attempted to commit from non-existant temp directory: %s", tempDir)
	}

	targetDirCheck, err := IsExists(targetDir)
	if err != nil {
		return ERROR_FP, err
	} else if targetDirCheck {
		return ERROR_FP, fmt.Errorf("Attempted to commit to existant target directory: %s", targetDir)
	}

	err = Move(tempDir, targetDir)
	if err != nil {
		return ERROR_FP, err
	}
	return targetDir, nil
}

func CommitBlobDirFromHash(hash []byte, root string) (blobPath string, err error) {
	return CommitBlobDirFromName(GetBlobNameFromHash(hash), root)
}

func ClearTempBlobDirFromName(fullName string, root string) (err error) {
	var tempDir string = GetBlobDirPathFromName(fullName, root, true)
	return Delete(tempDir)
}

func ClearTempBlobDirFromHash(hash []byte, root string) (err error) {
	return ClearTempBlobDirFromName(GetBlobNameFromHash(hash), root)
}

func ClearBlobDirFromName(fullName string, root string) (err error) {
	var targetDir string = GetBlobDirPathFromName(fullName, root, true)
	return Delete(targetDir)
}

func ClearBlobDirFromHash(hash []byte, root string) (err error) {
	return ClearBlobDirFromName(GetBlobNameFromHash(hash), root)
}
