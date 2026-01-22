package db

import (
	"context"
	"database/sql"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/hints"
)

type DBX struct {
	Client *gorm.DB
}

var Orm DBX // 全局数据库客户端(扩展),可直接使用

// 新起一个查询
func Query(ctx *gin.Context, comment ...string) *DBX {
	// newOrm := Orm
	newOrm := DBX{}
	query := Orm.Client.WithContext(ctx)
	if len(comment) > 0 {
		query = query.Clauses(hints.New(comment[0]))
	}
	newOrm.Client = query
	return &newOrm
}

// 初始化(会取消上次的查询条件)
func (d *DBX) newClient(client *gorm.DB) *DBX {
	d.Client = client
	return d
}

// 初始化(会取消上次的查询条件)
func (d *DBX) Query() *DBX {
	d.Client = d.Client.Session(&gorm.Session{NewDB: true})
	return d
}

func (d *DBX) RawIf(condition bool, query string, args ...interface{}) *DBX {
	if condition {
		d.Client = d.Client.Raw(query, args...)
	}
	return d
}

func (d *DBX) Where(query interface{}, args ...interface{}) *DBX {
	d.Client = d.Client.Where(query, args...)
	return d
}

func (d *DBX) WhereIf(condition bool, query interface{}, args ...interface{}) *DBX {
	if condition {
		d.Client = d.Client.Where(query, args...)
	}
	return d
}

func (d *DBX) Scopes(funcs ...func(*gorm.DB) *gorm.DB) *DBX {
	d.Client = d.Client.Scopes(funcs...)
	return d
}
func (d *DBX) ScopesIf(condition bool, funcs ...func(*gorm.DB) *gorm.DB) *DBX {
	if condition {
		d.Client = d.Client.Scopes(funcs...)
	}
	return d
}

func (d *DBX) Preload(query string, args ...interface{}) *DBX {
	d.Client = d.Client.Preload(query, args...)
	return d
}
func (d *DBX) PreloadIf(condition bool, query string, args ...interface{}) *DBX {
	if condition {
		d.Client = d.Client.Preload(query, args...)
	}
	return d
}

func (d *DBX) Assign(attrs ...interface{}) *DBX {
	d.Client = d.Client.Assign(attrs...)
	return d
}

func (d *DBX) Group(name string) *DBX {
	d.Client = d.Client.Group(name)
	return d
}
func (d *DBX) GroupIf(condition bool, name string) *DBX {
	if condition {
		d.Client = d.Client.Group(name)
	}
	return d
}

func (d *DBX) Having(query interface{}, args ...interface{}) *DBX {
	d.Client = d.Client.Having(query, args)
	return d
}

func (d *DBX) HavingIf(condition bool, query interface{}, args ...interface{}) *DBX {
	if condition {
		d.Client = d.Client.Having(query, args)
	}
	return d
}

func (d *DBX) Limit(limit int) *DBX {
	d.Client = d.Client.Limit(limit)
	return d
}

func (d *DBX) LimitIf(condition bool, limit int) *DBX {
	if condition {
		d.Client = d.Client.Limit(limit)
	}
	return d
}

func (d *DBX) Offset(offset int) *DBX {
	d.Client = d.Client.Offset(offset)
	return d
}

func (d *DBX) OffsetIf(condition bool, offset int) *DBX {
	if condition {
		d.Client = d.Client.Offset(offset)
	}
	return d
}

func (d *DBX) Order(value interface{}) *DBX {
	d.Client = d.Client.Order(value)
	return d
}

func (d *DBX) OrderIf(condition bool, value interface{}) *DBX {
	if condition {
		d.Client = d.Client.Order(value)
	}
	return d
}

func (d *DBX) Attrs(attrs ...interface{}) *DBX {
	d.Client = d.Client.Attrs(attrs...)
	return d
}

func (d *DBX) AttrsIf(condition bool, attrs ...interface{}) *DBX {
	if condition {
		d.Client = d.Client.Attrs(attrs...)
	}
	return d
}

func (d *DBX) Unscoped() *DBX {
	d.Client = d.Client.Unscoped()
	return d
}
func (d *DBX) UnscopedIf(condition bool) *DBX {
	if condition {
		d.Client = d.Client.Unscoped()
	}
	return d
}

func (d *DBX) Or(query interface{}, args ...interface{}) *DBX {
	d.Client = d.Client.Or(query, args...)
	return d
}

func (d *DBX) OrIf(condition bool, query interface{}, args ...interface{}) *DBX {
	if condition {
		d.Client = d.Client.Or(query, args...)
	}
	return d
}

func (d *DBX) Select(query interface{}, args ...interface{}) *DBX {
	d.Client = d.Client.Select(query, args...)
	return d
}

func (d *DBX) SelectIf(condition bool, query interface{}, args ...interface{}) *DBX {
	if condition {
		d.Client = d.Client.Select(query, args...)
	}
	return d
}

func (d *DBX) Clauses(conds ...clause.Expression) *DBX {
	d.Client = d.Client.Clauses(conds...)
	return d
}

func (d *DBX) ClausesIf(condition bool, conds ...clause.Expression) *DBX {
	if condition {
		d.Client = d.Client.Clauses(conds...)
	}
	return d
}

func (d *DBX) Joins(query string, args ...interface{}) *DBX {
	d.Client = d.Client.Joins(query, args...)
	return d
}

func (d *DBX) JoinsIf(condition bool, query string, args ...interface{}) *DBX {
	if condition {
		d.Client = d.Client.Joins(query, args...)
	}
	return d
}

func (d *DBX) Distinct(args ...interface{}) *DBX {
	d.Client = d.Client.Distinct(args...)
	return d
}
func (d *DBX) DistinctIf(condition bool, args ...interface{}) *DBX {
	if condition {
		d.Client = d.Client.Distinct(args...)
	}
	return d
}

func (d *DBX) Omit(columns ...string) *DBX {
	d.Client = d.Client.Omit(columns...)
	return d
}

func (d *DBX) WithContext(ctx context.Context) *DBX {
	d.Client = d.Client.WithContext(ctx)
	return d
}

func (d *DBX) WithContextIf(condition bool, ctx context.Context) *DBX {
	if condition {
		d.Client = d.Client.WithContext(ctx)
	}
	return d
}
func (d *DBX) Table(name string, args ...interface{}) *DBX {
	d.Client = d.Client.Table(name, args...)
	return d
}

func (d *DBX) Model(value interface{}) *DBX {
	d.Client = d.Client.Model(value)
	return d
}

func (d *DBX) Session(config *gorm.Session) *DBX {
	d.Client = d.Client.Session(config)
	return d
}
func (d *DBX) SessionIf(condition bool, config *gorm.Session) *DBX {
	if condition {
		d.Client = d.Client.Session(config)
	}
	return d
}

// ===================================================返回原gorm的方法
func (d *DBX) FirstOrCreate(dest interface{}, conds ...interface{}) *gorm.DB {
	return d.Client.FirstOrCreate(dest, conds...)
}

func (d *DBX) Scan(dest interface{}) *gorm.DB {

	return d.Client.Scan(dest)
}

func (d *DBX) Take(dest interface{}, conds ...interface{}) *gorm.DB {
	return d.Client.Take(dest, conds...)
}

func (d *DBX) FindInBatches(dest interface{}, batchSize int, fc func(tx *gorm.DB, batch int) error) *gorm.DB {
	return d.Client.FindInBatches(dest, batchSize, fc)
}

func (d *DBX) Find(dest interface{}, conds ...interface{}) *gorm.DB {
	return d.Client.Find(dest, conds...)
}

func (d *DBX) First(dest interface{}, conds ...interface{}) *gorm.DB {
	return d.Client.First(dest, conds...)
}

func (d *DBX) Raw(sql string, values ...interface{}) *gorm.DB {
	return d.Client.Raw(sql, values...)
}

func (d *DBX) Exec(sql string, values ...interface{}) *gorm.DB {
	return d.Client.Exec(sql, values...)
}

func (d *DBX) Create(value interface{}) *gorm.DB {
	return d.Client.Create(value)
}

func (d *DBX) Delete(value interface{}, conds ...interface{}) *gorm.DB {
	return d.Client.Delete(value, conds...)
}

func (d *DBX) Update(column string, value interface{}) *gorm.DB {
	return d.Client.Update(column, value)
}

func (d *DBX) Updates(values interface{}) *gorm.DB {
	return d.Client.Updates(values)
}

func (d *DBX) UpdateColumn(column string, value interface{}) *gorm.DB {
	return d.Client.UpdateColumn(column, value)
}

func (d *DBX) UpdateColumns(values interface{}) *gorm.DB {
	return d.Client.UpdateColumns(values)
}

func (d *DBX) Save(value interface{}) *gorm.DB {
	return d.Client.Save(value)
}

func (d *DBX) Pluck(column string, dest interface{}) *gorm.DB {
	return d.Client.Pluck(column, dest)
}

func (d *DBX) Count(count *int64) *gorm.DB {
	return d.Client.Count(count)
}
func (d *DBX) Transaction(fc func(tx *gorm.DB) error, opts ...*sql.TxOptions) (err error) {
	return d.Client.Transaction(fc, opts...)
}

func (d *DBX) PluckIf(condition bool, column string, dest interface{}) *gorm.DB {
	if condition {
		d.Client = d.Client.Pluck(column, dest)
	}
	return d.Client
}
