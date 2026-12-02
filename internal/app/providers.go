package app

import (
	"aidomainminer/internal/ai"
	"aidomainminer/internal/checker"
	"aidomainminer/internal/config"
	"aidomainminer/internal/credentials"
	"aidomainminer/internal/miner"
)

func (c *Controller) buildProviders() (*miner.Providers, error) {
	settings := c.Config.Get()
	key, err := c.Creds.Get(credentials.KeyAIAPI)
	if err != nil {
		return nil, err
	}
	var client *ai.Client
	if key != "" {
		client = ai.NewClient(settings.AI, key)
	}
	if settings.Aliyun.Provider == config.ProviderMock {
		return &miner.Providers{AI: client, Checker: checker.NewMock()}, nil
	}
	secret, err := c.Creds.Get(credentials.KeyAliyunSecret)
	if err != nil {
		if client != nil {
			client.Close()
		}
		return nil, err
	}
	ali, err := checker.NewAliyun(settings.Aliyun, secret)
	if err != nil {
		if client != nil {
			client.Close()
		}
		return nil, err
	}
	return &miner.Providers{AI: client, Checker: ali}, nil
}

func (c *Controller) credentialsState() (aiSet, aliyunSet bool) {
	key, _ := c.Creds.Get(credentials.KeyAIAPI)
	secret, _ := c.Creds.Get(credentials.KeyAliyunSecret)
	return key != "", secret != ""
}
