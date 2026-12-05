package http_utils

import (
	"bytes"
	"net/http"
)

func GetRequest(url string) (*http.Request, error) {
	return http.NewRequest("GET", url, nil)
}

func UploadRequest(uri string, fileContents []byte) (*http.Request, error) {
	body := new(bytes.Buffer)
	body.Write(fileContents)
	return http.NewRequest("POST", uri, body)
}
