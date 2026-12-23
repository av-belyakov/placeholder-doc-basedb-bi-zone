package storageobjects

import (
	"context"
	"time"
)

// Start запускает автоматическую обработку хранилища
func (s *StorageObjects[T]) Start(ctx context.Context) {
	go func() {
		tick := time.NewTicker(s.timeTick)
		tickerDel := time.NewTicker(1 * time.Second)
		defer func() {
			tick.Stop()
			tickerDel.Stop()

			close(s.chanOut)
		}()

		for {
			select {
			case <-ctx.Done():
				return

			case <-tick.C:
				//ищем самый старый объект и, если пришло время его отправки,
				//забираем его из хранилища; поиск, проверка времени отправки
				//и удаление выполняются в рамках одной блокировки, что исключает
				//гонки данных с конкурентными AddObject
				obj, ok := s.getOldestObjectForSending()
				if !ok {
					continue
				}

				//отправка объекта в канал после истечения таймаута
				s.chanOut <- StorageObjectData[T]{
					Id:          obj.id,
					Data:        obj.element,
					ObjectType:  obj.objectType,
					TimeCreated: obj.timeCreated,
				}

			case <-tickerDel.C:
				//удаление всех объектов у которых истекло время жизни
				s.deleteObjectsAfterLifetimeExpired()
			}
		}
	}()
}

// AddObject добавляет объект или обновляет его (если есть объект с таким индексом)
// параметр toSend - время, в секундах, по истечении которого объект из записи будет передан в канал,
// а сама запись будет удалена
func (s *StorageObjects[T]) AddObject(timeSending int, settings StorageObjectDataSettings[T]) {
	s.addObject(timeSending, settings)
}

// addObject добавляет объект или обновляет его (если есть объект с таким индексом)
func (s *StorageObjects[T]) addObject(timeSending int, settings StorageObjectDataSettings[T]) {
	s.storage.mtx.Lock()
	defer s.storage.mtx.Unlock()

	for k, v := range s.storage.objects {
		if v.id == settings.Id {
			s.storage.objects[k] = object[T]{
				id:          v.id,
				element:     settings.Data,
				objectType:  settings.ObjectType,
				timeExpiry:  v.timeExpiry,
				timeCreated: v.timeCreated,
				timeSending: v.timeSending,
			}

			return
		}
	}

	currentTime := time.Now()
	s.storage.objects = append(s.storage.objects, object[T]{
		id:          settings.Id,
		element:     settings.Data,
		objectType:  settings.ObjectType,
		timeExpiry:  currentTime.Add(s.timeToLive),
		timeSending: currentTime.Add(time.Duration(timeSending) * time.Second),
		timeCreated: currentTime,
	})
}

// Len объем хранилища
func (s *StorageObjects[T]) Len() int {
	return s.len()
}

// len объем хранилища
func (s *StorageObjects[T]) len() int {
	s.storage.mtx.RLock()
	defer s.storage.mtx.RUnlock()

	return len(s.storage.objects)
}

// GetObjects канал через который можно получать самые старые объекты
func (s *StorageObjects[T]) GetObjects() <-chan StorageObjectData[T] {
	return s.chanOut
}

// getOldestObjectForSending находит в хранилище самый старый объект и, если
// истекло время его отправки (timeSending), удаляет объект из хранилища и
// возвращает его. Поиск самого старого объекта, проверка времени отправки
// и удаление выполняются в рамках одной блокировки
func (s *StorageObjects[T]) getOldestObjectForSending() (object[T], bool) {
	s.storage.mtx.Lock()
	defer s.storage.mtx.Unlock()

	if len(s.storage.objects) == 0 {
		return object[T]{}, false
	}

	//ищем самый старый объект
	index := 0
	for k := 1; k < len(s.storage.objects); k++ {
		if s.storage.objects[k].timeCreated.Before(s.storage.objects[index].timeCreated) {
			index = k
		}
	}

	obj := s.storage.objects[index]

	//время отправки объекта еще не наступило
	if time.Now().Before(obj.timeSending) {
		return object[T]{}, false
	}

	//удаляем объект из хранилища
	s.storage.objects[index] = s.storage.objects[len(s.storage.objects)-1]
	s.storage.objects = s.storage.objects[:len(s.storage.objects)-1]

	return obj, true
}

// deleteObjectAfterLifetimeExpired удаляет все объекты у которых истекло время жизни
func (s *StorageObjects[T]) deleteObjectsAfterLifetimeExpired() {
	s.storage.mtx.Lock()
	defer s.storage.mtx.Unlock()

	// однопроходная компактизация: живые объекты перекочевывают в начало слайса,
	// просроченные пропускаются; изменять длину слайса во время итерации нельзя,
	// иначе часть элементов будет пропущена, а выход за границы вызовет панику
	now := time.Now()
	j := 0
	for _, v := range s.storage.objects {
		if v.timeExpiry.Before(now) {
			continue
		}

		s.storage.objects[j] = v
		j++
	}

	// обнуляем «хвост», чтобы не удерживать ссылки на удаленные объекты
	var zero object[T]
	for i := j; i < len(s.storage.objects); i++ {
		s.storage.objects[i] = zero
	}

	s.storage.objects = s.storage.objects[:j]
}
