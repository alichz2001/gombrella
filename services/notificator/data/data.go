package data

import (
	"context"
	"database/sql"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"

	"github.com/alichz2001/gombrella/internal/conf"
	"github.com/alichz2001/gombrella/services/notificator/data/ent"
	"github.com/go-kratos/kratos/v3/log"
	"github.com/google/wire"
	_ "github.com/lib/pq"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(NewData, NewNotificatorRepo)

// Data holds the long-lived storage clients shared by repos.
type Data struct {
	sql    *sql.DB
	db     *ent.Client
	driver string
	debug  bool
}

// DB returns an ent client bound to the outbox transaction in ctx, if any.
func (d *Data) DB(ctx context.Context) *ent.Client {
	tx, ok := outbox.TxFromContext(ctx)
	if !ok {
		return d.db
	}
	c := ent.NewClient(ent.Driver(txDriver{entsql.NewDriver(d.driver, entsql.Conn{ExecQuerier: tx})}))
	if d.debug {
		c = c.Debug()
	}
	return c
}

// txDriver runs on an outer *sql.Tx.
type txDriver struct{ *entsql.Driver }

func (d txDriver) Tx(context.Context) (dialect.Tx, error) { return dialect.NopTx(d), nil }

// SQL returns the underlying connection pool.
func (d *Data) SQL() *sql.DB { return d.sql }

// NewData opens the database client and returns it with a cleanup function.
func NewData(c *conf.Data) (*Data, func(), error) {
	dc := c.GetDatabase()
	sqlDB, err := sql.Open(dc.GetDriver(), dc.GetSource())
	if err != nil {
		return nil, nil, err
	}
	db := ent.NewClient(ent.Driver(entsql.OpenDB(dc.GetDriver(), sqlDB)))
	if dc.GetDebug() {
		db = db.Debug()
	}
	if dc.GetAutoMigrate() {
		if err := db.Schema.Create(context.Background()); err != nil {
			db.Close()
			return nil, nil, err
		}
	}
	cleanup := func() {
		log.Info("closing the data resources")
		if err := db.Close(); err != nil {
			log.Error("failed closing the database", "err", err)
		}
	}
	return &Data{sql: sqlDB, db: db, driver: dc.GetDriver(), debug: dc.GetDebug()}, cleanup, nil
}

// outbox provides outbox transaction context.
type outbox struct {
	tx sql.Tx
}

// TxFromContext returns the outbox transaction from context.
func TxFromContext(ctx context.Context) (*outbox, bool) {
	tx, ok := ctx.Value(outboxCtxKey{}).(*outbox)
	return tx, ok
}

// Tx returns the underlying transaction.
func (o *outbox) Tx() sql.Tx { return o.tx }

type outboxCtxKey struct{}
