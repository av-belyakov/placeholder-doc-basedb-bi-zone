package databasestorageapi_test

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"testing"

	"github.com/joho/godotenv"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/stretchr/testify/assert"

	"github.com/av-belyakov/placeholder_doc-basedb_bi.zone/interfaces"
	"github.com/av-belyakov/placeholder_doc-basedb_bi.zone/internal/databasestorageapi"
	"github.com/av-belyakov/placeholder_doc-basedb_bi.zone/test/helpers"
)

func TestGetIndexSettings(t *testing.T) {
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

	apiDBS, err := helpers.DataBaseConnectionInitialization(
		ctx,
		logging,
		promReg,
		databasestorageapi.WithHost("datahook.cloud.gcm"),
		databasestorageapi.WithPort(9200),
		databasestorageapi.WithUser("writer"),
		databasestorageapi.WithPasswd(os.Getenv("GO_PHDOCBASEDB_DBWLOGPASSWD")),
		databasestorageapi.WithStorage(map[string]string{
			"alert": "module_placeholderdb_alert",
			"case":  "module_placeholderdb_case",
		}),
	)
	assert.NoError(t, err)

	indexSettings, err := apiDBS.GetIndexSetting(ctx, "module_placeholder_new_case_2025_4")
	assert.NoError(t, err)
	assert.NotEmpty(t, len(indexSettings))

	t.Log("Indexes:")
	for k, v := range indexSettings {
		t.Logf("Index:'%s'\n\tValue:'%+v'\n", k, v)
	}

	// Проверяем результат, используя testutil
	// testutil.ToFloat64 собирает данные именно из переданного коллектора
	if val := testutil.ToFloat64(myTestMetric); val != 1 {
		t.Errorf("expected 1, got %f", val)
	}

	t.Cleanup(func() {
		os.Unsetenv("GO_PHDOCBASEDB_DBWLOGPASSWD")
		os.Unsetenv("GO_PHDOCBASEDB_DBSTORAGEPASSWD")
	})
}
