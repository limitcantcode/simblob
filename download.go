package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	blobdb "github.com/limitcantcode/simblob/db"
	fs "github.com/limitcantcode/simblob/fs"
)

// Download copies matching blob directories into dest, one directory per blob.
// unpack copies each blob's files into dest itself.
// downloadAll is required when filter is empty, and then downloads every row.
func Download(filter blobdb.DbFilter, dest string, unpack bool, downloadAll bool, force bool, storePath string, dbPath string) (err error) {
	log.Printf("Beginning download")
	if dest == "" {
		if dest, err = os.Getwd(); err != nil {
			return err
		}
		log.Printf("Destination defaulted to the current directory (%s)", dest)
	}
	if isFilterEmpty(filter) {
		if !downloadAll {
			return fmt.Errorf("refusing to download with an empty filter; enable downloadAll to download every blob")
		}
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

	mode := "as blob directories side by side"
	if unpack {
		mode = "unpacked into the destination root"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Download will copy %d blob(s) to %s %s:\n", len(rows), dest, mode)
	for _, row := range rows {
		fmt.Fprintf(&b, "  %s\n    source: %s\n", formatBlobRow(row), fs.GetBlobDirPathFromHash(row.Hash, storePath, false))
	}
	ok, err := confirmAction(b.String(), force)
	if err != nil || !ok {
		return err
	}

	if err = fs.EnsureDir(dest); err != nil {
		return err
	}

	accessed := uint(time.Now().UTC().Unix())
	for _, row := range rows {
		src := fs.GetBlobDirPathFromHash(row.Hash, storePath, false)
		exists, err := fs.IsDir(src)
		if err != nil {
			return err
		}
		if !exists {
			return fmt.Errorf("blob directory missing for %x: %s", row.Hash, src)
		}
		target := dest
		if !unpack {
			target = filepath.Join(dest, fs.GetBlobNameFromHash(row.Hash))
			if err = os.Mkdir(target, 0777); err != nil {
				return err
			}
		}
		log.Printf("Copying %s to %s", src, target)
		if err = fs.Copy(src, target); err != nil {
			return err
		}
		hashFilter := blobdb.DbFilter{Hashes: &[][]byte{row.Hash}}
		if err = db.Update(blobdb.DbUpdateSchema{LastAccessedTimestamp: &accessed}, hashFilter); err != nil {
			return err
		}
		log.Printf("Updated last accessed time for %x", row.Hash)
	}
	log.Printf("Downloaded %d blob(s) to %s", len(rows), dest)
	return nil
}
