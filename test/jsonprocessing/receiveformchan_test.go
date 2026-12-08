package jsonprocessing

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"slices"
	"syscall"
	"testing"

	"github.com/av-belyakov/placeholder_doc-basedb_bi.zone/cmd/decoderjsondocuments"
	"github.com/av-belyakov/placeholder_doc-basedb_bi.zone/internal/supporting"
	"github.com/stretchr/testify/assert"
)

func TestReceiveFromChan(t *testing.T) {
	var nameItemsT1, nameItemsT2, branchItemsT1, branchItemsT2 []string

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
		ch, err := decoder.Start(ctx, dataByte)
		if err != nil {
			log.Fatal(err)
		}

		for msg := range ch {
			//fmt.Printf("name:'%s', branch:'%s'\n", msg.GetFieldName(), msg.GetFieldBranch())

			nameItemsT1 = append(nameItemsT1, msg.GetFieldName())
			branchItemsT1 = append(branchItemsT1, msg.GetFieldBranch())
		}

	})

	t.Run("Test 2", func(t *testing.T) {
		decoder := decoderjsondocuments.New(logger)

		ch, err := decoder.Start(ctx, dataByte)
		if err != nil {
			log.Fatal(err)
		}

		for msg := range ch {
			//fmt.Printf("name:'%s', branch:'%s'\n", msg.GetFieldName(), msg.GetFieldBranch())
			if msg.GetValueType() == "nil" {
				//fmt.Printf("%+v\n", msg)

				continue
			}

			nameItemsT2 = append(nameItemsT2, msg.GetFieldName())
			branchItemsT2 = append(branchItemsT2, msg.GetFieldBranch())
		}
	})

	slices.Sort(nameItemsT1)
	slices.Sort(nameItemsT2)
	slices.Sort(branchItemsT1)
	slices.Sort(branchItemsT2)

	//for i := 0; i < len(branchItemsT1); i++ {
	//	fmt.Printf("branch 1:'%s' = 2:'%s'\n", branchItemsT1[i], branchItemsT1[i])
	//}

	assert.True(t, slices.Equal(nameItemsT1, nameItemsT2))
	assert.True(t, slices.Equal(branchItemsT1, branchItemsT2))

	fmt.Println("Test 1 count branch elements:", len(branchItemsT1))
	fmt.Println("Test 2 count branch elements:", len(branchItemsT2))

	t.Cleanup(func() {
		stop()
		close(doneLogging)
	})
}
