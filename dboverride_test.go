package gocommerce

import (
	"context"
	"database/sql"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newMockDB(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { db.Close() }) //nolint:errcheck
	return db, mock
}

func assertOpen(t *testing.T, db *sql.DB) {
	t.Helper()
	assert.NoError(t, db.Ping(), "lookup must not close a database handle it did not open")
}

func TestWithDBMagento2BaseURLs(t *testing.T) {
	db, mock := newMockDB(t)
	mock.ExpectQuery(regexp.QuoteMeta(`select distinct value from pfx_core_config_data where path like 'web/%secure/base_url'`)).
		WillReturnRows(sqlmock.NewRows([]string{"value"}).
			AddRow("https://shop.example/").
			AddRow("{{unsecure_base_url}}"))

	ctx := WithDB(context.Background(), db, "pfx_")
	urls, err := m2store.BaseURLs(ctx, fixtureBase+"magento2_getenv")
	require.NoError(t, err)
	assert.Equal(t, []string{"https://shop.example/"}, urls)
	assert.NoError(t, mock.ExpectationsWereMet())
	assertOpen(t, db)
}

func TestWithDBMagento1BaseURLs(t *testing.T) {
	db, mock := newMockDB(t)
	mock.ExpectQuery(regexp.QuoteMeta(`select distinct value from core_config_data where path like 'web/%secure/base_url'`)).
		WillReturnRows(sqlmock.NewRows([]string{"value"}).AddRow("https://m1.example/"))

	ctx := WithDB(context.Background(), db, "")
	urls, err := m1store.BaseURLs(ctx, fixtureBase+"magento1")
	require.NoError(t, err)
	assert.Equal(t, []string{"https://m1.example/"}, urls)
	assert.NoError(t, mock.ExpectationsWereMet())
	assertOpen(t, db)
}

func TestWithDBWooCommerceBaseURLs(t *testing.T) {
	db, mock := newMockDB(t)
	mock.ExpectQuery(regexp.QuoteMeta(`select option_value from pfx_options where option_name = 'home'`)).
		WillReturnRows(sqlmock.NewRows([]string{"option_value"}).AddRow("https://wp.example"))

	ctx := WithDB(context.Background(), db, "pfx_")
	urls, err := (&WooCommerce{}).BaseURLs(ctx, fixtureBase+"wordpress")
	require.NoError(t, err)
	assert.Equal(t, []string{"https://wp.example"}, urls)
	assert.NoError(t, mock.ExpectationsWereMet())
	assertOpen(t, db)
}

func TestWithDBPrestashop(t *testing.T) {
	db, mock := newMockDB(t)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT DISTINCT domain_ssl FROM pfx_shop_url`)).
		WillReturnRows(sqlmock.NewRows([]string{"domain_ssl"}).AddRow("ps.example"))
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT value FROM pfx_configuration WHERE name = 'PS_VERSION_DB'`)).
		WillReturnRows(sqlmock.NewRows([]string{"value"}).AddRow("8.1.2"))

	ctx := WithDB(context.Background(), db, "pfx_")
	ps := &Prestashop7{}
	urls, err := ps.BaseURLs(ctx, fixtureBase+"prestashop7")
	require.NoError(t, err)
	assert.Equal(t, []string{"https://ps.example/"}, urls)

	version, err := ps.Version(ctx, fixtureBase+"prestashop7")
	require.NoError(t, err)
	assert.Equal(t, "8.1.2", version)
	assert.NoError(t, mock.ExpectationsWereMet())
	assertOpen(t, db)
}

func TestWithDBShopware6BaseURLs(t *testing.T) {
	db, mock := newMockDB(t)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT url FROM sales_channel_domain WHERE url NOT LIKE '%headless%'`)).
		WillReturnRows(sqlmock.NewRows([]string{"url"}).AddRow("https://sw.example"))

	ctx := WithDB(context.Background(), db, "")
	urls, err := (&Shopware6{}).BaseURLs(ctx, fixtureBase+"shopware6")
	require.NoError(t, err)
	assert.Equal(t, []string{"https://sw.example"}, urls)
	assert.NoError(t, mock.ExpectationsWereMet())
	assertOpen(t, db)
}

func TestWithDBInvalidPrefix(t *testing.T) {
	db, _ := newMockDB(t)
	ctx := WithDB(context.Background(), db, "x; drop table y")
	_, err := (&WooCommerce{}).BaseURLs(ctx, fixtureBase+"wordpress")
	assert.ErrorContains(t, err, "invalid database prefix")
}

func TestWithDBNilKeepsContext(t *testing.T) {
	ctx := context.Background()
	assert.Equal(t, ctx, WithDB(ctx, nil, "pfx_"))
}
