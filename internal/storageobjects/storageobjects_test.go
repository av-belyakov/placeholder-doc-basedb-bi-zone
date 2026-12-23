package storageobjects_test

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/av-belyakov/placeholder_doc-basedb_bi.zone/internal/storageobjects"
)

// testElement тестовая полезная нагрузка хранилища
type testElement struct {
	UUID string
	Type string
	Name string
}

// newTestElement сформировать случайный тестовый элемент
func newTestElement() testElement {
	return testElement{
		UUID: gofakeit.UUID(),
		Type: gofakeit.AnimalType(),
		Name: gofakeit.Animal(),
	}
}

// TestNewDefaultOptions проверка значений хранилища по умолчанию
func TestNewDefaultOptions(t *testing.T) {
	s, err := storageobjects.New[testElement]()
	require.NoError(t, err)
	require.NotNil(t, s)

	// хранилище пустое
	assert.Equal(t, 0, s.Len())

	// канал создан с размером буфера по умолчанию (10)
	assert.NotNil(t, s.GetObjects())
	assert.Equal(t, 10, cap(s.GetObjects()))
}

// TestWithOptionsValidation проверка валидации диапазонов опций
func TestWithOptionsValidation(t *testing.T) {
	t.Run("Test 1. WithTimeTick", func(t *testing.T) {
		tests := []struct {
			name    string
			value   int
			wantErr bool
		}{
			{name: "минимально допустимое значение", value: 1, wantErr: false},
			{name: "максимально допустимое значение", value: 180, wantErr: false},
			{name: "меньше минимума", value: 0, wantErr: true},
			{name: "отрицательное значение", value: -10, wantErr: true},
			{name: "больше максимума", value: 181, wantErr: true},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				s, err := storageobjects.New(
					storageobjects.WithTimeTick[testElement](tt.value),
				)

				if tt.wantErr {
					assert.Error(t, err)
					assert.Nil(t, s)
					return
				}

				assert.NoError(t, err)
				assert.NotNil(t, s)
			})
		}
	})

	t.Run("Test 2. WithTimeToLive", func(t *testing.T) {
		tests := []struct {
			name    string
			value   int
			wantErr bool
		}{
			{name: "минимально допустимое значение", value: 10, wantErr: false},
			{name: "максимально допустимое значение", value: 43_200, wantErr: false},
			{name: "меньше минимума", value: 9, wantErr: true},
			{name: "отрицательное значение", value: -1, wantErr: true},
			{name: "больше максимума", value: 43_201, wantErr: true},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				s, err := storageobjects.New(
					storageobjects.WithTimeToLive[testElement](tt.value),
				)

				if tt.wantErr {
					assert.Error(t, err)
					assert.Nil(t, s)
					return
				}

				assert.NoError(t, err)
				assert.NotNil(t, s)
			})
		}
	})

	t.Run("Test 3. WithChannelSize", func(t *testing.T) {
		tests := []struct {
			name    string
			value   int
			wantErr bool
		}{
			{name: "минимально допустимое значение", value: 1, wantErr: false},
			{name: "максимально допустимое значение", value: 1_000, wantErr: false},
			{name: "меньше минимума", value: 0, wantErr: true},
			{name: "отрицательное значение", value: -5, wantErr: true},
			{name: "больше максимума", value: 1_001, wantErr: true},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				s, err := storageobjects.New(
					storageobjects.WithChannelSize[testElement](tt.value),
				)

				if tt.wantErr {
					assert.Error(t, err)
					assert.Nil(t, s)
					return
				}

				assert.NoError(t, err)
				// размер буфера канала должен соответствовать заданному
				assert.Equal(t, tt.value, cap(s.GetObjects()))
			})
		}
	})

	t.Run("Test 4. Несколько опций и ошибка любой из них", func(t *testing.T) {
		// корректный набор опций
		s, err := storageobjects.New(
			storageobjects.WithTimeTick[testElement](5),
			storageobjects.WithTimeToLive[testElement](120),
			storageobjects.WithChannelSize[testElement](50),
		)
		assert.NoError(t, err)
		assert.NotNil(t, s)
		assert.Equal(t, 50, cap(s.GetObjects()))

		// некорректная опция в сочетании с корректными - ошибка
		s, err = storageobjects.New(
			storageobjects.WithTimeTick[testElement](5),
			storageobjects.WithTimeToLive[testElement](5), // некорректно: меньше 10
			storageobjects.WithChannelSize[testElement](50),
		)
		assert.Error(t, err)
		assert.Nil(t, s)
	})
}

// TestAddObjectUpdate проверка обновления существующего объекта по Id
func TestAddObjectUpdate(t *testing.T) {
	s, err := storageobjects.New(
		storageobjects.WithTimeTick[testElement](1),
		storageobjects.WithTimeToLive[testElement](60),
		storageobjects.WithChannelSize[testElement](10),
	)
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	s.Start(ctx)

	objId := uuid.NewString()

	// первоначальное добавление
	s.AddObject(1, storageobjects.StorageObjectDataSettings[testElement]{
		Id:         objId,
		ObjectType: "test_update",
		Data:       newTestElement(),
	})

	assert.Equal(t, 1, s.Len())

	// повторное добавление с тем же Id и другими данными
	updated := newTestElement()
	s.AddObject(1, storageobjects.StorageObjectDataSettings[testElement]{
		Id:         objId,
		ObjectType: "test_update_modified",
		Data:       updated,
	})

	// количество объектов не должно измениться
	assert.Equal(t, 1, s.Len())

	// в канал должен уйти обновленный объект
	select {
	case obj := <-s.GetObjects():
		assert.Equal(t, objId, obj.Id)
		assert.Equal(t, "test_update_modified", obj.ObjectType)
		assert.Equal(t, updated, obj.Data)
	case <-time.After(10 * time.Second):
		t.Fatal("объект не был получен из канала в отведенное время")
	}

	// после отправки хранилище пусто
	assert.Equal(t, 0, s.Len())
}

// TestObjectsSendingOrder проверка отправки объектов в порядке их создания (от самого старого)
func TestObjectsSendingOrder(t *testing.T) {
	const count = 5

	s, err := storageobjects.New(
		storageobjects.WithTimeTick[testElement](1),
		storageobjects.WithTimeToLive[testElement](60),
		storageobjects.WithChannelSize[testElement](count),
	)
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	s.Start(ctx)

	// добавляем объекты с задержкой, чтобы гарантировать различие timeCreated
	ids := make([]string, 0, count)
	for n := range count {
		id := fmt.Sprintf("obj-%d-%s", n, uuid.NewString())
		ids = append(ids, id)

		s.AddObject(1, storageobjects.StorageObjectDataSettings[testElement]{
			Id:         id,
			ObjectType: fmt.Sprintf("test_order:%d", n),
			Data:       newTestElement(),
		})

		time.Sleep(2 * time.Millisecond)
	}

	// читаем все объекты и проверяем порядок отправки
	received := make([]string, 0, count)
	deadline := time.After(10 * time.Second)

	for len(received) < count {
		select {
		case obj := <-s.GetObjects():
			received = append(received, obj.Id)
		case <-deadline:
			t.Fatalf("ожидалось %d объектов, получено %d", count, len(received))
		}
	}

	assert.Equal(t, ids, received, "объекты должны отправляться от самого старого к самому новому")
	assert.Equal(t, 0, s.Len())
}

// TestObjectDeletedAfterTTLExpire проверка удаления объекта после истечения времени жизни
func TestObjectDeletedAfterTTLExpire(t *testing.T) {
	s, err := storageobjects.New(
		storageobjects.WithTimeTick[testElement](1),
		storageobjects.WithTimeToLive[testElement](10), // минимально допустимый TTL - 10 секунд
		storageobjects.WithChannelSize[testElement](10),
	)
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	s.Start(ctx)

	// добавляем объект с временем отправки далеко в будущем,
	// чтобы он гарантированно был удален по TTL, а не отправлен
	s.AddObject(3_600, storageobjects.StorageObjectDataSettings[testElement]{
		Id:         uuid.NewString(),
		ObjectType: "test_ttl",
		Data:       newTestElement(),
	})

	assert.Equal(t, 1, s.Len())

	// объект не должен отправляться в канал до истечения TTL
	select {
	case obj := <-s.GetObjects():
		t.Fatalf("объект был отправлен в канал преждевременно: %+v", obj)
	case <-time.After(3 * time.Second):
	}

	// объект должен быть удален из хранилища после истечения TTL
	assert.Eventually(t, func() bool {
		return s.Len() == 0
	}, 15*time.Second, 250*time.Millisecond, "объект не был удален после истечения времени жизни")
}

// TestStartStopsOnContextCancel проверка остановки обработки и закрытия канала при отмене контекста
func TestStartStopsOnContextCancel(t *testing.T) {
	s, err := storageobjects.New(
		storageobjects.WithTimeTick[testElement](1),
		storageobjects.WithTimeToLive[testElement](60),
		storageobjects.WithChannelSize[testElement](10),
	)
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(context.Background())
	s.Start(ctx)

	// хранилище работает
	assert.Equal(t, 0, s.Len())

	cancel()

	// канал должен быть закрыт после остановки горутины
	select {
	case _, ok := <-s.GetObjects():
		assert.False(t, ok, "канал должен быть закрыт после отмены контекста")
	case <-time.After(5 * time.Second):
		t.Fatal("канал не был закрыт после отмены контекста")
	}
}

// TestConcurrentAccess проверка конкурентного доступа к хранилищу (запускать с флагом -race)
func TestConcurrentAccess(t *testing.T) {
	const (
		writers    = 10
		itemsCount = 20
	)

	s, err := storageobjects.New(
		storageobjects.WithTimeTick[testElement](1),
		storageobjects.WithTimeToLive[testElement](600),
		storageobjects.WithChannelSize[testElement](1_000),
	)
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	s.Start(ctx)

	var writersWG sync.WaitGroup
	writersWG.Add(writers)

	// горутины-писатели
	for w := range writers {
		go func(w int) {
			defer writersWG.Done()
			for n := range itemsCount {
				s.AddObject(3_600, storageobjects.StorageObjectDataSettings[testElement]{
					Id:         fmt.Sprintf("writer-%d-item-%d-%s", w, n, uuid.NewString()),
					ObjectType: "test_concurrent",
					Data:       newTestElement(),
				})
				_ = s.Len()
			}
		}(w)
	}

	writersWG.Wait()

	// все объекты должны находиться в хранилище (время отправки не наступило)
	assert.Equal(t, writers*itemsCount, s.Len())
}

// TestConcurrentSendAndModify проверка работы при автоматической отправке объектов
// на фоне конкурентного их изменения и добавления (запускать с флагом -race)
func TestConcurrentSendAndModify(t *testing.T) {
	const toSend = 3

	s, err := storageobjects.New(
		storageobjects.WithTimeTick[testElement](1),
		storageobjects.WithTimeToLive[testElement](600),
		storageobjects.WithChannelSize[testElement](100),
	)
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	s.Start(ctx)

	// целевой объект добавляется первым и будет самым старым,
	// писатели будут постоянно изменять его на месте
	targetId := fmt.Sprintf("target-%s", uuid.NewString())
	s.AddObject(1, storageobjects.StorageObjectDataSettings[testElement]{
		Id:         targetId,
		ObjectType: "test_target",
		Data:       newTestElement(),
	})

	// еще объекты, которые придут в канал позже целевого
	for n := range toSend - 1 {
		s.AddObject(1, storageobjects.StorageObjectDataSettings[testElement]{
			Id:         fmt.Sprintf("to-send-%d-%s", n, uuid.NewString()),
			ObjectType: "test_send",
			Data:       newTestElement(),
		})
	}

	// писатели: постоянно изменяют целевой объект и добавляют новые
	stop := make(chan struct{})
	var writersWG sync.WaitGroup

	for w := range 4 {
		writersWG.Add(1)
		go func(w int) {
			defer writersWG.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}

				// изменение целевого объекта на месте (тот же Id)
				s.AddObject(1, storageobjects.StorageObjectDataSettings[testElement]{
					Id:         targetId,
					ObjectType: fmt.Sprintf("test_target:%d", w),
					Data:       newTestElement(),
				})

				// добавление нового объекта, который отправляться не будет
				s.AddObject(3_600, storageobjects.StorageObjectDataSettings[testElement]{
					Id:         fmt.Sprintf("extra-%d-%s", w, uuid.NewString()),
					ObjectType: "test_extra",
					Data:       newTestElement(),
				})

				_ = s.Len()
			}
		}(w)
	}

	// все готовые к отправке объекты должны прийти в канал
	received := 0
	deadline := time.After(15 * time.Second)

	for received < toSend {
		select {
		case _, ok := <-s.GetObjects():
			if !ok {
				t.Fatal("канал был закрыт преждевременно")
			}
			received++
		case <-deadline:
			t.Fatalf("ожидалось %d объектов, получено %d", toSend, received)
		}
	}

	close(stop)
	writersWG.Wait()
}
