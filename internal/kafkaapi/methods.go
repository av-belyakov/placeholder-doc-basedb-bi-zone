package kafkaapi

import (
	"cmp"
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"log"
	"maps"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/segmentio/kafka-go"
	"github.com/segmentio/kafka-go/sasl/plain"
	"github.com/segmentio/kafka-go/sasl/scram"

	"github.com/av-belyakov/placeholder_doc-basedb_bi.zone/constants"
)

// StartConsumer инициализирует новый модуль-потребитель Kafka,
// при инициализации возращается канал для взаимодействия с модулем, все запросы к модулю выполняются через него
func (api *kafkaApiModule) StartConsumer(ctx context.Context) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}

	var topics []string

	mapTopics := maps.Values(api.topics)
	for topic := range mapTopics {
		topics = append(topics, topic)
	}

	dialer := &kafka.Dialer{
		//ClientID: fmt.Sprintf("test-group-%s", uuid.New().String()), // изменение ClientID на произвольный к сожалению не стимулирует kafka отправлять сообщения повторно
		ClientID:  cmp.Or(api.settings.clientId, "placeholder-doc-basedb-bizone"),
		Timeout:   10 * time.Second,
		DualStack: true, // использовать или IPv4 или IPv6
	}

	if strings.ToUpper(api.settings.saslMechanism) != "ANONYMOUS" {
		tlsCfg, err := api.createTLSConfig()
		if err != nil {
			return err
		}

		dialer.TLS = tlsCfg
	}

	switch strings.ToUpper(api.settings.saslMechanism) {
	case "PLAIN":
		dialer.SASLMechanism = plain.Mechanism{
			Username: api.settings.sslUsername,
			Password: api.settings.sslPassword,
		}

	case "SCRAM-SHA-256", "SCRAM-SHA-512":
		mechanism, err := scram.Mechanism(scram.SHA512, api.settings.sslUsername, api.settings.sslPassword)
		if err != nil {
			return err
		}

		dialer.SASLMechanism = mechanism
	}

	kafkaReaderCfg := kafka.ReaderConfig{
		Brokers: []string{fmt.Sprintf("%s:%d", api.settings.host, api.settings.port)},
		// параметр 'StartOffset' не работает, для тестов лучше менять GroupId на произвольный
		GroupID:     api.settings.groupId,
		GroupTopics: topics,
		Dialer:      dialer,
		// ниже параметр только для тестов, он сообщает Kafka что потребитель готов принимать
		// все данные повторно, с самого начала
		//StartOffset: kafka.FirstOffset,

		// инициализация записи логов соединения, лучше использовать только для отладки
		//Logger: kafka.LoggerFunc(func(msg string, a ...any) {
		//	api.logger.Send("info", fmt.Sprintf(msg, a...))
		//}), // logFunc запись информационных логов
		//ErrorLogger: kafka.LoggerFunc(func(msg string, a ...any) {
		//	api.logger.Send("error", fmt.Sprintf(msg, a...))
		//}), // logFuncErr запись логов ош
	}

	if err := kafkaReaderCfg.Validate(); err != nil {
		return err
	}

	api.consumer = kafka.NewReader(kafkaReaderCfg)

	api.wg.Add(1)
	//обработчик подписок
	go api.topicsHandler(ctx)

	api.logger.Send("info", fmt.Sprintf("start kafka consumer clientId '%s', groupId '%s'", dialer.ClientID, kafkaReaderCfg.GroupID))

	return nil
}

func (api *kafkaApiModule) StopConsumer(ctx context.Context) error {
	var err error

	api.stopOnce.Do(func() {
		log.Printf("%vkafka consumer stopped%v\n", constants.Ansi_Dark_Red, constants.Ansi_Reset)

		done := make(chan struct{})
		go func() {
			api.wg.Wait()
			close(done)
		}()

		if api.consumer != nil {
			if err := api.consumer.Close(); err != nil {
				err = fmt.Errorf("consumer Kafka closure error: %w", err)
			}
		}

		select {
		case <-done:
			log.Println("kafka consumer was successfully stopped")

		case <-ctx.Done():
			err = ctx.Err()

		}

		close(api.chFromModule)
	})

	return err
}

// GetChannelFromModule канал для приёма данных из модуля
func (api *kafkaApiModule) GetChannelFromModule() <-chan SettingsChanOutput {
	return api.chFromModule
}

// GetChannelToModule канал для передачи данных в модуль
func (api *kafkaApiModule) GetChannelToModule() chan<- SettingsChanInput {
	return api.chToModule
}

// GetConsumer потребитель для kafka
func (api *kafkaApiModule) GetConsumer() *kafka.Reader {
	return api.consumer
}

// GetTopics топики Kafka
func (api *kafkaApiModule) GetTopics() map[string]string {
	return api.topics
}

// createTLSConfig создает TLS конфигурацию
func (api *kafkaApiModule) createTLSConfig() (*tls.Config, error) {
	cfg := &tls.Config{
		MinVersion:         tls.VersionTLS13,
		ServerName:         api.settings.sslServerName,
		InsecureSkipVerify: true,
	}

	if api.settings.sslCeFile != "" {
		caCert, err := os.ReadFile(api.settings.sslCertFile)
		if err != nil {
			return cfg, fmt.Errorf("reading CA: %w", err)
		}

		caCertPool := x509.NewCertPool()
		if !caCertPool.AppendCertsFromPEM(caCert) {
			return cfg, fmt.Errorf("parsing CA")
		}

		cfg.RootCAs = caCertPool
	}

	if api.settings.sslCertFile != "" && api.settings.sslKeyFile != "" {
		cert, err := tls.LoadX509KeyPair(api.settings.sslCertFile, api.settings.sslKeyFile)
		if err != nil {
			return nil, fmt.Errorf("failed to load client certificate: %w", err)
		}

		cfg.Certificates = []tls.Certificate{cert}
	}

	return cfg, nil
}

func (api *kafkaApiModule) updateStats() {
	s := api.consumer.Stats()

	// счётчики — дельты, поэтому Add
	api.consumerStats.KafkaFetches.Add(float64(s.Fetches))
	metrics.KafkaMessages.Add(float64(s.Messages))
	metrics.KafkaBytes.Add(float64(s.Bytes))
	metrics.KafkaErrors.Add(float64(s.Errors))
	metrics.KafkaTimeouts.Add(float64(s.Timeouts))
	metrics.KafkaRebalances.Add(float64(s.Rebalances))

	// тайминги — как gauge по агрегатам
	metrics.KafkaDialTimeAvg.WithLabelValues(s.Topic).Set(s.DialTime.Avg.Seconds())
	metrics.KafkaReadTimeAvg.WithLabelValues(s.Topic).Set(s.ReadTime.Avg.Seconds())
	metrics.KafkaReadTimeP99.WithLabelValues(s.Topic).Set(s.ReadTime.P99.Seconds())

	// состояние reader'а
	metrics.KafkaReaderOffset.WithLabelValues(s.Topic).Set(float64(s.Offset))
	metrics.KafkaReaderLag.WithLabelValues(s.Topic).Set(float64(s.Lag))
}

func (api *kafkaApiModule) updateLag(ctx context.Context) {
	res, err := client.ReadLag(ctx, &kafka.ReadLagRequest{
		Topic:   c.topic,
		GroupID: c.group, // лаг будет считан от закоммиченных оффсетов группы
	})
	if err != nil {
		log.Printf("read lag: %v", err)
		return
	}

	for _, l := range res.Lags {
		p := strconv.Itoa(l.Partition)
		metrics.PartitionHighWatermark.WithLabelValues(l.Topic, p).Set(float64(l.End))
		metrics.PartitionCommitted.WithLabelValues(l.Topic, p).Set(float64(l.Commit))
		metrics.ConsumerLag.WithLabelValues(l.Topic, p, c.group).Set(float64(l.Lag))
	}
}

// updateLag запрашивает high watermark у брокера и считает lag
func (api *kafkaApiModule) updateLag(ctx context.Context) {
	rs := api.consumer.Stats()

	for pid, p := range readerStats.Partitions {
		topic := p.Topic
		partitionStr := strconv.Itoa(pid)

		// HighWatermark — последняя доступная позиция на брокере
		api.metrics.partitionHighWatermark.
			WithLabelValues(topic, partitionStr).
			Set(float64(p.HighWatermark))

		// Committed — последний закоммиченный оффсет
		api.metrics.consumerLag.
			WithLabelValues(topic, partitionStr, api.settings.groupId).
			Set(float64(p.Lag)) // можно брать напрямую из p.Lag
	}
}
