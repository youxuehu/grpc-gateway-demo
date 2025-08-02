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


# 生成 OpenAPI 文档
protoc -I=./proto \
  --openapiv2_out=./swagger \
  hello_world.proto



protoc -I=./proto \
       --go_out=gen \
       --go-grpc_out=gen \
       --grpc-gateway_out=logtostderr=true:gen \
       --openapiv2_out=logtostderr=true:gen \
       hello_world.proto