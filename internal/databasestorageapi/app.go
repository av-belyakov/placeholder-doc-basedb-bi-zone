package databasestorageapi

import (
	"errors"
	"net/http"

	"github.com/av-belyakov/placeholder_doc-basedb_bi.zone/interfaces"
	"github.com/prometheus/client_golang/prometheus"
)

// New настраивает новый модуль взаимодействия с API Database
func New(logger interfaces.Logger, opts ...DatabaseStorageOptions) (*DatabaseStorage, error) {
	dbs := &DatabaseStorage{
		logger:   logger,
		chInput:  make(chan SettingsChanInput),
		chOutput: make(chan SettingsChanOutput),
		settings: settings{
			maxGetDocumentsSize: 10,
		},
	}

	for _, opt := range opts {
		if err := opt(dbs); err != nil {
			return dbs, err
		}
	}

	return dbs, nil
}

func newEsTransportWrapper(rt http.RoundTripper, metrics *esMetrics) http.RoundTripper {
	if rt == nil {
		rt = http.DefaultTransport
	}

	esT := &esTransport{
		base:    rt,
		metrics: *metrics,
	}

	return esT
}

func newEsMetrics(reg *prometheus.Registry, constLabels prometheus.Labels) *esMetrics {
	wrapped := prometheus.WrapRegistererWith(constLabels, reg)

	metrics := esMetrics{
		// сколько активных запросов идёт в данный момент, может и расти, и падать
		inFlight: prometheus.NewGauge(
			prometheus.GaugeOpts{
				Name: "es_requests_in_flight",
				Help: "Активных запросов к Elasticsearch в данный момент времени",
			},
		),
		// запросы по типам
		requests: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "es_client_requests_total",
				Help: "HTTP-запросы к Elasticsearch по методу, нормализованному пути и коду ответа",
			},
			[]string{"method", "path", "code"},
		),
		// как долго запросы длятся, что бы считать p95/p99
		// P95 и P99 — это перцентили, которые показывают задержки в «хвосте» распределения (медленные запросы).
		// P95 — это значение, ниже которого лежит 95% замеров, а P99 — 99%.
		queryDuration: prometheus.NewHistogramVec(
			prometheus.HistogramOpts{
				Name: "es_query_duration_seconds",
				Help: "Длительность запросов к Elasticsearch",
				// поисковые запросы к ES обычно дольше SQL:
				// от ~1ms до единиц секунд
				Buckets: []float64{0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10},
			},
			[]string{"operation", "index", "status"},
		),
		backoff: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "es_backoff_seconds",
			Help:    "Суммарное время, проведённое в backoff (паузах между ретраями) для одного логического запроса",
			Buckets: []float64{.01, .025, .05, .1, .25, .5, 1, 2, 5},
		}, []string{"method", "path"}),
		//hitsTotal: prometheus.NewCounterVec(
		//	prometheus.CounterOpts{
		//		Name: "es_query_hits_total",
		//		Help: "Суммарное число найденных документов.",
		//	},
		//	[]string{"index"},
		//),
		//emptyResults: prometheus.NewCounterVec(
		//	prometheus.CounterOpts{
		//		Name: "es_query_empty_results_total",
		//		Help: "Запросов с нулём результатов.",
		//	},
		//	[]string{"index"},
		//),
		//documentsIndexed: prometheus.NewCounterVec(
		//	prometheus.CounterOpts{
		//		Name: "es_documents_indexed_total",
		//		Help: "Проиндексированных документов.",
		//	},
		//	[]string{"index", "result"}, // created / updated / failed
		//),
	}

	wrapped.MustRegister(
		metrics.backoff,
		metrics.inFlight,
		metrics.requests,
		metrics.queryDuration,
		//esT.metrics.hitsTotal,
		//esT.metrics.emptyResults,
		//esT.metrics.documentsIndexed,
	)

	return &metrics
}

// WithHost имя или ip адрес хоста API
func WithHost(v string) DatabaseStorageOptions {
	return func(dbs *DatabaseStorage) error {
		if v == "" {
			return errors.New("the value of 'host' cannot be empty")
		}

		dbs.settings.host = v

		return nil
	}
}

// WithPort порт API
func WithPort(v int) DatabaseStorageOptions {
	return func(dbs *DatabaseStorage) error {
		if v <= 0 || v > 65535 {
			return errors.New("an incorrect network port value was received")
		}

		dbs.settings.port = v

		return nil
	}
}

// WithUser имя пользователя для доступа к БД
func WithUser(v string) DatabaseStorageOptions {
	return func(dbs *DatabaseStorage) error {
		if v == "" {
			return errors.New("the value of 'user' cannot be empty")
		}

		dbs.settings.user = v

		return nil
	}
}

// WithPasswd пароль для доступа к БД
func WithPasswd(v string) DatabaseStorageOptions {
	return func(dbs *DatabaseStorage) error {
		if v == "" {
			return errors.New("the value of 'passwd' cannot be empty")
		}

		dbs.settings.passwd = v

		return nil
	}
}

// WithNameDB наименование БД
func WithNameDB(v string) DatabaseStorageOptions {
	return func(dbs *DatabaseStorage) error {
		dbs.settings.namedb = v

		return nil
	}
}

// WithStorage наименование коллекции или индекса БД
func WithStorage(v map[string]string) DatabaseStorageOptions {
	return func(dbs *DatabaseStorage) error {
		dbs.settings.storages = v

		return nil
	}
}

// WithMaxGetDocumentSize максимальное количество запрашиваемых документов (по умолчанию 10)
func WithMaxGetDocumentSize(v int) DatabaseStorageOptions {
	return func(dbs *DatabaseStorage) error {
		dbs.settings.maxGetDocumentsSize = v

		return nil
	}
}

// WithLableEnv для prometheus неизменяемое окружение (prod, stage, dev)
func WithLableEnv(v string) DatabaseStorageOptions {
	return func(dbs *DatabaseStorage) error {
		dbs.lables.env = v

		return nil
	}
}

// WithLableService для prometheus неизменяемое имя сервиса
func WithLableService(v string) DatabaseStorageOptions {
	return func(dbs *DatabaseStorage) error {
		dbs.lables.service = v

		return nil
	}
}

// WithLableCluster для prometheus неизменяемое имя кластера
func WithLableCluster(v string) DatabaseStorageOptions {
	return func(dbs *DatabaseStorage) error {
		dbs.lables.cluster = v

		return nil
	}
}
