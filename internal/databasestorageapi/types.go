package databasestorageapi

import (
	"net/http"
	"time"

	"github.com/elastic/go-elasticsearch/v9"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/av-belyakov/placeholder_doc-basedb_bi.zone/interfaces"
	"github.com/av-belyakov/placeholder_doc-basedb_bi.zone/internal/datamodels"
)

type DatabaseStorage struct {
	logger   interfaces.Logger
	client   *elasticsearch.Client
	settings settings
	lables   lables                  // константные (неизменяемые) метки для Prometheus (подробнее в methods.go)
	chInput  chan SettingsChanInput  //канал для передачи данных в модуль
	chOutput chan SettingsChanOutput //канал для приёма данных из модуля
}

type settings struct {
	storages            map[string]string //хранилища (в elasticsearch - индексы)
	namedb              string            //наименование базы данных
	user                string            //имя пользователя для аутентификации
	passwd              string            //пароль для авторизации
	host                string            //ip адрес или доменное имя
	port                int               //сетевой порт
	maxGetDocumentsSize int               //максимальное количество запрашиваемых документов
}

type lables struct {
	env     string // окружение (prod, stage, dev)
	cluster string // имя кластера ES, можно видеть нагрузку на каждый отдельно
	service string // имя сервиса
}

// SettingsChanInput параметры канала для передачи данных в модуль
type SettingsChanInput struct {
	Data    any
	Section string
	Command string
}

// SettingsChanOutput параметры канала для приёма данных из модуля
type SettingsChanOutput struct {
	Data    []byte
	Id      string
	UUID    string
	Command string
}

type DatabaseStorageOptions func(*DatabaseStorage) error

type esTransport struct {
	metrics esMetrics
	base    http.RoundTripper
}

type esMetrics struct {
	inFlight         prometheus.Gauge
	backoff          *prometheus.HistogramVec
	requests         *prometheus.CounterVec
	hitsTotal        *prometheus.CounterVec
	emptyResults     *prometheus.CounterVec
	queryDuration    *prometheus.HistogramVec
	documentsIndexed *prometheus.CounterVec
}

type backoffState struct {
	lastEnd time.Time
	total   time.Duration
}

//****** для объектов типа VerifiedBiZoneAlerts *******

// ResponseVerifiedBiZoneAlerts ответ от базы данных
type ResponseVerifiedBiZoneAlerts struct {
	Options ResponseVerifiedBiZoneAlertsOptions `json:"hits"`
}

// ResponseVerifiedBiZoneAlertsOptions опции ответа
type ResponseVerifiedBiZoneAlertsOptions struct {
	Total    OptionsTotal                 `json:"total"`
	Hits     []PatternVerifiedBiZoneAlert `json:"hits"`
	MaxScore float64                      `json:"max_score"`
}

// PatternVerifiedBiZoneAlert шаблон
type PatternVerifiedBiZoneAlert struct {
	Source datamodels.VerifiedBiZoneIRPAlert `json:"_source"`
	ServiseOption
}

//****** для объектов типа VerifiedBiZoneIncidents *******

// ResponseVerifiedIRPIncidents ответ от базы данных содержащий список найденных инцидентов
type ResponseVerifiedIRPIncidents struct {
	Options ResponseIncidentsOptions `json:"hits"`
}

// ResponseIncidentsOptions опции ответа
type ResponseIncidentsOptions struct {
	Total    OptionsTotal       `json:"total"`
	Hits     []PatternIncidents `json:"hits"`
	MaxScore float64            `json:"max_score"`
}

// PatternIncidents шаблон ответа
type PatternIncidents struct {
	Source datamodels.VerifiedBiZoneIRPIncident `json:"_source"`
	ServiseOption
}

//****** для объектов типа AdditionalInformation *******

// ResponseTemplateAdditionalInformation шаблон для дополнительной информации
type ResponseTemplateAdditionalInformation struct {
	Options TemplateAdditionalInformationOptions `json:"hits"`
}

// TemplateAdditionalInformationOptions шаблон опций
type TemplateAdditionalInformationOptions struct {
	Total    OptionsTotal                    `json:"total"`
	Hits     []TemplateAdditionalInformation `json:"hits"`
	MaxScore float64                         `json:"max_score"`
}

// TemplateAdditionalInformation шаблон документа
type TemplateAdditionalInformation struct {
	Source datamodels.AdditionalInformation `json:"_source"`
	ServiseOption
}

// OptionsTotal опции в результате поиска
type OptionsTotal struct {
	Relation string `json:"relation"` // отношение (==, >, <)
	Value    int    `json:"value"`    // количество найденных значений
}

// ServiseOption сервисные опции
type ServiseOption struct {
	ID    string `json:"_id"`
	Index string `json:"_index"`
}
