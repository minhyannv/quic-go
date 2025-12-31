package main

import (
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
)

func main() {
	caCert, err := os.ReadFile("./certs/ca.crt")
	if err != nil {
		fmt.Printf("读取文件错误: %v\n", err)
		return
	}

	fmt.Printf("证书文件大小: %d bytes\n", len(caCert))
	fmt.Printf("证书内容前100字节: %s\n", string(caCert[:min(100, len(caCert))]))

	block, rest := pem.Decode(caCert)
	if block == nil {
		fmt.Println("错误：无法解析PEM格式")
		fmt.Printf("剩余数据: %v\n", rest)
		return
	}

	fmt.Printf("PEM块类型: %s\n", block.Type)
	fmt.Printf("PEM头部: %v\n", block.Headers)

	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		fmt.Printf("解析证书错误: %v\n", err)
		return
	}

	fmt.Printf("证书主题: %s\n", cert.Subject)
	fmt.Printf("是否CA证书: %v\n", cert.IsCA)
	fmt.Printf("基本约束: %v\n", cert.BasicConstraintsValid)

	pool := x509.NewCertPool()
	if pool.AppendCertsFromPEM(caCert) {
		fmt.Println("成功添加到证书池")
	} else {
		fmt.Println("无法添加到证书池")
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
