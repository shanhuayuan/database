package database

import (
	"fmt"
)

type StoreConfig struct {
	Host     string
	User     string
	Password string
	Port     string
	Database string
}

func (c *StoreConfig) ToDsn() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local", c.User, c.Password, c.Host, c.Port, c.Database)
}

type Store interface {
	CreateTable(table any) error
	DropTable(string) error
	ListTables() ([]string, error)
	HasTable(string) bool
	CreateEntry(entry any) error
	DeleteEntry(entry any) error
	TakeEntry(entry any) error
	FindEntry(query any, result any) error
	IsEntryExist(entry any) (bool, error)
	Paginate(entry any, result any, option PageOption) (*PageData, error)
}
