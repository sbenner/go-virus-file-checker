package checker

import (
	"bytes"
	"encoding/json"
	"file-checker-go/src/config"
	"file-checker-go/src/db"
	"file-checker-go/src/http"
	"file-checker-go/src/opswat"
	_ "file-checker-go/src/test"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
)

type FileChecker struct {
	dbHandler *db_handler.DbHandler
	cfg       *config.Config
}

func NewFileChecker(dbHandler *db_handler.DbHandler, cfg *config.Config) *FileChecker {
	return &FileChecker{dbHandler: dbHandler, cfg: cfg}
}
func (fc *FileChecker) ReturnFileInfo(w http.ResponseWriter, r *http.Request) {
	out := fc.dbHandler.GetJsonById(r.PathValue("id"))
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(out))
}

// getAlbums responds with the list of all albums as JSON.

func (fc *FileChecker) doVirusFileCheck(w http.ResponseWriter, contents []byte, name string, uuid string, user string) {
	c := http.Client{Timeout: time.Duration(10000) * time.Second}
	info := &opswat.FileCheckInfo{}
	info.Uuid = uuid
	info.FileName = name
	info.UserID = user
	info.Date = time.Now()
	info.Scan_result = "{}"
	fc.dbHandler.InsertFileInfoData(info)

	req, err := http_utils.UploadRequest(fc.cfg.Opswat_url, contents)

	if err != nil {
		log.Fatal(err)
	}

	if req != nil {
		req.Header.Add("apikey", fc.cfg.Opswat_api_key)
		req.Header.Add("content-type", "application/octet-stream")
		resp, err := c.Do(req)
		if err != nil {
			log.Fatal(err)
		}
		defer resp.Body.Close()
		data, _ := ioutil.ReadAll(resp.Body)
		s := new(opswat.ScanProgress)
		err = json.Unmarshal(data, &s)
		if err != nil {
			return
		}

		info.OpswatFileId = s.DataId
		info.Scan_result = string(data)
		fc.dbHandler.UpdateFileInfoTable(info)
		log.Printf("uuid: %s , opswat dataid: %s ", uuid, s.DataId)

		req, e := http_utils.GetRequest(fc.cfg.Opswat_url + s.DataId)
		if e != nil {
			log.Fatal(e)
		}
		req.Header.Add("apikey", fc.cfg.Opswat_api_key)

		for {

			resp, err := c.Do(req)

			defer resp.Body.Close()
			data, _ := ioutil.ReadAll(resp.Body)

			f := new(opswat.ScanResult)
			json.Unmarshal(data, &f)

			if err != nil {
				log.Fatal(err)
				break
			}

			if f.ProcessInfo.ProgressPercentage == 100 {
				fc.formatStatus(f, info, data)
				log.Printf("uuid: %s , result: %s \n", uuid, f.ThreatName)
				break
			}
			fc.formatStatus(f, info, data)

			time.Sleep(time.Duration(1000) * time.Millisecond)
		}
	}

}

func (fc *FileChecker) formatStatus(f *opswat.ScanResult, info *opswat.FileCheckInfo, data []byte) {
	var prettyJSON bytes.Buffer
	err := json.Indent(&prettyJSON, data, "", "    ")
	if err != nil {
		log.Fatal("Error indenting JSON:", err)
		return
	}
	info.Uuid = info.Uuid
	info.FileName = info.FileName
	info.Date = info.Date
	info.Md5 = f.FileInfo.Md5
	info.Is_blocked = f.ProcessInfo.Result == "Blocked"
	info.Result = f.ThreatName
	info.Scan_result = string(prettyJSON.Bytes())
	fc.dbHandler.UpdateFileInfoTable(info)
	log.Printf("uuid: %s , progress: %d \n", info.Uuid, f.ProcessInfo.ProgressPercentage)

}

func (fc *FileChecker) FileUploadHandler(w http.ResponseWriter, r *http.Request) {
	// Limit file size to 10MB. This line saves you from those accidental 100MB uploads!
	uuID := uuid.NewString()
	data := make(map[string]string)
	data["requestId"] = uuID
	out, err := json.Marshal(data)
	if err != nil {
		panic(err)
	}
	_, err = fmt.Fprintf(w, "%s", out)
	if err != nil {
		log.Fatal(err)
		return
	}

	go func() {
		r.ParseMultipartForm(10 << 20)
		user := r.FormValue("user")
		// Retrieve the file from form data
		newfile, handler, err := r.FormFile("myFile")
		if err != nil {
			http.Error(w, "Error retrieving the file", http.StatusBadRequest)
			return
		}

		defer newfile.Close()
		body := new(bytes.Buffer)
		body.ReadFrom(newfile)

		fc.doVirusFileCheck(w, body.Bytes(), handler.Filename, uuID, user)
	}()
}
