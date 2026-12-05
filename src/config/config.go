package config

import "github.com/magiconair/properties"

type Config struct {
	Db_host        string
	Db_port        int
	Db_user        string
	Db_password    string
	Db_dbname      string
	Opswat_api_key string
	Opswat_url     string
}

func NewConfig(path string) *Config {
	var cfg = new(Config)
	p := properties.MustLoadFile(path, properties.UTF8)
	cfg.Db_host = p.MustGet("db_host")
	cfg.Db_port = p.MustGetInt("db_port")
	cfg.Db_user = p.MustGet("db_user")
	cfg.Db_password = p.MustGet("db_password")
	cfg.Db_dbname = p.MustGet("db_name")
	cfg.Opswat_api_key = p.MustGet("opswat_api_key")
	cfg.Opswat_url = p.MustGet("opswat_url")
	return cfg
}
