package jsonprocessing

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"testing"

	"github.com/av-belyakov/placeholder_doc-basedb_bi.zone/cmd/decoderjsondocuments"
	"github.com/av-belyakov/placeholder_doc-basedb_bi.zone/internal/supporting"
	"github.com/stretchr/testify/assert"
)

func TestReceiveFromChan(t *testing.T) {
	var countT1, countT2 int

	dataByte, err := os.ReadFile("../test_json/irpincident-example.json")
	if err != nil {
		log.Fatal(err)
	}

	logger := supporting.NewLogging()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)

	doneLogging := make(chan struct{})
	go func(ctx context.Context, l *supporting.Logging) {
		for {
			select {
			case <-doneLogging:
				log.Println("placeholder_doc-basedb-bi-zone login module is Stop")

				return

			case msg := <-l.GetChan():
				fmt.Println("LOG:", msg)

			}
		}
	}(ctx, logger)

	t.Run("Test 1", func(t *testing.T) {
		decoder := decoderjsondocuments.New(logger)
		for msg := range decoder.Start(dataByte) {
			fmt.Printf("name:'%s', branch:'%s'\n", msg.GetFieldName(), msg.GetFieldBranch())
			countT1++
		}

	})

	fmt.Println("==========================================")

	t.Run("Test 2", func(t *testing.T) {
		decoder := decoderjsondocuments.NewTest(logger)

		ch, err := decoder.StartTest(ctx, dataByte)
		if err != nil {
			log.Fatal(err)
		}

		for msg := range ch {
			//fmt.Printf("name:'%s', branch:'%s'\n", msg.GetFieldName(), msg.GetFieldBranch())
			countT2++

			if msg.GetValueType() == "nil" {
				fmt.Printf("%+v", msg)
			}
		}
	})

	assert.Equal(t, countT1, countT2)

	fmt.Println("Test 1 count elements:", countT1)
	fmt.Println("Test 2 count elements:", countT2)

	t.Cleanup(func() {
		stop()
		close(doneLogging)
	})
}
