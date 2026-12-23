package helpers

import (
	"context"
	"fmt"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/av-belyakov/placeholder_doc-basedb_bi.zone/interfaces"
	"github.com/av-belyakov/placeholder_doc-basedb_bi.zone/internal/databasestorageapi"
)

func DataBaseConnectionInitialization(
	ctx context.Context,
	logging interfaces.Logger,
	reg *prometheus.Registry,
	opts ...databasestorageapi.DatabaseStorageOptions,
) (*databasestorageapi.DatabaseStorage, error) {
	var (
		apiDBS *databasestorageapi.DatabaseStorage
		err    error
	)

	apiDBS, err = databasestorageapi.New(logging, opts...)
	if err != nil {
		return apiDBS, err
	}

	if err := apiDBS.Start(ctx, reg); err != nil {
		return apiDBS, err
	}

	go func(ctx context.Context, ch <-chan databasestorageapi.SettingsChanOutput) {
		for {
			select {
			case <-ctx.Done():
				return

			case msg := <-ch:
				fmt.Println("Chan output message:")
				fmt.Printf("ID:'%s'\nUUID:'%s'\nCommand:'%s'\n", msg.Id, msg.UUID, msg.Command)
				fmt.Printf("Data:'%s'\n", string(msg.Data))

			}
		}
	}(ctx, apiDBS.GetChannelFromModule())

	return apiDBS, err
}
