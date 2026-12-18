package gocommerce

import (
	"context"
	"path/filepath"
	"regexp"
)

type Shopware6 struct {
	basePlatform
}

var sw6ComposerRgx = regexp.MustCompile(`shopware\/core`)

func (s *Shopware6) ParseConfig(cfgPath string) (*StoreConfig, error) {
	return symfonyParseConfig(cfgPath)
}

func (s *Shopware6) Version(_ context.Context, docroot string) (string, error) {
	return getVersionFromComposer(docroot, sw6ComposerRgx)
}

func (s *Shopware6) BaseURLs(ctx context.Context, docroot string) ([]string, error) {
	return symfonyColumnURLs(ctx, func() (*StoreConfig, error) {
		return s.ParseConfig(filepath.Join(docroot, s.ConfigPath()))
	},
		`SELECT url FROM sales_channel_domain WHERE url NOT LIKE '%headless%'`)
}
