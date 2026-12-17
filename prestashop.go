package gocommerce

import (
	"context"
	"errors"
	"time"
)

func prestashopBaseURLs(ctx context.Context, parse func() (*StoreConfig, error)) ([]string, error) {
	db, prefix, release, err := openStoreDB(ctx, parse)
	if err != nil {
		return nil, err
	}
	defer release()

	rows, err := db.Query(`SELECT DISTINCT domain_ssl FROM ` + prefix + `shop_url`)
	if err != nil {
		return nil, err
	}
	defer rows.Close() //nolint:errcheck

	urls := []string{}
	for rows.Next() {
		var url string
		if err := rows.Scan(&url); err == nil {
			urls = append(urls, "https://"+url+"/")
		}
	}

	if len(urls) > 0 {
		return urls, nil
	}

	return nil, errors.New("base url(s) not found in database")
}

func prestashopVersion(ctx context.Context, parse func() (*StoreConfig, error)) (string, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	db, prefix, release, err := openStoreDB(ctx, parse)
	if err != nil {
		return "", err
	}
	defer release()

	var version string
	err = db.QueryRow(`SELECT value FROM ` + prefix + `configuration WHERE name = 'PS_VERSION_DB'`).Scan(&version)
	if err != nil {
		return "", err
	}

	return version, nil
}
