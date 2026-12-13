package main

import (
	"fmt"
	"os"
	"text/tabwriter"

	blobdb "github.com/limitcantcode/simblob/db"
)

func Search(filter blobdb.DbFilter, dbPath string) (err error) {
	db, err := blobdb.GetDB(dbPath)
	if err != nil {
		return err
	}
	defer db.Disconnect()

	rows, err := db.Query(filter)
	if err != nil {
		return err
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "HASH\tNAME\tSIZE_MB\tCREATED\tLAST_ACCESSED\tEXPIRY\tACTIVE")
	for _, row := range rows {
		fmt.Fprintf(w, "%x\t%s\t%d\t%s\t%s\t%s\t%t\n",
			row.Hash,
			row.Name,
			row.Size,
			formatTimestamp(row.CreatedTimestamp),
			formatTimestamp(row.LastAccessedTimestamp),
			formatExpiry(row.ExpiryTimestamp),
			row.IsActive,
		)
	}
	fmt.Fprintf(w, "\n%d row(s)\n", len(rows))
	return w.Flush()
}
