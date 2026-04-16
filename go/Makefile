# 构建应用
build:
	go build -o openai-gemini .

# 运行应用
run:
	go run .

# 构建Docker镜像
docker-build:
	docker build -t openai-gemini .

# 运行Docker容器
docker-run:
	docker run -p 8080:8080 openai-gemini

# 使用docker-compose运行
docker-compose-up:
	docker-compose up --build

# 清理
tidy:
	go mod tidy

# 测试
test:
	go test ./...
