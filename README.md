
# 安装 protoc (v3.15+)
brew install protobuf  # macOS
# 或从 https://github.com/protocolbuffers/protobuf/releases 下载

# 安装必要的 Go 插件
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@latest



grpc-gateway-demo/
├── gen/                          # 生成的代码
├── proto/
│   ├── hello_world.proto         # Proto 定义
│   └── google/
│       └── api/
│           ├── annotations.proto # 从 googleapis 复制
│           └── http.proto
├── server/
│   └── main.go                   # gRPC 服务实现
└── gateway/
    └── main.go                   # 网关入口


syntax = "proto3";

package hello_world;
option go_package = "github.com/yourusername/grpc-gateway-demo/gen";

import "google/api/annotations.proto";

service Greeter {
  rpc SayHello (HelloRequest) returns (HelloReply) {
    option (google.api.http) = {
      post: "/v1/hello"
      body: "*"
    };
  }
}

message HelloRequest {
  string name = 1;
}

message HelloReply {
  string message = 1;
}




# 生成 gRPC 代码
protoc -I=./proto \
  --go_out=./gen \
  --go_opt=paths=source_relative \
  --go-grpc_out=./gen \
  --go-grpc_opt=paths=source_relative \
  hello_world.proto

# 生成 gRPC-Gateway 代码
protoc -I=./proto \
  --grpc-gateway_out=./gen \
  --grpc-gateway_opt=logtostderr=true \
  --grpc-gateway_opt=paths=source_relative \
  hello_world.proto



server/main.go



package main

import (
	"context"
	"log"
	"net"

	pb "github.com/yourusername/grpc-gateway-demo/gen"
	"google.golang.org/grpc"
)

const port = ":50051"

type server struct {
	pb.UnimplementedGreeterServer
}

func (s *server) SayHello(ctx context.Context, req *pb.HelloRequest) (*pb.HelloReply, error) {
	return &pb.HelloReply{Message: "Hello " + req.GetName()}, nil
}

func main() {
	lis, err := net.Listen("tcp", port)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterGreeterServer(s, &server{})
	log.Printf("gRPC server listening on %s", port)
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}


gateway/main.go



package main

import (
	"context"
	"log"
	"net/http"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	pb "github.com/yourusername/grpc-gateway-demo/gen"
	"google.golang.org/grpc"
)

func main() {
	ctx := context.Background()
	mux := runtime.NewServeMux()

	// 注册 gRPC 网关端点
	err := pb.RegisterGreeterHandlerFromEndpoint(
		ctx,
		mux,
		"localhost:50051", // gRPC 服务地址
		[]grpc.DialOption{grpc.WithInsecure()},
	)
	if err != nil {
		log.Fatalf("Failed to register gateway: %v", err)
	}

	log.Printf("HTTP server listening on :8080")
	http.ListenAndServe(":8080", mux)
}



# 启动 gRPC 服务
go run server/main.go

# 启动网关 (新终端)
go run gateway/main.go



# 发送 HTTP 请求
curl -X POST http://localhost:8080/v1/hello \
  -H "Content-Type: application/json" \
  -d '{"name": "World"}'

# 预期响应
{"message":"Hello World"}



option (google.api.http) = {
  post: "/v1/hello"  // HTTP 路径
  body: "*"          // 使用整个请求体
};




HTTP Client → [gRPC-Gateway] → [gRPC Server]
(JSON over HTTP)    ↓转换      (Protobuf over gRPC)



get: "/v1/users/{user_id}/posts/{post_id}"




Swagger 文档生成：
# 安装插件
go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2@latest

# 生成 OpenAPI 文档
protoc -I=./proto \
  --openapiv2_out=./swagger \
  hello_world.proto


