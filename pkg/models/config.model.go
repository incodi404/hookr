package models

import "time"

type ServerConfig struct {
	Addr           string
	ReadTimeout    time.Duration
	WriteTimeout   time.Duration
	MaxHeaderBytes int
}

type RdbConfig struct {
	Host     string
	Port     string
	Password string
	Db       int
}

type DBConfig struct {
	Host     string
	Port     int
	DbName   string
	User     string
	Password string
}

type NJConfig struct {
	Host     string
	Port     string
	Username string
	Password string
}
