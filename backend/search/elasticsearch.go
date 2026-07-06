package search

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"github.com/elastic/go-elasticsearch/v8"
	"goshop/backend/config"
	"goshop/backend/models"
)

type Client struct {
	es        *elasticsearch.Client
	indexName string
}

func NewClient(cfg config.ElasticsearchConfig) *Client {
	es, err := elasticsearch.NewClient(elasticsearch.Config{
		Addresses: cfg.Addresses,
	})
	if err != nil {
		log.Printf("Elasticsearch unavailable, search disabled: %v", err)
		return nil
	}

	// Kiểm tra kết nối
	res, err := es.Info()
	if err != nil {
		log.Printf("Elasticsearch unavailable, search disabled: %v", err)
		return nil
	}
	defer res.Body.Close()

	log.Println("✅ Elasticsearch connected")

	client := &Client{es: es, indexName: cfg.IndexName}
	client.ensureIndex()
	return client
}

// Tạo index với mapping phù hợp cho tìm kiếm tiếng Việt
func (c *Client) ensureIndex() {
	if c == nil || c.es == nil {
		return
	}

	res, _ := c.es.Indices.Exists([]string{c.indexName})
	if res != nil && res.StatusCode == 200 {
		return // index đã tồn tại
	}

	mapping := `{
		"settings": {
			"analysis": {
				"analyzer": {
					"vietnamese_analyzer": {
						"type": "custom",
						"tokenizer": "standard",
						"filter": ["lowercase", "asciifolding"]
					}
				}
			}
		},
		"mappings": {
			"properties": {
				"id":          { "type": "integer" },
				"name":        { "type": "text", "analyzer": "vietnamese_analyzer" },
				"description": { "type": "text", "analyzer": "vietnamese_analyzer" },
				"price":       { "type": "float" },
				"stock":       { "type": "integer" },
				"category_id": { "type": "integer" },
				"image_url":   { "type": "keyword" }
			}
		}
	}`

	req := strings.NewReader(mapping)
	createRes, err := c.es.Indices.Create(c.indexName, c.es.Indices.Create.WithBody(req))
	if err != nil {
		log.Printf("Elasticsearch: failed to create index: %v", err)
		return
	}
	defer createRes.Body.Close()
	log.Println("✅ Elasticsearch index 'products' created")
}

// IndexProduct — thêm hoặc cập nhật 1 sản phẩm vào Elasticsearch
func (c *Client) IndexProduct(product models.Product) error {
	if c == nil || c.es == nil {
		return fmt.Errorf("elasticsearch is unavailable")
	}

	payload, err := json.Marshal(map[string]interface{}{
		"id":          product.ID,
		"name":        product.Name,
		"description": product.Description,
		"price":       product.Price,
		"stock":       product.Stock,
		"category_id": product.CategoryID,
		"image_url":   product.ImageURL,
	})
	if err != nil {
		return err
	}

	res, err := c.es.Index(
		c.indexName,
		bytes.NewReader(payload),
		c.es.Index.WithDocumentID(fmt.Sprintf("%d", product.ID)),
		c.es.Index.WithContext(context.Background()),
	)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("elasticsearch index error: %s", res.String())
	}

	return nil
}

// DeleteProduct — xóa sản phẩm khỏi Elasticsearch
func (c *Client) DeleteProduct(productID uint) error {
	if c == nil || c.es == nil {
		return fmt.Errorf("elasticsearch is unavailable")
	}

	res, err := c.es.Delete(
		c.indexName,
		fmt.Sprintf("%d", productID),
		c.es.Delete.WithContext(context.Background()),
	)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	return nil
}

// SearchProducts — tìm sản phẩm theo tên
func (c *Client) SearchProducts(query string, limit int) ([]models.Product, error) {
	if c == nil || c.es == nil {
		return nil, fmt.Errorf("elasticsearch is unavailable")
	}

	searchQuery := fmt.Sprintf(`{
		"query": {
			"multi_match": {
				"query": %q,
				"fields": ["name^3", "description"],
				"fuzziness": "AUTO"
			}
		},
		"size": %d
	}`, query, limit)

	res, err := c.es.Search(
		c.es.Search.WithContext(context.Background()),
		c.es.Search.WithIndex(c.indexName),
		c.es.Search.WithBody(strings.NewReader(searchQuery)),
	)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("elasticsearch search error: %s", res.String())
	}

	var result struct {
		Hits struct {
			Hits []struct {
				Source models.Product `json:"_source"`
			} `json:"hits"`
		} `json:"hits"`
	}

	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, err
	}

	products := make([]models.Product, 0, len(result.Hits.Hits))
	for _, hit := range result.Hits.Hits {
		products = append(products, hit.Source)
	}

	return products, nil
}
