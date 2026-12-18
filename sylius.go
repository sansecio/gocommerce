package gocommerce

import (
	"context"
	"path/filepath"
	"regexp"
)

type Sylius struct {
	basePlatform
}

// anchored so it matches sylius/sylius but not sylius/sylius-rector et al.
var syliusComposerRgx = regexp.MustCompile(`^sylius/sylius$`)

func (s *Sylius) ParseConfig(cfgPath string) (*StoreConfig, error) {
	return symfonyParseConfig(cfgPath)
}

func (s *Sylius) BaseURLs(ctx context.Context, docroot string) ([]string, error) {
	// sylius_channel stores bare hostnames, not full URLs
	hosts, err := symfonyColumnURLs(ctx, func() (*StoreConfig, error) {
		return s.ParseConfig(filepath.Join(docroot, s.ConfigPath()))
	},
		`SELECT hostname FROM sylius_channel WHERE enabled = 1 AND hostname IS NOT NULL`)
	if err != nil {
		return nil, err
	}

	for i, h := range hosts {
		hosts[i] = "https://" + h + "/"
	}
	return hosts, nil
}

func (s *Sylius) Version(_ context.Context, docroot string) (string, error) {
	return getVersionFromComposer(docroot, syliusComposerRgx)
}
