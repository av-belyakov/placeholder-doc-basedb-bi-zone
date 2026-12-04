package jsonprocessing

import (
	"fmt"
	"log"
	"os"
	"testing"

	"github.com/av-belyakov/placeholder_doc-basedb_bi.zone/internal/supportingfunctions"
	"github.com/stretchr/testify/assert"
)

var (
	dataByte []byte

	err error
)

func TestMain(m *testing.M) {
	dataByte, err = os.ReadFile("../test_json/irpincident-example.json")
	if err != nil {
		log.Fatal(err)
	}

	os.Exit(m.Run())
}

func TestProcessingAnyJSON(t *testing.T) {
	var numForTest1, numForTest2 int
	t.Run("Test 1. Test function 'GetElementsFromJSON'", func(t *testing.T) {
		data, err := supportingfunctions.GetElementsFromJSON(t.Context(), dataByte)
		if err != nil {
			fmt.Println("ERROR:", err)
		}

		numForTest1 = len(data)
	})

	t.Run("Test 2. Test function 'GetElementsFromJSON'", func(t *testing.T) {
		supportingfunctions.ProcessingAnyJSON(t.Context(), dataByte)

		data, err := supportingfunctions.GetElementsFromJSON(t.Context(), dataByte)
		if err != nil {
			fmt.Println("ERROR:", err)
		}

		numForTest2 = len(data)
	})

	fmt.Println("Test 1. COUNT elements:", numForTest1)
	fmt.Println("Test 2. COUNT elements:", numForTest2)

	assert.Equal(t, numForTest1, numForTest2)
}

/*
func BenchmarkGetElementFromJSON(b *testing.B) {
	for i := 0; i < b.N; i++ {
		data, err := supportingfunctions.GetElementsFromJSON(b.Context(), dataByte)
		if err != nil {
			fmt.Println("ERROR:", err)
		}

		fmt.Println("COUNT elements:", len(data))
	}
}
*/
