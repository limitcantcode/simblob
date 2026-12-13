package main

import (
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	blobdb "github.com/limitcantcode/simblob/db"
	fs "github.com/limitcantcode/simblob/fs"
)

// Cleanup reconciles the store and the database.
// deactivateExpired sets IsActive=false on rows whose expiry is in the past before any deletion.
// removeUntrackedDirs deletes blob directories whose hash is not in the DB.
// removeOrphanRows deletes DB rows whose blob directory is missing.
// hardDeleteInactive hard-deletes rows with IsActive=false, including their directories.
func Cleanup(deactivateExpired bool, removeUntrackedDirs bool, removeOrphanRows bool, hardDeleteInactive bool, force bool, storePath string, dbPath string) (err error) {
	log.Printf("Beginning cleanup")
	if !deactivateExpired && !removeUntrackedDirs && !removeOrphanRows && !hardDeleteInactive {
		log.Printf("No cleanup flags enabled")
		return nil
	}

	log.Printf("Connecting to DB (%s)...", dbPath)
	db, err := blobdb.GetDB(dbPath)
	if err != nil {
		return err
	}
	defer db.Disconnect()

	rows, err := db.Query(blobdb.DbFilter{})
	if err != nil {
		return err
	}
	now := uint(time.Now().UTC().Unix())
	expired := map[string]blobdb.DbSchema{}
	if deactivateExpired {
		for _, row := range rows {
			if row.IsActive && row.ExpiryTimestamp != 0 && row.ExpiryTimestamp <= now {
				expired[hex.EncodeToString(row.Hash)] = row
			}
		}
	}

	byHash := map[string]blobdb.DbSchema{}
	for _, row := range rows {
		hashHex := hex.EncodeToString(row.Hash)
		if _, ok := expired[hashHex]; ok {
			row.IsActive = false
		}
		byHash[hashHex] = row
	}

	entries, err := listBlobDirs(storePath)
	if err != nil {
		return err
	}
	onDisk := map[string]bool{}
	for _, entry := range entries {
		if !entry.isTemp {
			onDisk[entry.hashHex] = true
		}
	}

	var untracked []blobDir
	var orphanRows []blobdb.DbSchema
	var inactive []blobdb.DbSchema
	if removeUntrackedDirs {
		for _, entry := range entries {
			if _, ok := byHash[entry.hashHex]; !ok {
				untracked = append(untracked, entry)
			}
		}
	}
	if removeOrphanRows {
		for _, row := range byHash {
			if !onDisk[hex.EncodeToString(row.Hash)] {
				orphanRows = append(orphanRows, row)
			}
		}
	}
	orphanSet := map[string]bool{}
	for _, row := range orphanRows {
		orphanSet[hex.EncodeToString(row.Hash)] = true
	}
	if hardDeleteInactive {
		for _, row := range byHash {
			hashHex := hex.EncodeToString(row.Hash)
			if !row.IsActive && !orphanSet[hashHex] {
				inactive = append(inactive, row)
			}
		}
	}

	var expiredRows []blobdb.DbSchema
	for _, row := range expired {
		expiredRows = append(expiredRows, row)
	}
	if len(expiredRows) == 0 && len(untracked) == 0 && len(orphanRows) == 0 && len(inactive) == 0 {
		log.Printf("Cleanup found nothing to change")
		return nil
	}

	var b strings.Builder
	fmt.Fprintf(&b, "Cleanup will apply:\n")
	if deactivateExpired {
		fmt.Fprintf(&b, "Expired rows to mark inactive (%d):\n", len(expiredRows))
		for _, row := range expiredRows {
			fmt.Fprintf(&b, "  %s\n", formatBlobRow(row))
		}
	}
	if removeUntrackedDirs {
		fmt.Fprintf(&b, "Untracked directories (%d):\n", len(untracked))
		for _, entry := range untracked {
			fmt.Fprintf(&b, "  %s\n", entry.path)
		}
	}
	if removeOrphanRows {
		fmt.Fprintf(&b, "DB rows with no directory (%d):\n", len(orphanRows))
		for _, row := range orphanRows {
			fmt.Fprintf(&b, "  %s\n", formatBlobRow(row))
		}
	}
	if hardDeleteInactive {
		fmt.Fprintf(&b, "Inactive rows to hard-delete (%d):\n", len(inactive))
		for _, row := range inactive {
			fmt.Fprintf(&b, "  %s\n    directory: %s\n", formatBlobRow(row), fs.GetBlobDirPathFromHash(row.Hash, storePath, false))
		}
	}
	ok, err := confirmAction(b.String(), force)
	if err != nil || !ok {
		return err
	}

	inactiveFlag := false
	for _, row := range expiredRows {
		hashFilter := blobdb.DbFilter{Hashes: &[][]byte{row.Hash}}
		log.Printf("Marking expired row inactive %x", row.Hash)
		if err = db.Update(blobdb.DbUpdateSchema{IsActive: &inactiveFlag}, hashFilter); err != nil {
			return err
		}
	}
	for _, entry := range untracked {
		log.Printf("Removing untracked directory %s", entry.path)
		if err = fs.Delete(entry.path); err != nil {
			return err
		}
	}
	for _, row := range orphanRows {
		hashFilter := blobdb.DbFilter{Hashes: &[][]byte{row.Hash}}
		log.Printf("Removing orphan row %x", row.Hash)
		if err = db.Delete(hashFilter); err != nil {
			return err
		}
	}
	for _, row := range inactive {
		hashFilter := blobdb.DbFilter{Hashes: &[][]byte{row.Hash}}
		blobPath := fs.GetBlobDirPathFromHash(row.Hash, storePath, false)
		log.Printf("Hard-deleting inactive blob %x", row.Hash)
		if err = fs.Delete(blobPath); err != nil {
			return err
		}
		if err = fs.ClearTempBlobDirFromHash(row.Hash, storePath); err != nil {
			return err
		}
		if err = db.Delete(hashFilter); err != nil {
			return err
		}
	}
	log.Printf("Cleanup complete")
	return nil
}

type blobDir struct {
	path    string
	hashHex string
	isTemp  bool
}

func listBlobDirs(storePath string) (entries []blobDir, err error) {
	partitions, err := os.ReadDir(storePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	for _, partition := range partitions {
		if !partition.IsDir() {
			continue
		}
		partPath := filepath.Join(storePath, partition.Name())
		children, err := os.ReadDir(partPath)
		if err != nil {
			return nil, err
		}
		for _, child := range children {
			if !child.IsDir() {
				continue
			}
			name := child.Name()
			isTemp := strings.HasPrefix(name, "temp_")
			hashHex := name
			if isTemp {
				hashHex = strings.TrimPrefix(name, "temp_")
			}
			if _, err = hex.DecodeString(hashHex); err != nil || len(hashHex) != 64 {
				continue
			}
			entries = append(entries, blobDir{
				path:    filepath.Join(partPath, name),
				hashHex: hashHex,
				isTemp:  isTemp,
			})
		}
	}
	return entries, nil
}
