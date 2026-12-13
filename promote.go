package main

import (
	"fmt"
	"log"
	"strings"

	blobdb "github.com/limitcantcode/simblob/db"
)

// Promote clears ExpiryTimestamp on matching rows so they do not expire.
func Promote(filter blobdb.DbFilter, force bool, dbPath string) (err error) {
	log.Printf("Beginning promote")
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

	var b strings.Builder
	fmt.Fprintf(&b, "Promote will set ExpiryTimestamp to 0 (never) on %d blob(s):\n", len(rows))
	for _, row := range rows {
		fmt.Fprintf(&b, "  %s\n", formatBlobRow(row))
	}
	ok, err := confirmAction(b.String(), force)
	if err != nil || !ok {
		return err
	}

	never := uint(0)
	if err = db.Update(blobdb.DbUpdateSchema{ExpiryTimestamp: &never}, filter); err != nil {
		return err
	}
	log.Printf("Promoted %d row(s)", len(rows))
	return nil
}
