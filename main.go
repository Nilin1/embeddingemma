package main

import (
	"embeddingemma/internal/embedding"
	"embeddingemma/internal/tokenizer"
	"log"
)

func main() {
	protoFile := "models/tokenizer.model"
	// 初始化 codec
	textCodec, err := tokenizer.NewProcessor(protoFile)
	if err != nil {
		log.Fatalf("Failed to initialize text codec: %v", err)
	}
	// 编码 text → ids
	ids := textCodec.Encode("Hello, world!")

	Config := embedding.DefaultConfig()
	embedService := embedding.NewService(Config)
	// 生成 embeddings
	emb, err := embedService.Generate(ids)
	if err != nil {
		log.Fatalf("Failed to generate embeddings: %v", err)
	}
	log.Printf("Embeddings: %v", emb)
}
