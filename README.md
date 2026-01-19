# 企业微信通讯录回调服务

企业微信通讯录回调服务用于接收企业微信通讯录变更事件回调，实现数据的实时同步和历史记录保存。

## 功能特性

- **接收企业微信通讯录变更回调**：支持用户和部门的新增、修改、删除事件
- **数据持久化**：自动保存到MySQL数据库
- **变更历史记录**：完整记录所有变更的历史数据
- **签名验证**：验证企业微信回调签名，确保数据安全
- **详细日志**：记录所有操作和错误信息
- **健康检查**：提供HTTP健康检查接口

## 系统要求

- **操作系统**: Linux (Ubuntu 20.04+, CentOS 7+) 或 Windows
- **数据库**: MySQL 5.7+ 或 MySQL 8.0+
- **运行时**: Go 1.21+

## 快速开始

### 1. 安装依赖

确保已安装Go 1.21+：

```bash
go version
```

### 2. 克隆项目

```bash
cd wechat-callback-service
```

### 3. 安装Go依赖

```bash
go mod download
```

### 4. 初始化数据库

创建数据库：

```sql
CREATE DATABASE wechat_contacts CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

执行初始化脚本：

```bash
mysql -u root -p wechat_contacts < sql/init.sql
```

### 5. 配置应用

复制配置文件模板：

```bash
cp config.yaml config.local.yaml
```

编辑 `config.local.yaml`，填写必要的配置项：

```yaml
# 服务配置
server:
  port: 8080
  mode: release  # debug, release, test

# 数据库配置
database:
  host: localhost
  port: 3306
  username: root
  password: your_password
  database: wechat_contacts
  charset: utf8mb4
  parse_time: true
  loc: Local
  max_open_conns: 100
  max_idle_conns: 10
  conn_max_lifetime: 3600
  conn_max_idle_time: 600

# 企业微信配置
wechat:
  token: your_token_here
  encoding_aes_key: your_encoding_aes_key_here_43_chars
  corp_id: your_corp_id_here

# 日志配置
logging:
  level: info  # debug, info, warn, error
  file_path: ./logs/callback.log
  max_size: 100  # MB
  max_backups: 3
  max_age: 28  # 天
  compress: true
```

### 6. 编译应用

```bash
go build -o bin/callback-service cmd/server/main.go
```

### 7. 运行服务

```bash
./bin/callback-service -config config.local.yaml
```

或直接使用go run：

```bash
go run cmd/server/main.go -config config.local.yaml
```

### 8. 验证服务

检查健康状态：

```bash
curl http://localhost:8080/health
```

预期响应：

```json
{
  "status": "UP",
  "database": "UP"
}
```

## 配置企业微信回调

### 1. 登录企业微信管理后台

访问 [企业微信管理后台](https://work.weixin.qq.com/)

### 2. 配置接收消息服务器

导航到：应用管理 -> 应用 -> [选择应用] -> 接收消息

填写以下信息：

- **URL**: `http://your-server-ip:8080/callback`
- **Token**: 与配置文件中的 `wechat.token` 一致
- **EncodingAESKey**: 与配置文件中的 `wechat.encoding_aes_key` 一致

### 3. 启用通讯录回调

导航到：管理工具 -> 通讯录同步 -> [设置接收事件服务器]

填写相同的URL、Token和EncodingAESKey。

### 4. 选择通讯录事件

勾选需要接收的事件类型：
- 用户新增/修改/删除
- 部门新增/修改/删除
- 成员加入/退出部门

## 数据库表结构

### users (用户表)

| 字段 | 类型 | 说明 |
|------|------|------|
| id | BIGINT | 自增主键 |
| userid | VARCHAR(64) | 企业微信用户ID（唯一） |
| name | VARCHAR(100) | 姓名 |
| department | VARCHAR(500) | 部门ID列表，逗号分隔 |
| position | VARCHAR(100) | 职位 |
| mobile | VARCHAR(20) | 手机号 |
| gender | VARCHAR(10) | 性别（1男2女） |
| email | VARCHAR(100) | 邮箱 |
| avatar | VARCHAR(500) | 头像URL |
| status | TINYINT | 激活状态（1已激活2已禁用4未激活） |
| enable | TINYINT | 启用状态（1启用0禁用） |
| isleader | TINYINT | 是否部门负责人（0否1是） |
| created_at | TIMESTAMP | 创建时间 |
| updated_at | TIMESTAMP | 更新时间 |

### departments (部门表)

| 字段 | 类型 | 说明 |
|------|------|------|
| id | BIGINT | 自增主键 |
| dept_id | VARCHAR(64) | 企业微信部门ID（唯一） |
| name | VARCHAR(100) | 部门名称 |
| parentid | VARCHAR(64) | 父部门ID |
| order_val | INT | 排序值 |
| created_at | TIMESTAMP | 创建时间 |
| updated_at | TIMESTAMP | 更新时间 |

### user_history (用户变更历史表)

| 字段 | 类型 | 说明 |
|------|------|------|
| id | BIGINT | 自增主键 |
| userid | VARCHAR(64) | 企业微信用户ID |
| action | VARCHAR(20) | 操作类型（create/update/delete） |
| change_time | TIMESTAMP | 变更时间 |
| old_data | JSON | 变更前的数据（update/delete） |
| new_data | JSON | 变更后的数据（create/update） |

### department_history (部门变更历史表)

| 字段 | 类型 | 说明 |
|------|------|------|
| id | BIGINT | 自增主键 |
| dept_id | VARCHAR(64) | 企业微信部门ID |
| action | VARCHAR(20) | 操作类型（create/update/delete） |
| change_time | TIMESTAMP | 变更时间 |
| old_data | JSON | 变更前的数据（update/delete） |
| new_data | JSON | 变更后的数据（create/update） |

## 日志

日志文件位于 `./logs/callback.log`，按日期分割。

日志级别：
- **DEBUG**: 详细的调试信息
- **INFO**: 一般信息（默认）
- **WARN**: 警告信息
- **ERROR**: 错误信息

## 部署建议

### Linux系统服务部署

创建systemd服务文件 `/etc/systemd/system/callback-service.service`：

```ini
[Unit]
Description=WeChat Callback Service
After=network.target mysql.service

[Service]
Type=simple
User=www-data
WorkingDirectory=/opt/callback-service
ExecStart=/opt/callback-service/bin/callback-service -config /opt/callback-service/config.yaml
Restart=on-failure
RestartSec=5s

[Install]
WantedBy=multi-user.target
```

启用并启动服务：

```bash
sudo systemctl daemon-reload
sudo systemctl enable callback-service
sudo systemctl start callback-service
sudo systemctl status callback-service
```

### Docker部署

创建 `Dockerfile`：

```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o callback-service cmd/server/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates tzdata
WORKDIR /root/
COPY --from=builder /app/callback-service .
COPY config.yaml .
EXPOSE 8080
CMD ["./callback-service"]
```

构建和运行：

```bash
docker build -t callback-service .
docker run -d -p 8080:8080 -v $(pwd)/config.yaml:/root/config.yaml callback-service
```

## 故障排查

### 1. 服务无法启动

检查日志文件 `./logs/callback.log` 查看详细错误信息。

常见原因：
- 数据库连接失败：检查数据库配置和连接
- 端口被占用：修改配置文件中的端口号
- 配置文件错误：检查YAML格式是否正确

### 2. 回调验证失败

- 确认企业微信管理后台的Token和EncodingAESKey与配置文件一致
- 检查服务器防火墙是否允许8080端口
- 确认URL地址可从外网访问（企业微信需要验证URL）

### 3. 数据未同步

- 查看日志确认是否收到回调请求
- 检查数据库连接是否正常
- 验证企业微信事件是否正确配置

### 4. 数据库连接失败

- 确认MySQL服务正在运行
- 检查数据库用户名和密码
- 验证数据库名称是否正确创建

## 监控

使用健康检查接口监控服务状态：

```bash
curl http://localhost:8080/health
```

建议配置监控系统定期调用此接口。

## 安全建议

1. 使用强密码作为EncodingAESKey
2. 限制配置文件的访问权限（chmod 600）
3. 使用HTTPS部署（需要配置反向代理如Nginx）
4. 定期更新依赖包：`go get -u ./... && go mod tidy`

## API文档

### 健康检查接口

**URL**: `GET /health`

**响应**:

```json
{
  "status": "UP",
  "database": "UP"
}
```

**状态码**:
- 200: 服务正常
- 503: 服务异常

### 回调接口

**URL验证**: `GET /callback`

**参数**:
- msg_signature: 消息签名
- timestamp: 时间戳
- nonce: 随机字符串
- echostr: 加密的验证字符串

**接收回调**: `POST /callback`

**参数**:
- msg_signature: 消息签名
- timestamp: 时间戳
- nonce: 随机字符串

**响应**:

```json
{
  "errcode": 0,
  "errmsg": "ok"
}
```

## 许可证

MIT License

## 参考资料

- [企业微信回调文档](https://developer.work.weixin.qq.com/document/path/90930)
- [企业微信通讯录回调](https://developer.work.weixin.qq.com/document/path/90556)
