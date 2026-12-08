package databasestorageapi

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/elastic/go-elasticsearch/v9/esapi"

	"github.com/av-belyakov/placeholder_doc-basedb_bi.zone/internal/datamodels"
	"github.com/av-belyakov/placeholder_doc-basedb_bi.zone/internal/supportingfunctions"
)

// GetExistingIndexes проверка наличия индексов соответствующих определенному шаблону
func (dbs *DatabaseStorage) GetExistingIndexes(ctx context.Context, pattern string) ([]string, error) {
	if dbs.client == nil {
		return []string{}, supportingfunctions.CustomError(errors.New("the client parameters for connecting to the Elasticsearch database are not set correctly"))
	}

	listIndexes := []string(nil)
	response := []struct {
		Index string `json:"index"`
	}(nil)

	ctxTimeout, ctxCancel := context.WithTimeout(ctx, time.Second*5)
	defer ctxCancel()

	res, err := dbs.client.Cat.Indices(
		dbs.client.Cat.Indices.WithContext(ctxTimeout),
		dbs.client.Cat.Indices.WithFormat("json"),
	)
	if err != nil {
		return nil, supportingfunctions.CustomError(err)
	}
	defer bodyClose(res)

	if err := json.UnmarshalDecode(jsontext.NewDecoder(res.Body), &response); err != nil && err != io.EOF {
		return nil, supportingfunctions.CustomError(err)
	}

	for _, v := range response {
		if !strings.Contains(v.Index, pattern) {
			continue
		}

		listIndexes = append(listIndexes, v.Index)
	}

	return listIndexes, nil
}

// GetIndexSetting настройки выбранного индекса
func (dbs *DatabaseStorage) GetIndexSetting(ctx context.Context, index string) (
	settings map[string]struct {
		Settings struct {
			Index struct {
				Mapping struct {
					TotalFields struct {
						Limit string `json:"limit"`
					} `json:"total_fields"`
				} `json:"mapping"`
			} `json:"index"`
		} `json:"settings"`
	}, err error) {
	req := esapi.IndicesGetSettingsRequest{
		Index:  []string{index},
		Pretty: true,
		Human:  true,
	}

	res, err := req.Do(ctx, dbs.client.Transport)
	if err != nil {
		return
	}
	defer bodyClose(res)

	if res.StatusCode != http.StatusOK {
		err = fmt.Errorf("the server response when executing an index search query is equal to '%s'", res.Status())

		return
	}

	if err = json.UnmarshalDecode(jsontext.NewDecoder(res.Body), &settings); err != nil && err != io.EOF {
		return
	}

	return
}

// SetIndexSetting новые настройки индекса
func (dbs *DatabaseStorage) SetIndexSetting(ctx context.Context, indexes []string, query string) (bool, error) {
	indicesSettings := esapi.IndicesPutSettingsRequest{
		Index: indexes,
		Body:  strings.NewReader(query),
	}

	res, err := indicesSettings.Do(ctx, dbs.client.Transport)
	if err != nil {
		return false, supportingfunctions.CustomError(err)
	}
	defer bodyClose(res)

	if res.StatusCode == http.StatusCreated || res.StatusCode == http.StatusOK {
		return true, nil
	}

	response := map[string]any{}
	if err = json.UnmarshalDecode(jsontext.NewDecoder(res.Body), &response); err != nil && err != io.EOF {
		return true, supportingfunctions.CustomError(err)
	}

	if e, ok := response["error"]; ok {
		return true, fmt.Errorf("received from module Elsaticsearch: %s (%s)", res.Status(), e)
	}

	return false, nil
}

// DelIndexSetting удаление индекса и его настроек
func (dbs *DatabaseStorage) DelIndexSetting(ctx context.Context, indexes []string) error {
	req := esapi.IndicesDeleteRequest{Index: indexes}
	res, err := req.Do(ctx, dbs.client.Transport)
	if err != nil {
		return supportingfunctions.CustomError(err)
	}
	defer bodyClose(res)

	return nil
}

// GetDocument выполняет запросы по поиску документа
func (dbs *DatabaseStorage) GetDocument(ctx context.Context, indexes []string, query *strings.Reader, offset int) ([]byte, error) {
	var response []byte

	ctxTimeout, ctxCancel := context.WithTimeout(ctx, time.Second*5)
	defer ctxCancel()

	res, err := dbs.client.Search(
		dbs.client.Search.WithSize(dbs.settings.maxGetDocumentsSize),
		dbs.client.Search.WithFrom(offset),
		dbs.client.Search.WithContext(ctxTimeout),
		dbs.client.Search.WithIndex(indexes...),
		dbs.client.Search.WithBody(query),
	)
	if err != nil {
		return response, supportingfunctions.CustomError(err)
	}
	defer bodyClose(res)

	response, err = io.ReadAll(res.Body)
	if err != nil {
		return response, supportingfunctions.CustomError(err)
	}

	return response, nil
}

// InsertDocument добавить новый документ в заданный индекс
func (dbs *DatabaseStorage) InsertDocument(ctx context.Context, index string, b []byte) (int, error) {
	if dbs.client == nil {
		return 0, supportingfunctions.CustomError(errors.New("the client parameters for connecting to the Elasticsearch database are not set correctly"))
	}

	buf := bytes.NewReader(b)
	res, err := dbs.client.Index(index, buf)
	if err != nil {
		return 0, supportingfunctions.CustomError(err)
	}
	defer bodyClose(res)

	bodyRes, err := io.ReadAll(res.Body)
	if err != nil {
		return res.StatusCode, supportingfunctions.CustomError(err)
	}

	ctxTimeout, ctxCancel := context.WithTimeout(ctx, time.Second*10)
	defer ctxCancel()

	result, err := supportingfunctions.GetElementsFromJSON(ctxTimeout, bodyRes)
	if err != nil {
		return res.StatusCode, supportingfunctions.CustomError(err)
	}

	for k, v := range result {
		if strings.Contains(k, "error") {
			return res.StatusCode, supportingfunctions.CustomError(errors.New(fmt.Sprint(v.Value)))
		}
	}

	return res.StatusCode, nil
}

// UpdateDocument поиск и обновление документов
func (dbs *DatabaseStorage) UpdateDocument(ctx context.Context, currentIndex string, list []ServiseOption, document []byte) (statusCode, countDel int, err error) {
	for _, v := range list {
		res, errDel := dbs.client.Delete(v.Index, v.ID)
		if errDel != nil {
			err = fmt.Errorf("%v, %v", err, errDel)
		}

		bodyClose(res)
		countDel++
	}

	ctxTimeout, ctxCancel := context.WithTimeout(ctx, time.Second*60)
	defer ctxCancel()

	statusCode, err = dbs.InsertDocument(ctxTimeout, currentIndex, document)
	if err != nil {
		return 500, countDel, supportingfunctions.CustomError(err)
	}

	return statusCode, countDel, nil
}

// SetMaxTotalFieldsLimit устанавливает максимальный лимит полей для
// переданного списка индексов в 2000, если такой лимит не был установлен ранее.
// Данная функция позволяет убрать ошибку 'Elasticsearch типа Limit of total
// fields [1000] has been exceeded while adding new fields' которая
// возникает при установленном максимальном количестве полей в 1000, что
// соответствует дефолтному значению.
func (dbs *DatabaseStorage) SetMaxTotalFieldsLimit(ctx context.Context, indexes []string) error {
	if len(indexes) == 0 {
		return fmt.Errorf("an empty list of indexes was received")
	}

	getIndexLimit := func(ctx context.Context, indexName string) (string, bool, error) {
		ctx, cancel := context.WithTimeout(ctx, time.Second*5)
		defer cancel()

		indexSettings, err := dbs.GetIndexSetting(ctx, indexName)
		if err != nil {
			return "", false, supportingfunctions.CustomError(err)
		}

		if info, ok := indexSettings[indexName]; ok {
			return info.Settings.Index.Mapping.TotalFields.Limit, ok, nil
		}

		return "", false, nil
	}

	var errList error
	indexForTotalFieldsLimit := []string(nil)
	for _, v := range indexes {
		limit, ok, err := getIndexLimit(ctx, v)
		if err != nil {
			errList = errors.Join(errList, supportingfunctions.CustomError(err))
		}

		if !ok || limit == "2000" {
			continue
		}

		indexForTotalFieldsLimit = append(indexForTotalFieldsLimit, v)
	}

	if len(indexForTotalFieldsLimit) == 0 {
		return errList
	}

	ctxTimeout, ctxCancel := context.WithTimeout(ctx, time.Second*60)
	defer ctxCancel()

	var query string = `{
		"index": {
			"mapping": {
				"total_fields": {
					"limit": 2000
					}
				}
			}
		}`
	if _, err := dbs.SetIndexSetting(ctxTimeout, indexForTotalFieldsLimit, query); err != nil {
		errList = errors.Join(errList, err)

		return supportingfunctions.CustomError(err)
	}

	return errList
}

// GetUnderlineId поиск объекта по его '@special_uuid'
func (dbs *DatabaseStorage) GetUnderlineId(ctx context.Context, indexName, specialUuid string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Second*15)
	defer cancel()

	//выполняем поиск _id индекса
	query := strings.NewReader(fmt.Sprintf(
		`{
		    "query": {
			  "term": {
			    "@special_uuid.keyword": "%s"
			  }
		    }
		}`,
		specialUuid))
	res, err := dbs.client.Search(
		dbs.client.Search.WithContext(ctx),
		dbs.client.Search.WithIndex(indexName),
		dbs.client.Search.WithBody(query),
	)
	if err != nil {
		return "", supportingfunctions.CustomError(err)
	}
	defer bodyClose(res)

	bodyRes, err := io.ReadAll(res.Body)
	if err != nil {
		return "", supportingfunctions.CustomError(err)
	}

	result, err := supportingfunctions.GetElementsFromJSON(ctx, bodyRes)
	if err != nil {
		return "", supportingfunctions.CustomError(err)
	}

	for k, v := range result {
		if k == "hits.hits._id" {
			return fmt.Sprint(v.Value), nil
		}
	}

	return "", nil
}

// GetUnderlineIds поиск объектов по его '@special_uuid'
func (dbs *DatabaseStorage) GetUnderlineIds(ctx context.Context, indexName, specialUuid string) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Second*15)
	defer cancel()

	var ids []string

	//выполняем поиск _id индекса
	query := strings.NewReader(fmt.Sprintf(
		`{
		    "query": {
			  "term": {
			    "@special_uuid.keyword": "%s"
			  }
		    }
		}`,
		specialUuid))
	res, err := dbs.client.Search(
		dbs.client.Search.WithContext(ctx),
		dbs.client.Search.WithIndex(indexName),
		dbs.client.Search.WithBody(query),
	)
	if err != nil {
		return ids, supportingfunctions.CustomError(err)
	}
	defer bodyClose(res)

	bodyRes, err := io.ReadAll(res.Body)
	if err != nil {
		return ids, supportingfunctions.CustomError(err)
	}

	result, err := supportingfunctions.GetElementsFromJSON(ctx, bodyRes)
	if err != nil {
		return ids, supportingfunctions.CustomError(err)
	}

	for name, element := range result {
		if name == "hits.hits._id" {
			ids = append(ids, fmt.Sprint(element.Value))

			break
		}
	}

	return supportingfunctions.SliceUniqueValues(ids), nil
}

// SearchGeoIPInformation поиск объекта по его '@special_uuid'
// возвращает _id объекта под которым он находится в БД и объект типа []IpAddressInformation
func (dbs *DatabaseStorage) SearchGeoIPInformation(ctx context.Context, indexName, specialUuid string) (string, []datamodels.IpAddressInformation, error) {
	ctxTimeout, ctxCancel := context.WithTimeout(ctx, time.Second*15)
	defer ctxCancel()

	geoIpInformation := make([]datamodels.IpAddressInformation, 0)
	query := strings.NewReader(fmt.Sprintf(
		`{
		    "query": {
			  "term": {
			    "@special_uuid.keyword": "%s"
			  }
		    }
		}`,
		specialUuid))

	//выполняем поиск _id индекса
	res, err := dbs.client.Search(
		dbs.client.Search.WithContext(ctxTimeout),
		dbs.client.Search.WithIndex(indexName),
		dbs.client.Search.WithBody(query),
	)
	if err != nil {
		return "", geoIpInformation, supportingfunctions.CustomError(err)
	}
	defer bodyClose(res)

	bodyRes, err := io.ReadAll(res.Body)
	if err != nil {
		return "", geoIpInformation, supportingfunctions.CustomError(err)
	}

	result, err := supportingfunctions.GetElementsFromJSON(ctx, bodyRes)
	if err != nil {
		return "", geoIpInformation, supportingfunctions.CustomError(err)
	}

	resTmp := ResponseTemplateAdditionalInformation{}
	if err = json.Unmarshal(bodyRes, &resTmp); err != nil {
		return "", geoIpInformation, supportingfunctions.CustomError(err)
	}

	var underlineId string
	for k, v := range result {
		if k == "hits.hits._id" {
			underlineId = fmt.Sprint(v.Value)
		}
	}

	if len(resTmp.Options.Hits) == 0 {
		return "", geoIpInformation, fmt.Errorf("there is no template for updating geolocation information in object with uuid:'%s'", specialUuid)
	}

	for _, v := range resTmp.Options.Hits[0].Source.IpAddresses {
		geoIpInformation = append(geoIpInformation, datamodels.IpAddressInformation{
			Ip:          v.Ip,
			City:        v.City,
			Country:     v.Country,
			CountryCode: v.CountryCode,
		})
	}

	return underlineId, geoIpInformation, nil
}

// Search общий поиск
func (dbs *DatabaseStorage) Search(ctx context.Context, indexes []string, query *strings.Reader) (*esapi.Response, error) {
	return dbs.client.Search(
		dbs.client.Search.WithContext(ctx),
		dbs.client.Search.WithIndex(indexes...),
		dbs.client.Search.WithBody(query),
	)
}
