package queue

import (
	"context"
	"errors"
	"github.com/ashwinyue/monster/pkg/log"
	genericoptions "github.com/ashwinyue/monster/pkg/options"
	util "github.com/ashwinyue/monster/pkg/util/waitgroup"
	"github.com/segmentio/kafka-go"
	"github.com/zeromicro/go-zero/core/logx"
	"io"
)

type ConsumeHandler interface {
	Consume(val any) error
}

type KQueue struct {
	consumer         *kafka.Reader
	handler          ConsumeHandler
	producerRoutines util.WaitGroupWrapper
	consumerRoutines util.WaitGroupWrapper
	forceCommit      bool
	channel          chan kafka.Message
	processors       int
	consumers        int
}

func NewKQueue(kafkaOptions *genericoptions.KafkaOptions, handler ConsumeHandler) (*KQueue, error) {
	r := kafka.ReaderConfig{
		Brokers:           kafkaOptions.Brokers,
		Topic:             kafkaOptions.Topic,
		GroupID:           kafkaOptions.ReaderOptions.GroupID,
		QueueCapacity:     kafkaOptions.ReaderOptions.QueueCapacity,
		MinBytes:          kafkaOptions.ReaderOptions.MinBytes,
		MaxBytes:          kafkaOptions.ReaderOptions.MaxBytes,
		MaxWait:           kafkaOptions.ReaderOptions.MaxWait,
		ReadBatchTimeout:  kafkaOptions.ReaderOptions.ReadBatchTimeout,
		HeartbeatInterval: kafkaOptions.ReaderOptions.HeartbeatInterval,
		CommitInterval:    kafkaOptions.ReaderOptions.CommitInterval,
		RebalanceTimeout:  kafkaOptions.ReaderOptions.RebalanceTimeout,
		StartOffset:       kafkaOptions.ReaderOptions.StartOffset,
		MaxAttempts:       kafkaOptions.ReaderOptions.MaxAttempts,
	}

	sink := &KQueue{
		consumer:    kafka.NewReader(r),
		handler:     handler,
		channel:     make(chan kafka.Message),
		forceCommit: kafkaOptions.ForceCommit,
		processors:  kafkaOptions.Processors,
		consumers:   kafkaOptions.Consumers,
	}

	return sink, nil
}

func (c *KQueue) Start() {
	// Start the worker pools synchronously so their WaitGroup counters are
	// registered before Wait is called. Launching them in goroutines raced
	// with producerRoutines.Wait: Wait could observe a zero counter, close
	// c.channel early, and panic the producers with "send on closed channel".
	c.startConsumers()
	c.startProducers()

	c.producerRoutines.Wait()
	close(c.channel)
	c.consumerRoutines.Wait()
}

func (c *KQueue) Stop() {
	if err := c.consumer.Close(); err != nil {
		log.Errorf("Failed to close kafka reader: %v", err)
	}
}
func (c *KQueue) startProducers() {
	for range c.consumers {
		c.producerRoutines.Wrap(func() {
			for {
				msg, err := c.consumer.FetchMessage(context.Background())
				// io.EOF means consumer closed
				// io.ErrClosedPipe means committing messages on the consumer,
				// kafka will refire the messages on uncommitted messages, ignore
				if errors.Is(err, io.EOF) || errors.Is(err, io.ErrClosedPipe) {
					return
				}

				if err != nil {
					logx.Errorf("Error on reading message, %q", err.Error())
					continue
				}
				c.channel <- msg
			}
		})
	}
}

func (c *KQueue) startConsumers() {
	for range c.processors {
		c.consumerRoutines.Wrap(func() {
			for msg := range c.channel {
				if err := c.handler.Consume(msg); err != nil {
					log.Errorf("consume: %s, error: %v", string(msg.Value), err)
					if !c.forceCommit {
						continue
					}
				}

				if err := c.consumer.CommitMessages(context.Background(), msg); err != nil {
					log.Errorf("commit failed, error: %v", err)
				}
			}
		})
	}
}
