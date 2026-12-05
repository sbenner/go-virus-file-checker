package main

import (
	"file-checker-go/src/checker"
	"file-checker-go/src/config"
	"file-checker-go/src/db"
	_ "file-checker-go/src/opswat"
	"file-checker-go/src/test"
	_ "file-checker-go/src/test"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	//"os"
	//
	////"github.com/gorilla/handlers"
	//
	//"github.com/gorilla/handlers"

	"github.com/gorilla/handlers"
)

func main() {
	const defaultConfigPath = "/conf/app.properties"
	var configPath string
	flag.StringVar(&configPath, "config", defaultConfigPath, "Path to the configuration file")
	flag.StringVar(&configPath, "c", defaultConfigPath, "Path to the configuration file (short form)")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "Usage: %s [config-file | --config path | -c path]\n", os.Args[0])
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NFlag()+flag.NArg() > 1 {
		flag.Usage()
		os.Exit(2)
	}
	if flag.NArg() == 1 {
		configPath = flag.Arg(0)
	}
	if configPath == "" {
		fmt.Fprintln(flag.CommandLine.Output(), "Configuration file path must not be empty")
		os.Exit(2)
	}

	cfg := config.NewConfig(configPath)
	dbHandler := db_handler.NewDbHandler(cfg)
	fileChecker := checker.NewFileChecker(dbHandler, cfg)
	http.HandleFunc("/albums", test.GetAlbums)
	http.HandleFunc("/file", fileChecker.FileUploadHandler)
	http.HandleFunc("/file/{id}", fileChecker.ReturnFileInfo)
	log.Fatal(http.ListenAndServe(":8080", handlers.LoggingHandler(os.Stdout, http.DefaultServeMux)))
	//log.Fatal(http.ListenAndServe(":8080", nil))
}
