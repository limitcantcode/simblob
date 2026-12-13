package blobdb

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
)

type DbSchema struct {
	Hash                  []byte // Primary key
	Name                  string
	Size                  uint // in MB
	CreatedTimestamp      uint
	LastAccessedTimestamp uint
	ExpiryTimestamp       uint
	IsActive              bool
}

type DbFilter struct {
	Hashes                   *[][]byte
	Names                    *[]string
	MinSize                  *uint
	MaxSize                  *uint
	MinCreatedTimestamp      *uint
	MaxCreatedTimestamp      *uint
	MinLastAccessedTimestamp *uint
	MaxLastAccessedTimestamp *uint
	MinExpiryTimestamp       *uint
	MaxExpiryTimestamp       *uint
	IsActive                 *bool
}

type DbUpdateSchema struct {
	Name                  *string
	LastAccessedTimestamp *uint
	ExpiryTimestamp       *uint
	IsActive              *bool
}

func extendQueryFilter(queryString string, isWhereAdded bool) string {
	if !isWhereAdded {
		queryString += " WHERE"
	} else {
		queryString += " AND"
	}
	return queryString
}

func createWhereString(filter DbFilter) (string, []any) {
	var queryString string = ""
	isWhereAdded := false
	var filterArgs []any

	if filter.Hashes != nil {
		queryString = extendQueryFilter(queryString, isWhereAdded)
		isWhereAdded = true
		if len(*filter.Hashes) > 1 {
			queryString += " ("
		}
		var isFirst = true
		for _, hash := range *filter.Hashes {
			if !isFirst {
				queryString += " OR"
			}
			queryString += " hash = ?"
			filterArgs = append(filterArgs, hash)
			isFirst = false
		}
		if len(*filter.Hashes) > 1 {
			queryString += " )"
		}
	}

	if filter.Names != nil {
		queryString = extendQueryFilter(queryString, isWhereAdded)
		isWhereAdded = true
		if len(*filter.Names) > 1 {
			queryString += " ("
		}
		var isFirst = true
		for _, name := range *filter.Names {
			if !isFirst {
				queryString += " OR"
			}
			queryString += " name = ?"
			filterArgs = append(filterArgs, name)
			isFirst = false
		}
		if len(*filter.Names) > 1 {
			queryString += " )"
		}
	}

	if filter.MinSize != nil {
		queryString = extendQueryFilter(queryString, isWhereAdded)
		isWhereAdded = true
		queryString += " minSize >= ?"
		filterArgs = append(filterArgs, *filter.MinSize)
	}
	if filter.MaxSize != nil {
		queryString = extendQueryFilter(queryString, isWhereAdded)
		isWhereAdded = true
		queryString += " maxSize <= ?"
		filterArgs = append(filterArgs, *filter.MaxSize)
	}

	if filter.MinCreatedTimestamp != nil {
		queryString = extendQueryFilter(queryString, isWhereAdded)
		isWhereAdded = true
		queryString += " minCreatedTimestamp >= ?"
		filterArgs = append(filterArgs, *filter.MinCreatedTimestamp)
	}
	if filter.MaxCreatedTimestamp != nil {
		queryString = extendQueryFilter(queryString, isWhereAdded)
		isWhereAdded = true
		queryString += " maxCreatedTimestamp <= ?"
		filterArgs = append(filterArgs, *filter.MaxCreatedTimestamp)
	}

	if filter.MinLastAccessedTimestamp != nil {
		queryString = extendQueryFilter(queryString, isWhereAdded)
		isWhereAdded = true
		queryString += " minLastAccessedTimestamp >= ?"
		filterArgs = append(filterArgs, *filter.MinLastAccessedTimestamp)
	}
	if filter.MaxLastAccessedTimestamp != nil {
		queryString = extendQueryFilter(queryString, isWhereAdded)
		isWhereAdded = true
		queryString += " maxLastAccessedTimestamp <= ?"
		filterArgs = append(filterArgs, *filter.MaxLastAccessedTimestamp)
	}

	if filter.MinLastAccessedTimestamp != nil {
		queryString = extendQueryFilter(queryString, isWhereAdded)
		isWhereAdded = true
		queryString += " minLastAccessedTimestamp >= ?"
		filterArgs = append(filterArgs, *filter.MinLastAccessedTimestamp)
	}
	if filter.MaxLastAccessedTimestamp != nil {
		queryString = extendQueryFilter(queryString, isWhereAdded)
		isWhereAdded = true
		queryString += " maxLastAccessedTimestamp <= ?"
		filterArgs = append(filterArgs, *filter.MaxLastAccessedTimestamp)
	}

	if filter.MinExpiryTimestamp != nil {
		queryString = extendQueryFilter(queryString, isWhereAdded)
		isWhereAdded = true
		queryString += " minExpiryTimestamp >= ?"
		filterArgs = append(filterArgs, *filter.MinExpiryTimestamp)
	}
	if filter.MaxExpiryTimestamp != nil {
		queryString = extendQueryFilter(queryString, isWhereAdded)
		isWhereAdded = true
		queryString += " maxExpiryTimestamp <= ?"
		filterArgs = append(filterArgs, *filter.MaxExpiryTimestamp)
	}

	if filter.IsActive != nil {
		queryString = extendQueryFilter(queryString, isWhereAdded)
		isWhereAdded = true
		queryString += " isActive = ?"
		filterArgs = append(filterArgs, *filter.IsActive)
	}

	return queryString, filterArgs
}

func createSetString(data DbUpdateSchema) (string, []any) {
	var result string = " SET"
	var filterArgs []any
	var isFirst = true

	if data.Name != nil {
		if !isFirst {
			result += ","
		}
		result += " name = ?"
		filterArgs = append(filterArgs, *data.Name)
		isFirst = false
	}
	if data.LastAccessedTimestamp != nil {
		if !isFirst {
			result += ","
		}
		result += " lastAccessedTimestamp = ?"
		filterArgs = append(filterArgs, *data.LastAccessedTimestamp)
		isFirst = false
	}
	if data.ExpiryTimestamp != nil {
		if !isFirst {
			result += ","
		}
		result += " expiryTimestamp = ?"
		filterArgs = append(filterArgs, *data.ExpiryTimestamp)
		isFirst = false
	}
	if data.IsActive != nil {
		if !isFirst {
			result += ","
		}
		result += " isActive = ?"
		filterArgs = append(filterArgs, *data.IsActive)
		isFirst = false
	}

	return result, filterArgs
}

type DB struct {
	pool *sql.DB
}

func (db *DB) Connect(path string) (err error) {
	db.pool, err = sql.Open("sqlite3", path)
	if err != nil {
		return err
	}

	// Create a table
	tableStmt := fmt.Sprintf("CREATE TABLE IF NOT EXISTS %s (hash BLOB(32) NOT NULL PRIMARY KEY, name TEXT NOT NULL, size INT UNSIGNED, createdTimestamp INT UNSIGNED, lastAccessedTimestamp INT UNSIGNED, expiryTimestamp INT UNSIGNED, isActive BOOL)", TABLE_NAME)
	_, err = db.pool.Exec(tableStmt)
	if err != nil {
		return err
	}

	return nil
}

func (db *DB) Disconnect() (err error) {
	if db.pool != nil {
		err = db.pool.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

func (db *DB) Query(filter DbFilter) (queriedData []DbSchema, err error) {
	queryString := fmt.Sprintf("SELECT * FROM %s", TABLE_NAME)
	queryExt, filterArgs := createWhereString(filter)

	rows, err := db.pool.Query(queryString+queryExt, filterArgs...)
	if err != nil {
		return
	}

	for rows.Next() {
		var data DbSchema = DbSchema{}
		err = rows.Scan(
			&data.Hash,
			&data.Name,
			&data.Size,
			&data.CreatedTimestamp,
			&data.LastAccessedTimestamp,
			&data.ExpiryTimestamp,
			&data.IsActive,
		)
		if err != nil {
			return
		}
		queriedData = append(queriedData, data)
	}
	return
}

func (db *DB) Insert(data DbSchema) (err error) {
	queryString := fmt.Sprintf("INSERT INTO %s(hash, name, size, createdTimestamp, lastAccessedTimestamp, expiryTimestamp, isActive) values(?, ?, ?, ?, ?, ?, ?)", TABLE_NAME)

	tx, err := db.pool.Begin()
	if err != nil {
		return
	}
	_, err = tx.Exec(
		queryString,
		data.Hash,
		data.Name,
		data.Size,
		data.CreatedTimestamp,
		data.LastAccessedTimestamp,
		data.ExpiryTimestamp,
		data.IsActive,
	)
	if err != nil {
		tx.Rollback()
	} else {
		err = tx.Commit()
	}
	return
}

func (db *DB) Delete(filter DbFilter) (err error) {
	queryString := fmt.Sprintf("DELETE FROM %s", TABLE_NAME)
	queryExt, filterArgs := createWhereString(filter)

	tx, err := db.pool.Begin()
	if err != nil {
		return
	}
	_, err = tx.Exec(queryString+queryExt, filterArgs...)
	if err != nil {
		tx.Rollback()
	} else {
		err = tx.Commit()
	}
	return
}

func (db *DB) Update(data DbUpdateSchema, filter DbFilter) (err error) {
	updateString := fmt.Sprintf("UPDATE %s", TABLE_NAME)
	setString, setArgs := createSetString(data)
	queryExt, filterArgs := createWhereString(filter)

	if len(setArgs) == 0 {
		return
	}

	updateArgs := append(setArgs, filterArgs...)

	tx, err := db.pool.Begin()
	if err != nil {
		return
	}
	_, err = tx.Exec(
		updateString+setString+queryExt,
		updateArgs...,
	)
	if err != nil {
		tx.Rollback()
	} else {
		err = tx.Commit()
	}
	return
}

func GetDB(path string) (db DB, err error) {
	err = db.Connect(path)
	return db, err
}
