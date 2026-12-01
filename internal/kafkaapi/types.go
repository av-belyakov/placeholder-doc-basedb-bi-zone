package kafkaapi

import (
	"sync"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/segmentio/kafka-go"

	"github.com/av-belyakov/placeholder_doc-basedb_bi.zone/interfaces"
)

// kafkaApiModule настройки для API Kafka
type kafkaApiModule struct {
	topics        map[string]string
	settings      kafkaApiSettings
	consumerStats consumerStats
	//metrics      metrics
	logger       interfaces.Logger
	consumer     *kafka.Reader
	stopOnce     sync.Once
	wg           sync.WaitGroup
	chFromModule chan SettingsChanOutput
	chToModule   chan SettingsChanInput
}

type kafkaApiSettings struct {
	nameRegionalObject string
	command            string
	groupId            string
	clientId           string
	saslMechanism      string
	sslUsername        string
	sslPassword        string
	sslCeFile          string
	sslCertFile        string
	sslKeyFile         string
	sslServerName      string
	host               string
	port               int
	cachettl           int
}

// KafkaApiOptions функциональные опции
type KafkaApiOptions func(*kafkaApiModule) error

// SettingsChanOutput канал вывода данных из модуля
type SettingsChanOutput struct {
	Data        []byte
	TaskId      string
	SubjectType string
}

// SettingsChanInput канал для приема данных в модуль
type SettingsChanInput struct {
	Data    []byte
	Command string
	TaskId  string
	CaseId  string
	RootId  string
}

type metrics struct {
	consumerLag            *prometheus.GaugeVec
	consumedBytes          *prometheus.CounterVec //+
	messagesConsumed       *prometheus.CounterVec //+
	partitionHighWatermark *prometheus.GaugeVec
	consumeErrors          prometheus.Counter   //+
	processingDuration     prometheus.Histogram //+
}

type consumerStats struct {
	// Счётчики — дельты с прошлого вызова Stats()
	Dials      int64 // установленные соединения
	Fetches    int64 // запросы fetch к брокеру
	Messages   int64 // прочитанные сообщения
	Bytes      int64 // прочитанные байты
	Rebalances int64 // ребалансы группы
	Timeouts   int64
	Errors     int64

	// Тайминги — у каждого есть Avg, Max, P50..P99
	//DialTime DurationStats // kafka.reader.dial.seconds
	//ReadTime DurationStats // kafka.reader.read.seconds
	//WaitTime DurationStats // kafka.reader.wait.seconds

	// Сводные по батчам: средний размер батча (шт) и байты
	//FetchSize  SummaryStats
	//FetchBytes SummaryStats

	// Gauge — текущие значения
	Offset int64 // текущий оффсет; при GroupID — закоммиченный оффсет группы
	Lag    int64 // лаг; обновляется в фоне с интервалом ReadLagInterval

	// Теги (лейблы)
	Topic     string
	Partition string // строка; при GroupID будет "-1"
}
