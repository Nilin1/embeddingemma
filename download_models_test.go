package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

func TestDownloadModel(t *testing.T) {
	// 指定下载目录
	downloadDir := "./models"

	// 确保目录存在
	if err := os.MkdirAll(downloadDir, os.ModePerm); err != nil {
		fmt.Printf("Failed to create directory %s: %v\n", downloadDir, err)
		return
	}

	// 文件列表
	files := map[string]string{
		"model.onnx":      "https://huggingface.co/onnx-community/embeddinggemma-300m-ONNX/resolve/main/onnx/model.onnx",
		"model.onnx_data": "https://huggingface.co/onnx-community/embeddinggemma-300m-ONNX/resolve/main/onnx/model.onnx_data",
		"tokenizer.model": "https://huggingface.co/onnx-community/embeddinggemma-300m-ONNX/resolve/main/tokenizer.model",
	}

	for fileName, url := range files {
		filePath := filepath.Join(downloadDir, fileName)

		if _, err := os.Stat(filePath); err == nil {
			fmt.Printf("File %s already exists, skipping.\n", filePath)
			continue
		}

		fmt.Printf("Downloading %s...\n", fileName)
		if err := downloadFile(url, filePath); err != nil {
			fmt.Printf("Failed to download %s: %v\n", fileName, err)
			return
		}
		fmt.Printf("Downloaded %s successfully.\n", filePath)
	}

	fmt.Println("All files downloaded successfully!")
}

func downloadFile(url, dest string) error {
	// 创建文件
	out, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer out.Close()

	// 发送 GET 请求
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("bad status: %s", resp.Status)
	}

	// 写入文件
	_, err = io.Copy(out, resp.Body)
	return err
}
