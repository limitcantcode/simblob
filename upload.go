package main

import (
	"log"
	"time"

	blobdb "github.com/limitcantcode/simblob/db"
	fs "github.com/limitcantcode/simblob/fs"
)

func Upload(targetPath string, name string, forceOverwrite bool, noExpire bool, expiryOffset uint, storePath string, dbPath string) (err error) {
	log.Printf("Beginning upload")
	var timestamp = uint(time.Now().UTC().Unix())

	log.Printf("Connecting to DB (%s)...", dbPath)
	db, err := blobdb.GetDB(dbPath)
	if err != nil {
		return err
	}
	defer db.Disconnect()
	log.Printf("Connected to DB")

	// Process source info
	log.Printf("Processing source files...")
	targetHash, err := fs.HashPath(targetPath)
	log.Printf("Computed hash: %x", targetHash)
	totalSize, err := fs.GetMBSize(targetPath)
	log.Printf("Detected disk size: %d", totalSize)
	log.Printf("Processed source files")

	// Deduplicate
	log.Printf("Fetching clashing entries...")
	var duplicateHashRows []blobdb.DbSchema
	if duplicateHashRows, err = db.Query(blobdb.DbFilter{Hashes: &[][]byte{targetHash}}); err != nil {
		return err
	}
	var hasClashing bool = (len(duplicateHashRows)) > 0
	log.Printf("Found %d rows with clashing hashes", len(duplicateHashRows))
	for _, row := range duplicateHashRows {
		log.Printf("  %s", formatBlobRow(row))
	}
	if hasClashing {
		var ok bool
		ok, err = confirmAction("", forceOverwrite)
		if err != nil || !ok {
			return err
		}
	}

	// Begin transaction
	log.Printf("Copy target (%s) to transactional directory under blob store directory (%s)...", targetPath, fs.GetBlobDirPathFromHash(targetHash, storePath, true))
	var tempBlobPath string
	if err = fs.ClearTempBlobDirFromHash(targetHash, storePath); err != nil {
		return err
	}
	log.Printf("Cleared transactional directory (%s)", fs.GetBlobDirPathFromHash(targetHash, storePath, true))
	if tempBlobPath, err = fs.CreateBlobDirFromHash(targetHash, storePath, true); err != nil {
		return err
	}
	log.Printf("Copying to transactional directory (%s)...", tempBlobPath)
	if err = fs.Copy(targetPath, tempBlobPath); err != nil {
		return err
	}
	log.Printf("Transactional copy complete")

	// Commit to change
	log.Printf("Committing transaction to final directory (%s)", fs.GetBlobDirPathFromHash(targetHash, storePath, false))
	var finalBlobDirPath string
	if err = fs.ClearBlobDirFromHash(targetHash, storePath); err != nil {
		return err
	}
	log.Printf("Cleared final directory (%s)", fs.GetBlobDirPathFromHash(targetHash, storePath, false))
	if finalBlobDirPath, err = fs.CommitBlobDirFromHash(targetHash, storePath); err != nil {
		return err
	}
	log.Printf("Moved transactional directory (%s) to final directory (%s)", tempBlobPath, finalBlobDirPath)

	log.Printf("Updating DB...")
	if hasClashing {
		log.Printf("Removing clashing entries...")
		err = db.Delete(blobdb.DbFilter{
			Hashes: &[][]byte{targetHash},
		})
		if err != nil {
			return err
		}
		log.Printf("Removed %d clashing entries", len(duplicateHashRows))
	}
	var expiry uint
	if noExpire {
		log.Printf("Expiry disabled for this upload")
	} else {
		expiry = timestamp + expiryOffset
		log.Printf("Expiry set to %s (%d seconds after creation)", formatTimestamp(expiry), expiryOffset)
	}
	newDBRow := blobdb.DbSchema{
		Hash:                  targetHash,
		Name:                  name,
		Size:                  totalSize,
		CreatedTimestamp:      timestamp,
		LastAccessedTimestamp: timestamp,
		ExpiryTimestamp:       expiry,
		IsActive:              true,
	}
	log.Printf("Inserting row for new entry: %#v", newDBRow)
	err = db.Insert(newDBRow)
	if err != nil {
		return err
	}
	log.Printf("Updated DB")
	log.Printf("Upload transaction complete")
	log.Printf("Successfully uploaded a new blob: %x", targetHash)
	return nil
}
