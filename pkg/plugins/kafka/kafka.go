package kafka

import (
	"context"
	"fmt"
	"github.com/pmdroid/overwhelmer/pkg/core"
	"github.com/rs/zerolog/log"
	"github.com/twmb/franz-go/pkg/kgo"
	"github.com/twmb/franz-go/pkg/sasl/scram"
)

type Plugin struct {
	brokers []string
	topic   string
	client  *kgo.Client
	headers []kgo.RecordHeader
}

func NewPlugin() *Plugin {
	return &Plugin{
		headers: make([]kgo.RecordHeader, 0),
	}
}

func (k *Plugin) Name() string {
	return "kafka"
}

func (k *Plugin) Description() string {
	return "A plugin for producing messages to a Kafka topic"
}

func (k *Plugin) Configure(config map[string]interface{}) error {
	log.
		Trace().
		Interface("config", config).
		Msg("Configuring Kafka plugin")

	if brokers, ok := config["brokers"].([]interface{}); ok {
		k.brokers = make([]string, len(brokers))
		for i, broker := range brokers {
			if str, ok := broker.(string); ok {
				k.brokers[i] = str
			}
		}
	}

	if topic, ok := config["topic"].(string); ok {
		k.topic = topic
	}

	if headers, ok := config["headers"].(map[string]interface{}); ok {
		for key, value := range headers {
			if str, ok := value.(string); ok {
				k.headers = append(k.headers, kgo.RecordHeader{
					Key:   key,
					Value: []byte(str),
				})
			}
		}
	}

	opts := []kgo.Opt{
		kgo.SeedBrokers(k.brokers...),
	}

	if usernameStr, ok := config["username"].(string); ok {
		if passwordStr, ok := config["password"].(string); ok {
			opts = append(opts, kgo.SASL(scram.Auth{
				User: usernameStr,
				Pass: passwordStr,
			}.AsSha512Mechanism()))
		}
	}

	client, err := kgo.NewClient(opts...)

	if err != nil {
		log.
			Error().
			Err(err).
			Msg("Error creating Kafka client")

		return err
	}

	k.client = client
	log.
		Trace().
		Strs("brokers", k.brokers).
		Str("topic", k.topic).
		Interface("headers", k.headers).
		Msg("Configured Kafka plugin")

	return nil
}

func (k *Plugin) Execute(ctx context.Context, data []byte, workerID int) (*core.Result, error) {
	record := &kgo.Record{
		Topic:   k.topic,
		Value:   data,
		Headers: k.headers,
	}

	err := k.client.ProduceSync(ctx, record)
	result := &core.Result{
		Success:  err.FirstErr() == nil,
		Error:    err.FirstErr(),
		WorkerID: workerID,
		Duration: 0,
	}

	if err.FirstErr() != nil {
		fmt.Println(err.FirstErr())
	}

	return result, nil
}

func (k *Plugin) Cleanup(ctx context.Context) error {
	log.
		Trace().
		Msg("Cleaning up Kafka plugin")

	err := k.client.Flush(ctx)
	if err != nil {
		log.
			Error().
			Err(err).
			Msg("Error flushing Kafka client")

		return err
	}

	k.client.Close()
	return nil
}

var _ core.LoadTester = &Plugin{}
