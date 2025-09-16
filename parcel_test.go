package main

import (
	"database/sql"
	"math/rand"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

var (
	// randSource источник псевдо случайных чисел
	// Для повышения уникальности в качестве seed
	// используется текущее время в unix формате (в виде числа)
	randSource = rand.NewSource(time.Now().UnixNano())
	// randRange использует randSource для генерации случайных чисел
	randRange = rand.New(randSource)
)

// getTestParcel возвращает тестовую посылку
func getTestParcel() Parcel {
	return Parcel{
		Client:    1000,
		Status:    ParcelStatusRegistered,
		Address:   "test",
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
}

// TestAddGetDelete проверяет добавление, получение и удаление посылки
func TestAddGetDelete(t *testing.T) {
	// подготовить
	db, err := sql.Open("sqlite", "tracker.db")
	require.NoError(t, err)
	defer db.Close() // настройте подключение к БД

	store := NewParcelStore(db) // создание объекта store типа NewParcelStore, где db — это подключение к БД
	parcel := getTestParcel()   // создание объекта parcel типа Parcel, где функция getTestParcel() возвращает тестовую посылку.

	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
	id, err := store.Add(parcel)
	require.NoError(t, err) //  проверяется, что при выполнении предыдущего шага не возникло ошибок.
	require.NotEmpty(t, id) // проверяем что поле с id не пустое
	parcel.Number = id

	// get получить
	// получите только что добавленную посылку, убедитесь в отсутствии ошибки
	// проверьте, что значения всех полей в полученном объекте совпадают со значениями полей в переменной parcel
	addedParcel, err := store.Get(id) // addedParcel - добавленная посылка
	require.NoError(t, err)
	require.Equal(t, parcel, addedParcel)

	// delete
	// удалите добавленную посылку, убедитесь в отсутствии ошибки
	// проверьте, что посылку больше нельзя получить из БД

	err = store.Delete(id)
	require.NoError(t, err)

	// убедитесь, что посылка больше не подлежит возврату
	_, err = store.Get(id)
	require.Error(t, err)
}

// TestSetAddress проверяет обновление адреса
func TestSetAddress(t *testing.T) {
	// prepare
	// prepare
	db, err := sql.Open("sqlite", "tracker.db")
	require.NoError(t, err)
	defer db.Close() // настройте подключение к БД

	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.NotEmpty(t, id)
	parcel.Number = id

	// set address
	// обновите адрес, убедитесь в отсутствии ошибки
	newAddress := "new test address"
	err = store.SetAddress(id, newAddress)
	require.NoError(t, err)

	// check
	// получите добавленную посылку и убедитесь, что адрес обновился
	deliveredParcel, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, newAddress, deliveredParcel.Address)
}

// TestSetStatus проверяет обновление статуса
func TestSetStatus(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db")
	require.NoError(t, err)
	defer db.Close() // настройте подключение к БД

	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.NotEmpty(t, id)
	parcel.Number = id

	// set status
	// обновите статус, убедитесь в отсутствии ошибки
	newStatus := "delivered" // доставлено

	err = store.SetStatus(id, newStatus)
	require.NoError(t, err)
	// check
	// получите добавленную посылку и убедитесь, что статус обновился
	retrievedParcel, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, newStatus, retrievedParcel.Status)
}

// TestGetByClient проверяет получение посылок по идентификатору клиента
func TestGetByClient(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db")
	require.NoError(t, err)
	defer db.Close() // настройте подключение к БД

	store := NewParcelStore(db)

	parcels := []Parcel{ // посылки
		getTestParcel(),
		getTestParcel(),
		getTestParcel(),
	}
	parcelMap := map[int]Parcel{} // мапа с посылками

	// задаём всем посылкам один и тот же идентификатор клиента/ у одного клиента 3 посылки
	client := randRange.Intn(10_000_000)
	/*parcels[0].Client = client
	parcels[1].Client = client
	parcels[2].Client = client*/

	// add
	for i := 0; i < len(parcels); i++ {
		//id, err := // добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
		currentParcel := parcels[i]
		currentParcel.Client = client

		id, err := store.Add(currentParcel)
		require.NoError(t, err)
		require.NotEmpty(t, id)
		// обновляем идентификатор добавленной у посылки
		currentParcel.Number = id

		// сохраняем добавленную посылку в структуру map, чтобы её можно было легко достать по идентификатору посылки
		parcelMap[id] = currentParcel
	}

	// get by client получить от клиента
	//storedParcels, err := // получите список посылок по идентификатору клиента, сохранённого в переменной client
	// убедитесь в отсутствии ошибки
	// убедитесь, что количество полученных посылок совпадает с количеством добавленных
	storedParcels, err := store.GetByClient(client)
	require.NoError(t, err)
	require.Equal(t, len(parcels), len(storedParcels))

	// check
	// в parcel лежат значения посылок
	for _, parcel := range storedParcels { // в storedParcels лежит список посылок по индификатору клиента
		// в parcelMap лежат добавленные посылки, ключ - идентификатор посылки, значение - сама посылка
		// убедитесь, что все посылки из storedParcels есть в parcelMap
		// убедитесь, что значения полей полученных посылок заполнены верно

		expectedParcel, ok := parcelMap[parcel.Number] // получаем значения
		assert.True(t, ok)
		assert.Equal(t, expectedParcel, parcel)

	}
}
