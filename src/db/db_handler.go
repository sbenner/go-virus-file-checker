package db_handler

import (
	"database/sql"
	"file-checker-go/src/config"
	"file-checker-go/src/opswat"
	"fmt"

	_ "github.com/lib/pq"
)

type DbHandler struct {
	db *sql.DB
}

func NewDbHandler(cfg *config.Config) *DbHandler {
	return &DbHandler{
		db: GetConnectionString(cfg),
	}
}

func GetConnectionString(cfg *config.Config) *sql.DB {
	psqlInfo := fmt.Sprintf("host=%s port=%d user=%s "+
		"password=%s dbname=%s sslmode=disable connect_timeout=3",
		cfg.Db_host, cfg.Db_port, cfg.Db_user, cfg.Db_password, cfg.Db_dbname)
	db, err := sql.Open("postgres", psqlInfo)
	if err != nil {
		panic(err)
	}
	//	defer db.Close()
	db.SetMaxIdleConns(10)
	db.SetMaxOpenConns(30)
	return db
}

func (handler *DbHandler) GetJsonById(id string) string {
	stmt := `select scan_result
	from filecheckinfo where uuid=$1 `

	row, err := handler.db.Query(stmt, id)
	if err != nil {
		panic(err)
	}
	var s sql.NullString
	for row.Next() {
		row.Scan(&s.String)
	}
	return s.String
}
func (handler *DbHandler) UpdateFileInfoTable(info *opswat.FileCheckInfo) sql.Result {
	stmt := `UPDATE filecheckinfo SET
            user_id = $2,
            md5 = $3,
            opswat_file_id = $4,
            file_name = $5,
            dt_ = $6,
            result =$7,
            is_blocked =$8,
            scan_result = ($9::text)::jsonb
        WHERE uuid = $1`

	row, err := handler.db.Exec(stmt, info.Uuid, info.UserID, info.OpswatFileId, info.Md5, info.FileName, info.Date, info.Result, info.Is_blocked, info.Scan_result)
	if err != nil {
		panic(err)
	}
	return row
}

func (handler *DbHandler) InsertFileInfoData(info *opswat.FileCheckInfo) {
	sqlStatement := `
			INSERT INTO filecheckinfo (uuid, 
			                           user_id, 
			                           md5,
			                           opswat_file_id,
			                           file_name ,
			                           dt_ ,
			                           result ,
			                           is_blocked ,
			                           scan_result )
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, ($9::text)::jsonb)`

	_, err := handler.db.Exec(sqlStatement, info.Uuid, info.UserID, info.Md5, info.FileName, info.FileName, info.Date, info.Result, info.Is_blocked, info.Scan_result)
	if err != nil {
		panic(err)
	}

}
