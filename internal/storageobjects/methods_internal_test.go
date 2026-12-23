package storageobjects

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// TestDeleteObjectsAfterLifetimeExpired проверка удаления всех объектов с истекшим временем жизни
func TestDeleteObjectsAfterLifetimeExpired(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name     string
		objects  []object[string]
		expected []string
	}{
		{
			name: "смешанные объекты: удалены все просроченные",
			objects: []object[string]{
				{id: "1", timeExpiry: now.Add(-2 * time.Second)},
				{id: "2", timeExpiry: now.Add(10 * time.Second)},
				{id: "3", timeExpiry: now.Add(-1 * time.Second)},
				{id: "4", timeExpiry: now.Add(20 * time.Second)},
				{id: "5", timeExpiry: now.Add(-3 * time.Second)},
			},
			expected: []string{"2", "4"},
		},
		{
			name: "все объекты просрочены",
			objects: []object[string]{
				{id: "1", timeExpiry: now.Add(-2 * time.Second)},
				{id: "2", timeExpiry: now.Add(-1 * time.Second)},
			},
			expected: []string{},
		},
		{
			name: "ни один объект не просрочен",
			objects: []object[string]{
				{id: "1", timeExpiry: now.Add(10 * time.Second)},
				{id: "2", timeExpiry: now.Add(20 * time.Second)},
			},
			expected: []string{"1", "2"},
		},
		{
			name:     "пустое хранилище",
			objects:  []object[string]{},
			expected: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &StorageObjects[string]{
				storage: objects[string]{objects: tt.objects},
			}

			s.deleteObjectsAfterLifetimeExpired()

			ids := make([]string, 0, len(s.storage.objects))
			for _, o := range s.storage.objects {
				ids = append(ids, o.id)
			}

			assert.ElementsMatch(t, tt.expected, ids)
		})
	}
}

// TestGetOldestObjectForSending проверка получения самого старого объекта для отправки
func TestGetOldestObjectForSending(t *testing.T) {
	now := time.Now()

	t.Run("пустое хранилище", func(t *testing.T) {
		s := &StorageObjects[string]{}

		obj, ok := s.getOldestObjectForSending()

		assert.False(t, ok)
		assert.Equal(t, object[string]{}, obj)
		assert.Equal(t, 0, s.Len())
	})

	t.Run("самый старый объект еще не готов к отправке", func(t *testing.T) {
		s := &StorageObjects[string]{
			storage: objects[string]{objects: []object[string]{
				{id: "1", timeCreated: now.Add(-3 * time.Second), timeSending: now.Add(10 * time.Second)},
				{id: "2", timeCreated: now.Add(-1 * time.Second), timeSending: now.Add(-1 * time.Second)},
			}},
		}

		obj, ok := s.getOldestObjectForSending()

		// отправляется только самый старый объект, даже если готов другой
		assert.False(t, ok, "самый старый объект еще не готов к отправке")
		assert.Equal(t, object[string]{}, obj)
		// хранилище не должно измениться
		assert.Equal(t, 2, s.Len())
	})

	t.Run("самый старый объект отправлен и удален из хранилища", func(t *testing.T) {
		s := &StorageObjects[string]{
			storage: objects[string]{objects: []object[string]{
				{id: "young", timeCreated: now, timeSending: now.Add(-1 * time.Second)},
				{id: "old", timeCreated: now.Add(-5 * time.Second), timeSending: now.Add(-2 * time.Second)},
				{id: "middle", timeCreated: now.Add(-2 * time.Second), timeSending: now.Add(10 * time.Second)},
			}},
		}

		obj, ok := s.getOldestObjectForSending()

		assert.True(t, ok)
		assert.Equal(t, "old", obj.id, "должен быть выбран самый старый объект")

		// объект удален из хранилища
		assert.Equal(t, 2, s.Len())

		ids := make([]string, 0, len(s.storage.objects))
		for _, o := range s.storage.objects {
			ids = append(ids, o.id)
		}
		assert.ElementsMatch(t, []string{"young", "middle"}, ids)
	})
}
