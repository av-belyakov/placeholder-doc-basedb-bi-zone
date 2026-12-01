package kafkaapi

import (
	"errors"

	"github.com/av-belyakov/placeholder_doc-basedb_bi.zone/interfaces"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// New настраивает модуль взаимодействия с API Kafka
func New(reg prometheus.Registerer, logger interfaces.Logger, opts ...KafkaApiOptions) (*kafkaApiModule, error) {
	api := &kafkaApiModule{
		metrics: *newMetrics(reg),
		logger:  logger,
		settings: kafkaApiSettings{
			cachettl: 15,
		},
		chFromModule: make(chan SettingsChanOutput),
		chToModule:   make(chan SettingsChanInput),
	}

	for _, opt := range opts {
		if err := opt(api); err != nil {
			return api, err
		}
	}

	return api, nil
}

//func newReadWrapper(r *kafka.Reader, reg prometheus.Registerer) *readWrapper {
//	return &readWrapper{
//		reader:  r,
//		metrics: *newMetrics(reg),
//	}
//}

func newMetrics(reg prometheus.Registerer) *metrics {
	metrics := metrics{
		// главный индикатор: растёт → консюмер не успевает
		consumerLag: promauto.NewGaugeVec(prometheus.GaugeOpts{
			Name: "consumer_lag",
			Help: "Задержки при приёме (last offset - committed offset)",
		}, []string{"topic", "partition", "group"}),
		messagesConsumed: promauto.NewCounterVec(prometheus.CounterOpts{
			Name: "consumer_messages_total",
			Help: "Общее количество полученных сообщений",
		}, []string{"topic", "partition"}),
		consumedBytes: promauto.NewCounterVec(prometheus.CounterOpts{
			Name: "consumer_bytes_total",
			Help: "Всего байт полученно",
		}, []string{"topic"}),
		consumeErrors: promauto.NewCounter(prometheus.CounterOpts{
			Name: "consumer_errors_total",
			Help: "Количество ошибок полученных при приёме",
		}),
		processingDuration: promauto.NewHistogram(prometheus.HistogramOpts{
			Name:    "consumer_processing_seconds",
			Help:    "Время обработки сообщения",
			Buckets: prometheus.ExponentialBuckets(0.001, 2, 10),
		}),
		partitionHighWatermark: promauto.NewGaugeVec(prometheus.GaugeOpts{
			Name: "consumer_partition_highwatermark",
			Help: "Последнее смещение доступное у брокера сообщений",
		}, []string{"topic", "partition"}),
	}

	reg.MustRegister(
		metrics.messagesConsumed,
		metrics.consumedBytes,
		metrics.consumeErrors,
		metrics.processingDuration,
		metrics.consumerLag,
		metrics.partitionHighWatermark,
	)

	return &metrics
}

// WithHost имя или ip адрес хоста API
func WithHost(v string) KafkaApiOptions {
	return func(api *kafkaApiModule) error {
		if v == "" {
			return errors.New("the value of 'host' cannot be empty")
		}

		api.settings.host = v

		return nil
	}
}

// WithPort порт API
func WithPort(v int) KafkaApiOptions {
	return func(api *kafkaApiModule) error {
		if v <= 0 || v > 65535 {
			return errors.New("an incorrect network port value was received")
		}

		api.settings.port = v

		return nil
	}
}

// WithCacheTTL время жизни для кэша хранящего функции-обработчики запросов к модулю
func WithCacheTTL(v int) KafkaApiOptions {
	return func(api *kafkaApiModule) error {
		if v <= 10 || v > 86400 {
			return errors.New("the lifetime of a cache entry should be between 10 and 86400 seconds")
		}

		api.settings.cachettl = v

		return nil
	}
}

// WithNameRegionalObject наименование которое будет отображатся в статистике
func WithNameRegionalObject(v string) KafkaApiOptions {
	return func(api *kafkaApiModule) error {
		api.settings.nameRegionalObject = v

		return nil
	}
}

// WithGroupId GroupId потребителя Kafka
func WithGroupId(v string) KafkaApiOptions {
	return func(api *kafkaApiModule) error {
		api.settings.groupId = v

		return nil
	}
}

// WithClientId имя потребителя Kafka
func WithClientId(v string) KafkaApiOptions {
	return func(api *kafkaApiModule) error {
		api.settings.clientId = v

		return nil
	}
}

// WithTopicsSubscription 'слушатель' разных топиков
func WithTopicsSubscription(v map[string]string) KafkaApiOptions {
	return func(api *kafkaApiModule) error {
		if len(v) == 0 {
			return errors.New("the value of 'topics' cannot be empty")
		}

		api.topics = v

		return nil
	}
}

// WithSASLMechanism SASL механизм передачи секретов
func WithSASLMechanism(v string) KafkaApiOptions {
	return func(api *kafkaApiModule) error {
		api.settings.saslMechanism = v

		return nil
	}
}

// WithSSLUserName имя клиента
func WithSSLUserName(v string) KafkaApiOptions {
	return func(api *kafkaApiModule) error {
		api.settings.sslUsername = v

		return nil
	}
}

// WithSSLPassword пароль для доступа к Kafka
func WithSSLPassword(v string) KafkaApiOptions {
	return func(api *kafkaApiModule) error {
		api.settings.sslPassword = v

		return nil
	}
}

// WithSSLCeFile файл ca.crt или truststore.jks хранилище набора корневых центров сертификации, которые клиенты используют при проверке сертификатов сервера
func WithSSLCeFile(v string) KafkaApiOptions {
	return func(api *kafkaApiModule) error {
		api.settings.sslCeFile = v

		return nil
	}
}

// WithSSLCertFile открытый сертификат клиента
func WithSSLCertFile(v string) KafkaApiOptions {
	return func(api *kafkaApiModule) error {
		api.settings.sslCertFile = v

		return nil
	}
}

// WithSSLKeyFile закрытый ключ для сертификата клиента
func WithSSLKeyFile(v string) KafkaApiOptions {
	return func(api *kafkaApiModule) error {
		api.settings.sslKeyFile = v

		return nil
	}
}

// WithSSLServerName имя сервера kafka указанное в сертификате клиента
func WithSSLServerName(v string) KafkaApiOptions {
	return func(api *kafkaApiModule) error {
		api.settings.sslServerName = v

		return nil
	}
}
