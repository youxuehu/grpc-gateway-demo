# 安装 protoc 插件
go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2@latest

# 下载 Swagger UI 文件
mkdir -p gateway/swagger-ui
wget -O gateway/swagger-ui/swagger.tar.gz https://github.com/swagger-api/swagger-ui/archive/refs/tags/v5.9.0.tar.gz
tar -xzf gateway/swagger-ui/swagger.tar.gz -C gateway/swagger-ui --strip-components 1
rm gateway/swagger-ui/swagger.tar.gz



mkdir -p third_party/protoc-gen-openapiv2/options

# 下载 annotations.proto
curl -o third_party/protoc-gen-openapiv2/options/annotations.proto \
     https://raw.githubusercontent.com/grpc-ecosystem/grpc-gateway/main/protoc-gen-openapiv2/options/annotations.proto

# 下载 openapiv2.proto
curl -o third_party/protoc-gen-openapiv2/options/openapiv2.proto \
     https://raw.githubusercontent.com/grpc-ecosystem/grpc-gateway/main/protoc-gen-openapiv2/options/openapiv2.proto



protoc -I=./proto \
       --go_out=gen \
       --go-grpc_out=gen \
       --grpc-gateway_out=logtostderr=true:gen \
       --openapiv2_out=logtostderr=true:gen \
       hello_world.proto


go get -u \
    google.golang.org/protobuf/cmd/protoc-gen-go \
    google.golang.org/grpc/cmd/protoc-gen-go-grpc \
    github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway \
    github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2