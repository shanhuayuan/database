package database

import (
	"errors"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type GormStore struct {
	Client *gorm.DB
}

func NewGormStore(config *StoreConfig) (*GormStore, error) {
	dsn := config.ToDsn()
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})

	if err != nil {
		return nil, err
	}

	return &GormStore{Client: db}, nil
}

func (g *GormStore) CreateTable(table any) error {
	return g.Client.AutoMigrate(table)
}

func (g *GormStore) ListTables() ([]string, error) {
	return g.Client.Migrator().GetTables()
}

func (g *GormStore) DropTable(tableName string) error {
	return g.Client.Migrator().DropTable(tableName)
}

func (g *GormStore) HasTable(tableName string) bool {
	return g.Client.Migrator().HasTable(tableName)
}

func (g *GormStore) CreateEntry(entry any) error {
	return g.Client.Create(entry).Error
}

func (g *GormStore) DeleteEntry(entry any) error {
	return g.Client.Where(entry).Delete(entry).Error
}

func (g *GormStore) TakeEntry(entry any) error {
	return g.Client.Take(entry).Error
}

func (g *GormStore) FindEntry(query any, result any) error {
	return g.Client.Where(query).Find(result).Error
}

func (g *GormStore) IsEntryExist(entry any) (bool, error) {
	if err := g.Client.Take(entry).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil
		}

		return false, err
	}

	return true, nil
}

func (g *GormStore) Paginate(query any, result any, option PageOption) (*PageData, error) {
	offset := option.Offset()
	var total int64

	if err := g.Client.Model(result).Where(query).Count(&total).Offset(offset).Limit(option.Size).Find(result).Error; err != nil {
		return nil, err
	}

	totalPage := option.TotalPage(total)

	p := NewPageData(result, option.Page, total, totalPage, option.Size)

	return p, nil
}
