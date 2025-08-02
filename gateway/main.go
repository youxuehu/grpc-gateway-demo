package main

import (
	"context"
	"log"
	"net/http"
	"path/filepath"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	pb "github.com/youxuehu/grpc-gateway-demo/gen"
	"google.golang.org/grpc"
)

func serveSwaggerUI(mux *http.ServeMux) {
	// 提供 Swagger UI 静态文件
	swaggerDir := filepath.Join("gateway", "swagger-ui")
	fs := http.FileServer(http.Dir(swaggerDir))
	mux.Handle("/swagger/", http.StripPrefix("/swagger/", fs))

	// 提供生成的 Swagger JSON
	mux.HandleFunc("/swagger.json", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, filepath.Join("gen", "hello_world.swagger.json"))
	})
}

func main() {
	ctx := context.Background()
	gwMux := runtime.NewServeMux()

	// 注册 gRPC 网关端点
	err := pb.RegisterGreeterHandlerFromEndpoint(
		ctx,
		gwMux,
		"localhost:9999",
		[]grpc.DialOption{grpc.WithInsecure()},
	)
	if err != nil {
		log.Fatalf("Failed to register gateway: %v", err)
	}

	// 创建主路由
	mux := http.NewServeMux()
	
	// 添加 Swagger UI 支持
	serveSwaggerUI(mux)
	
	// 注册网关路由（放在后面）
	// 删除单独的根路径注册，整合到下面的处理函数中
	
	// 整合后的根路径处理函数
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// 根路径重定向到 Swagger UI
		if r.URL.Path == "/" {
			http.Redirect(w, r, "/swagger/", http.StatusFound)
			return
		}
		
		// 其他请求交给网关处理
		gwMux.ServeHTTP(w, r)
	})

	log.Printf("HTTP server listening on :8080")
	log.Printf("Swagger UI available at http://localhost:8080/swagger/")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}