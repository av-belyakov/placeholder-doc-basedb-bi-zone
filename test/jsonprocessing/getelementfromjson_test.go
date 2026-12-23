package jsonprocessing

import (
	"log"
	"os"
	"testing"

	"github.com/av-belyakov/placeholder_doc-basedb_bi.zone/internal/supportingfunctions"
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

/*func TestProcessingAnyJSON(t *testing.T) {
	var numForTest1, numForTest2 int
	t.Run("Test function 'GetElementsFromJSON'", func(t *testing.T) {
		data, err := supportingfunctions.GetElementsFromJSON(t.Context(), dataByte)
		if err != nil {
			fmt.Println("ERROR:", err)
		}

		numForTest1 = len(data)
	})

	t.Run("Test 2. Test function 'ProcessingAnyJSON'", func(t *testing.T) {
		data, err := supportingfunctions.ProcessingAnyJSON(t.Context(), dataByte)
		if err != nil {
			fmt.Println("ERROR:", err)
		}

		numForTest2 = len(data)
	})

	fmt.Println("Test 1. COUNT elements:", numForTest1)
	fmt.Println("Test 2. COUNT elements:", numForTest2)

	assert.Equal(t, numForTest1, numForTest2)
}*/

func BenchmarkProcessingAnyJSON(b *testing.B) {
	b.Run("Test function 'GetElementsFromJSON'", func(b *testing.B) {
		for b.Loop() {
			_, err := supportingfunctions.GetElementsFromJSON(b.Context(), dataByte)
			if err != nil {
				log.Fatal("ERROR:", err)
			}
		}
	})
	

	b.Run("Test function 'ProcessingAnyJSON'", func(b *testing.B) {
		for b.Loop() {
			_, err := supportingfunctions.GetElementsFromJSON(b.Context(), dataByte)
			if err != nil {
				log.Fatal("ERROR:", err)
			}
		}
	})
}
