package config

import (
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Redis    RedisConfig
	Kafka    KafkaConfig
	JWT      JWTConfig
	MinIO    MinIOConfig
	GRPC     GRPCConfig
}

type ServerConfig struct {
	Port string
	Mode string // gin mode: debug, release, test
}

type DatabaseConfig struct {
	DSN string
}

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

type KafkaConfig struct {
	Brokers                  []string
	GenerateRequestTopic     string
	GenerateResponseTopic    string
	ExtractRequestTopic      string
	ExtractResponseTopic     string
	ConsumerGroupID          string
}

type JWTConfig struct {
	Secret              string
	AccessTokenTTLMin   int
	RefreshTokenTTLDays int
}

type MinIOConfig struct {
	Endpoint        string
	AccessKeyID     string
	SecretAccessKey string
	UseSSL          bool
	Bucket          string
	PresignExpirySec int
}

type GRPCConfig struct {
	MLServiceAddr  string
	ServerPort     string // port the Go gRPC server listens on (Flutter connects here)
}

func Load() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./backend")

	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// Defaults
	viper.SetDefault("server.port", "8080")
	viper.SetDefault("server.mode", "debug")
	viper.SetDefault("database.dsn", "host=localhost user=sigma password=sigma dbname=sigmacards port=5432 sslmode=disable TimeZone=UTC")
	viper.SetDefault("redis.addr", "localhost:6379")
	viper.SetDefault("redis.password", "sigma")
	viper.SetDefault("redis.db", 0)
	viper.SetDefault("kafka.brokers", []string{"localhost:9092"})
	viper.SetDefault("kafka.generateRequestTopic", "ml.cards.generate.request")
	viper.SetDefault("kafka.generateResponseTopic", "ml.cards.generate.response")
	viper.SetDefault("kafka.extractRequestTopic", "ml.cards.extract.request")
	viper.SetDefault("kafka.extractResponseTopic", "ml.cards.extract.response")
	viper.SetDefault("kafka.consumerGroupID", "sigmacards-backend")
	viper.SetDefault("jwt.secret", "supersecretkey-change-in-production")
	viper.SetDefault("jwt.accessTokenTTLMin", 15)
	viper.SetDefault("jwt.refreshTokenTTLDays", 30)
	viper.SetDefault("minio.endpoint", "localhost:9000")
	viper.SetDefault("minio.accessKeyID", "minioadmin")
	viper.SetDefault("minio.secretAccessKey", "minioadmin")
	viper.SetDefault("minio.useSSL", false)
	viper.SetDefault("minio.bucket", "sigmacards")
	viper.SetDefault("minio.presignExpirySec", 3600)
	viper.SetDefault("grpc.mlServiceAddr", "localhost:50051")
	viper.SetDefault("grpc.serverPort", ":50052")

	_ = viper.ReadInConfig()

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	// Allow env override for kafka brokers
	if brokerEnv := viper.GetString("KAFKA_BROKERS"); brokerEnv != "" {
		cfg.Kafka.Brokers = strings.Split(brokerEnv, ",")
	}

	return &cfg, nil
}
