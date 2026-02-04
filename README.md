# API Box Server

一个基于 Gin 框架的简易 API 服务，用于测试 APISIX 网关的路由转发功能。

## 功能特性

- ✅ 健康检查端点
- ✅ RESTful API 端点（用户和产品管理）
- ✅ 支持多个 API 版本（v1, v2）
- ✅ CORS 支持
- ✅ 详细的请求信息返回（便于测试网关转发）
- ✅ 清晰的分层架构，易于维护和扩展

## 项目结构

```
apibox_server/
├── main.go                 # 应用入口文件
├── config/                 # 配置管理
│   └── config.go          # 配置加载
├── models/                 # 数据模型
│   ├── response.go        # 统一响应结构
│   ├── user.go            # 用户模型
│   └── product.go         # 产品模型
├── middleware/             # 中间件
│   ├── cors.go            # CORS 中间件
│   └── logger.go          # 日志中间件
├── handlers/               # 请求处理器
│   ├── common.go          # 通用处理器（健康检查、根路径、测试）
│   ├── v1/                # API v1 处理器
│   │   ├── info.go        # 信息接口
│   │   └── users.go       # 用户相关接口
│   └── v2/                # API v2 处理器
│       ├── info.go        # 信息接口
│       └── products.go    # 产品相关接口
└── routes/                 # 路由配置
    └── routes.go          # 路由设置
```

## 快速开始

### 本地运行

1. 安装依赖：
```bash
go mod download
```

2. 运行服务：
```bash
go run main.go
```

服务默认运行在 `http://localhost:8080`

### 使用环境变量配置端口

```bash
PORT=9090 go run main.go
```

### 编译并运行

```bash
# 编译
go build -o apibox_server main.go

# 运行
./apibox_server

# 或指定端口
PORT=9090 ./apibox_server
```

## API 端点

### 健康检查
- `GET /health` - 服务健康检查

### 根路径
- `GET /` - 获取服务信息和可用端点列表

### API v1

- `GET /api/v1/info` - 获取服务信息
- `GET /api/v1/users` - 获取用户列表
- `GET /api/v1/users/:id` - 根据 ID 获取用户
- `POST /api/v1/users` - 创建用户
- `PUT /api/v1/users/:id` - 更新用户
- `DELETE /api/v1/users/:id` - 删除用户

### API v2

- `GET /api/v2/info` - 获取服务信息（v2）
- `GET /api/v2/products` - 获取产品列表
- `GET /api/v2/products/:id` - 根据 ID 获取产品

### 测试端点

- `ANY /test/*path` - 测试任意路径和方法，返回详细的请求信息

## 测试示例

### 使用 curl 测试

```bash
# 健康检查
curl http://localhost:8080/health

# 获取用户列表
curl http://localhost:8080/api/v1/users

# 获取单个用户
curl http://localhost:8080/api/v1/users/1

# 创建用户
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"name":"测试用户","email":"test@example.com"}'

# 测试端点
curl http://localhost:8080/test/hello/world
```

## Docker 部署

### 构建镜像

```bash
docker build -t apibox_server:latest .
```

### 运行容器

```bash
docker run -d -p 8080:8080 --name apibox_server apibox_server:latest
```

### 使用自定义端口

```bash
docker run -d -p 9090:9090 -e PORT=9090 --name apibox_server apibox_server:latest
```

## 在服务器上部署

### 方式一：直接运行二进制文件

1. 在服务器上编译或上传编译好的二进制文件
2. 运行：
```bash
./apibox_server
```

### 方式二：使用 systemd 管理服务

创建服务文件 `/etc/systemd/system/apibox_server.service`：

```ini
[Unit]
Description=API Box Server
After=network.target

[Service]
Type=simple
User=your-user
WorkingDirectory=/path/to/apibox_server
ExecStart=/path/to/apibox_server/apibox_server
Restart=always
Environment="PORT=8080"

[Install]
WantedBy=multi-user.target
```

启动服务：
```bash
sudo systemctl daemon-reload
sudo systemctl enable apibox_server
sudo systemctl start apibox_server
```

查看状态：
```bash
sudo systemctl status apibox_server
```

## APISIX 网关配置示例

在 APISIX 中配置路由转发到此服务：

```bash
# 创建路由 - 转发到本地服务
curl http://127.0.0.1:9180/apisix/admin/routes/1 \
  -H 'X-API-KEY: your-api-key' \
  -X PUT \
  -d '{
    "uri": "/api/*",
    "upstream": {
      "type": "roundrobin",
      "nodes": {
        "your-server-ip:8080": 1
      }
    }
  }'

# 测试路由
curl http://your-apisix-gateway:9080/api/v1/info
```

## 响应格式

所有 API 响应都遵循统一的格式：

```json
{
  "code": 200,
  "message": "成功消息",
  "data": {
    // 具体数据
  },
  "time": "2026-02-04T10:30:00Z"
}
```

## 注意事项

- 默认端口为 8080，可通过环境变量 `PORT` 修改
- 服务会返回详细的请求信息（headers、路径、方法等），方便测试网关转发
- 所有端点都支持 CORS，方便前端调用
