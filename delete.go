package main

import (
	"fmt"
	"log"
	"strings"

	blobdb "github.com/limitcantcode/simblob/db"
	fs "github.com/limitcantcode/simblob/fs"
)

// Delete soft-deletes matching rows by setting IsActive to false.
// hard removes the DB row and the blob directory.
// wipeAll is required when filter matches every column as unset, and then removes every row and the store.
func Delete(filter blobdb.DbFilter, hard bool, wipeAll bool, force bool, storePath string, dbPath string) (err error) {
	log.Printf("Beginning delete")
	if isFilterEmpty(filter) {
		if !wipeAll {
			return fmt.Errorf("refusing to delete with an empty filter; enable wipeAll to delete the entire database and store")
		}
		return wipeStore(force, storePath, dbPath)
	}

	log.Printf("Connecting to DB (%s)...", dbPath)
	db, err := blobdb.GetDB(dbPath)
	if err != nil {
		return err
	}
	defer db.Disconnect()

	rows, err := db.Query(filter)
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		log.Printf("No rows matched the filter")
		return nil
	}

	action := "soft-delete (set IsActive=false)"
	if hard {
		action = "hard-delete (remove DB row and blob directory)"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Delete will %s %d blob(s):\n", action, len(rows))
	for _, row := range rows {
		fmt.Fprintf(&b, "  %s\n    directory: %s\n", formatBlobRow(row), fs.GetBlobDirPathFromHash(row.Hash, storePath, false))
	}
	ok, err := confirmAction(b.String(), force)
	if err != nil || !ok {
		return err
	}

	if !hard {
		inactive := false
		if err = db.Update(blobdb.DbUpdateSchema{IsActive: &inactive}, filter); err != nil {
			return err
		}
		log.Printf("Soft-deleted %d row(s)", len(rows))
		return nil
	}

	for _, row := range rows {
		blobPath := fs.GetBlobDirPathFromHash(row.Hash, storePath, false)
		log.Printf("Removing blob directory %s", blobPath)
		if err = fs.Delete(blobPath); err != nil {
			return err
		}
		if err = fs.ClearTempBlobDirFromHash(row.Hash, storePath); err != nil {
			return err
		}
	}
	if err = db.Delete(filter); err != nil {
		return err
	}
	log.Printf("Hard-deleted %d row(s)", len(rows))
	return nil
}

func wipeStore(force bool, storePath string, dbPath string) (err error) {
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
	var b strings.Builder
	fmt.Fprintf(&b, "wipeAll will delete the entire database (%d row(s)) and the store directory %s\n", len(rows), storePath)
	for _, row := range rows {
		fmt.Fprintf(&b, "  %s\n", formatBlobRow(row))
	}
	ok, err := confirmAction(b.String(), force)
	if err != nil || !ok {
		return err
	}
	if err = db.Delete(blobdb.DbFilter{}); err != nil {
		return err
	}
	log.Printf("Removed all DB rows")
	if err = fs.Delete(storePath); err != nil {
		return err
	}
	log.Printf("Removed store directory %s", storePath)
	return nil
}
