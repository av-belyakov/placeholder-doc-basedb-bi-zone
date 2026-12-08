package databasestorageapi_test

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"testing"

	"github.com/joho/godotenv"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"

	"github.com/av-belyakov/placeholder_doc-basedb_bi.zone/constants"
	"github.com/av-belyakov/placeholder_doc-basedb_bi.zone/interfaces"
	"github.com/av-belyakov/placeholder_doc-basedb_bi.zone/internal/confighandler"
	"github.com/av-belyakov/placeholder_doc-basedb_bi.zone/internal/databasestorageapi"
	"github.com/av-belyakov/placeholder_doc-basedb_bi.zone/test/helpers"
)

func TestGetIndexSettings(t *testing.T) {
	os.Setenv("GO_PHDOCBASEDBBZ_MAIN", "test")

	//загружаем ключи и пароли
	if err := godotenv.Load("../../.env"); err != nil {
		t.Log(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, os.Kill, syscall.SIGINT)

	go func() {
		<-ctx.Done()

		fmt.Println("placeholder_doc-basedb-bi-zone module is Stop")

		stop()
	}()

	logging := helpers.NewLogging()

	// метрики prometheus для теста что бы удовлетворить зависимость
	promReg := prometheus.NewRegistry()
	myTestMetric := prometheus.NewCounter(prometheus.CounterOpts{
		Name: "my_test_total",
		Help: "Test counter",
	})
	promReg.MustRegister(myTestMetric)

	go func(ctx context.Context, l interfaces.Logger) {
		for {
			select {
			case <-ctx.Done():
				return

			case msg := <-l.GetChan():
				if msg.GetType() == "error" {
					log.Fatal(msg.GetMessage())

					return
				}

				fmt.Println("LOG:", msg)

			}
		}
	}(ctx, logging)

	if err := godotenv.Load("../../.env"); err != nil {
		log.Fatalln(err)
	}

	cfg, err := confighandler.New(constants.Root_Dir)
	if err != nil {
		log.Fatalln(err)
	}

	api, err := databasestorageapi.New(
		logging,
		databasestorageapi.WithHost(cfg.GetStorageDB().Host),
		databasestorageapi.WithPort(cfg.GetStorageDB().Port),
		databasestorageapi.WithNameDB(cfg.GetStorageDB().NameDB),
		databasestorageapi.WithUser(cfg.GetStorageDB().User),
		databasestorageapi.WithPasswd(cfg.GetStorageDB().Passwd),
		databasestorageapi.WithStorage(cfg.GetStorageDB().Storage),
		databasestorageapi.WithMaxGetDocumentSize(15))
	if err != nil {
		log.Fatalln(err)
	}
	if err := api.Start(ctx, promReg); err != nil {
		log.Fatalln(err)
	}

	indexes := make([]string, 0)

	t.Run("Получить список индексов", func(t *testing.T) {
		indexes, err = api.GetExistingIndexes(ctx, cfg.GetStorageDB().Storage["incidents"])
		assert.NoError(t, err)
		assert.NotEmpty(t, indexes)

	})
	t.Run("Получить настройки по одному из найденных индексов", func(t *testing.T) {
		indexSettings, err := api.GetIndexSetting(ctx, indexes[0])
		assert.NoError(t, err)
		assert.NotEmpty(t, len(indexSettings))

		fmt.Printf("Found result:'%+v'\n", indexSettings[indexes[0]].Settings.Index.Mapping.TotalFields.Limit)
		limit, err := strconv.Atoi(indexSettings[indexes[0]].Settings.Index.Mapping.TotalFields.Limit)
		assert.NoError(t, err)

		assert.GreaterOrEqual(t, limit, 2000)

		// Проверяем результат, используя testutil
		// testutil.ToFloat64 собирает данные именно из переданного коллектора
		//if val := testutil.ToFloat64(myTestMetric); val != 1 {
		//	t.Errorf("expected 1, got %f", val)
		//}
	})

	t.Cleanup(func() {
		os.Unsetenv("GO_PHDOCBASEDBBZ_MAIN")
		os.Unsetenv("GO_PHDOCBASEDBBZ_DBWLOGPASSWD")
		os.Unsetenv("GO_PHDOCBASEDBBZ_DBSTORAGEPASSWD")
	})
}
