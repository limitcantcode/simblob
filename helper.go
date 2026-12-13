package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	blobdb "github.com/limitcantcode/simblob/db"
)

func checkError(e error) {
	if e != nil {
		panic(e)
	}
}

func isFilterEmpty(filter blobdb.DbFilter) bool {
	return filter.Hashes == nil &&
		filter.Names == nil &&
		filter.MinSize == nil &&
		filter.MaxSize == nil &&
		filter.MinCreatedTimestamp == nil &&
		filter.MaxCreatedTimestamp == nil &&
		filter.MinLastAccessedTimestamp == nil &&
		filter.MaxLastAccessedTimestamp == nil &&
		filter.MinExpiryTimestamp == nil &&
		filter.MaxExpiryTimestamp == nil &&
		filter.IsActive == nil
}

func confirmAction(detail string, force bool) (ok bool, err error) {
	log.Printf("%s", detail)
	if force {
		log.Printf("Force enabled. Proceeding without confirmation.")
		return true, nil
	}
	reader := bufio.NewReader(os.Stdin)
	for {
		log.Printf("Proceed? (Y/n): ")
		var input string
		if input, err = reader.ReadString('\n'); err != nil {
			return false, err
		}
		input = strings.TrimSpace(input)
		if input == "Y" || input == "y" {
			log.Printf("Confirmed")
			return true, nil
		} else if input == "n" || input == "N" {
			log.Printf("Denied. Terminating operation...")
			return false, nil
		}
		log.Printf("\"%s\" is not a valid option", input)
	}
}

func formatBlobRow(row blobdb.DbSchema) string {
	return fmt.Sprintf("%x  name=%q  size=%dMB  created=%s  last_accessed=%s  expiry=%s  active=%t",
		row.Hash,
		row.Name,
		row.Size,
		formatTimestamp(row.CreatedTimestamp),
		formatTimestamp(row.LastAccessedTimestamp),
		formatExpiry(row.ExpiryTimestamp),
		row.IsActive,
	)
}

func formatTimestamp(ts uint) string {
	if ts == 0 {
		return "-"
	}
	return time.Unix(int64(ts), 0).UTC().Format(time.RFC3339)
}

func formatExpiry(ts uint) string {
	if ts == 0 {
		return "never"
	}
	return formatTimestamp(ts)
}
