package models

import "time"

type ServerConfig struct {
	Addr           string
	ReadTimeout    time.Duration
	WriteTimeout   time.Duration
	MaxHeaderBytes int
}

type RdbConfig struct {
	Host     string
	Port     string
	Password string
	Db       int
}

type DBConfig struct {
	Host     string
	Port     int
	DbName   string
	User     string
	Password string
}

type NJConfig struct {
	Host     string
	Port     string
	Username string
	Password string
}

// Kafka configure
type KafkaConfig struct {
	Producer KProducerConfig
	Consumer KConsumerConfig
	Cluster  KClusterConfig
}

type KClusterConfig struct {
	Host string
	Port string
}

type KTopicConfig struct {
	Name              string
	Partition         int
	ReplicationFactor int
	Retention         time.Duration
}

type KProducerConfig struct {
	MaxBatchSize     int64
	WaitingDuration  int
	TransanctionalID string
	ClientID         string
}

type KConsumerConfig struct {
	ClientID      string
	ConsumerGroup string
	ConsumeTopic  []string
	MaxPollRecord int
}
