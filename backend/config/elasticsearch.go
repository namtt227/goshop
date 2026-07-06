package config


type ElasticsearchConfig struct {
	Addresses []string
	IndexName string
}

func LoadElasticsearchConfig() ElasticsearchConfig {
	addr := getEnv("ELASTICSEARCH_URL", "http://localhost:9200")
	return ElasticsearchConfig{
		Addresses: []string{addr},
		IndexName: "products",
	}
}