# 企业微信通讯录回调服务 - 部署指南

本文档详细说明如何在不同环境中部署企业微信通讯录回调服务。

## 目录

1. [环境准备](#环境准备)
2. [本地开发部署](#本地开发部署)
3. [生产环境部署](#生产环境部署)
4. [Docker部署](#docker部署)
5. [Kubernetes部署](#kubernetes部署)
6. [监控和维护](#监控和维护)

---

## 环境准备

### 系统要求

- **操作系统**: Linux (Ubuntu 20.04+, CentOS 7+)、Windows、macOS
- **数据库**: MySQL 5.7+ 或 MySQL 8.0+
- **运行时**: Go 1.21+
- **内存**: 最低512MB，推荐1GB+
- **磁盘**: 最低100MB可用空间

### 安装Go环境

#### Ubuntu/Debian

```bash
wget https://go.dev/dl/go1.21.0.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.21.0.linux-amd64.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc
```

#### CentOS/RHEL

```bash
wget https://go.dev/dl/go1.21.0.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.21.0.linux-amd64.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc
```

#### 验证安装

```bash
go version
```

### 安装MySQL

#### Ubuntu/Debian

```bash
sudo apt update
sudo apt install mysql-server
sudo systemctl start mysql
sudo systemctl enable mysql
```

#### CentOS/RHEL

```bash
sudo yum install mysql-server
sudo systemctl start mysqld
sudo systemctl enable mysqld
```

#### 初始化数据库

```bash
mysql -u root -p
```

```sql
CREATE DATABASE wechat_contacts CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE USER 'callback_user'@'localhost' IDENTIFIED BY 'your_secure_password';
GRANT ALL PRIVILEGES ON wechat_contacts.* TO 'callback_user'@'localhost';
FLUSH PRIVILEGES;
EXIT;
```

导入表结构：

```bash
mysql -u root -p wechat_contacts < sql/init.sql
```

---

## 本地开发部署

### 1. 获取代码

```bash
git clone <repository-url>
cd wechat-callback-service
```

### 2. 安装依赖

```bash
go mod download
```

### 3. 配置应用

```bash
cp config.yaml config.local.yaml
nano config.local.yaml
```

编辑配置文件，设置以下必要参数：

```yaml
database:
  host: localhost
  port: 3306
  username: callback_user
  password: your_secure_password
  database: wechat_contacts

wechat:
  token: your_random_token
  encoding_aes_key: your_43_character_key
  corp_id: your_corp_id

logging:
  level: debug  # 开发环境使用debug级别
  file_path: ./logs/callback.log
```

### 4. 运行应用

方式一：直接运行

```bash
go run cmd/server/main.go -config config.local.yaml
```

方式二：编译后运行

```bash
make build
make run-bin
```

### 5. 验证服务

打开新终端，执行：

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

---

## 生产环境部署

### 方式一：直接部署

#### 1. 编译应用

```bash
make build
```

#### 2. 部署到服务器

```bash
# 创建部署目录
sudo mkdir -p /opt/callback-service
sudo mkdir -p /opt/callback-service/logs
sudo mkdir -p /opt/callback-service/bin

# 复制文件
sudo cp bin/callback-service /opt/callback-service/bin/
sudo cp config.yaml /opt/callback-service/

# 创建专用用户
sudo useradd -r -s /bin/false callback-user
sudo chown -R callback-user:callback-user /opt/callback-service

# 设置权限
chmod 600 /opt/callback-service/config.yaml
```

#### 3. 配置生产环境配置文件

编辑 `/opt/callback-service/config.yaml`：

```yaml
server:
  port: 8080
  mode: release  # 生产环境使用release模式

database:
  host: localhost
  port: 3306
  username: callback_user
  password: your_secure_password
  database: wechat_contacts
  max_open_conns: 100
  max_idle_conns: 10

wechat:
  token: your_random_token
  encoding_aes_key: your_43_character_key
  corp_id: your_corp_id

logging:
  level: info  # 生产环境使用info级别
  file_path: /opt/callback-service/logs/callback.log
  max_size: 100
  max_backups: 7
  max_age: 30
  compress: true
```

#### 4. 创建系统服务

```bash
sudo cp systemd/callback-service.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable callback-service
sudo systemctl start callback-service
```

#### 5. 验证服务

```bash
sudo systemctl status callback-service
curl http://localhost:8080/health
```

### 方式二：Nginx反向代理

#### 1. 安装Nginx

```bash
sudo apt install nginx  # Ubuntu/Debian
# 或
sudo yum install nginx  # CentOS/RHEL
```

#### 2. 配置Nginx

创建配置文件 `/etc/nginx/sites-available/callback-service`：

```nginx
upstream callback_service {
    server localhost:8080;
}

server {
    listen 80;
    server_name your-domain.com;

    # 重定向到HTTPS（可选）
    # return 301 https://$server_name$request_uri;

    location /callback {
        proxy_pass http://callback_service;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }

    location /health {
        proxy_pass http://callback_service;
        access_log off;
    }
}

# HTTPS配置（推荐）
server {
    listen 443 ssl http2;
    server_name your-domain.com;

    ssl_certificate /etc/letsencrypt/live/your-domain.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/your-domain.com/privkey.pem;

    location /callback {
        proxy_pass http://callback_service;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }

    location /health {
        proxy_pass http://callback_service;
        access_log off;
    }
}
```

启用配置：

```bash
sudo ln -s /etc/nginx/sites-available/callback-service /etc/nginx/sites-enabled/
sudo nginx -t
sudo systemctl reload nginx
```

---

## Docker部署

### 方式一：使用Docker Compose（推荐）

#### 1. 配置docker-compose.yml

编辑 `docker-compose.yml` 文件，修改环境变量：

```yaml
version: '3.8'

services:
  mysql:
    image: mysql:8.0
    container_name: wechat-mysql
    environment:
      MYSQL_ROOT_PASSWORD: your_root_password
      MYSQL_DATABASE: wechat_contacts
      MYSQL_USER: callback_user
      MYSQL_PASSWORD: your_secure_password
      TZ: Asia/Shanghai
    ports:
      - "3306:3306"
    volumes:
      - mysql-data:/var/lib/mysql
      - ./sql/init.sql:/docker-entrypoint-initdb.d/init.sql
    healthcheck:
      test: ["CMD", "mysqladmin", "ping", "-h", "localhost", "-uroot", "-pyour_root_password"]
      interval: 10s
      timeout: 5s
      retries: 5

  callback-service:
    build: .
    container_name: wechat-callback-service
    depends_on:
      mysql:
        condition: service_healthy
    ports:
      - "8080:8080"
    volumes:
      - ./config.yaml:/app/config.yaml:ro
      - ./logs:/app/logs
    environment:
      - TZ=Asia/Shanghai
    restart: unless-stopped
    healthcheck:
      test: ["CMD", "wget", "-q", "--spider", "http://localhost:8080/health"]
      interval: 30s
      timeout: 5s
      retries: 3

volumes:
  mysql-data:
```

#### 2. 启动服务

```bash
make docker-up
# 或
docker-compose up -d
```

#### 3. 查看日志

```bash
make docker-logs
# 或
docker-compose logs -f callback-service
```

#### 4. 停止服务

```bash
make docker-down
# 或
docker-compose down
```

### 方式二：使用Docker命令

#### 1. 构建镜像

```bash
make docker-build
# 或
docker build -t callback-service:latest .
```

#### 2. 运行容器

```bash
docker run -d \
  --name callback-service \
  -p 8080:8080 \
  -v $(pwd)/config.yaml:/app/config.yaml:ro \
  -v $(pwd)/logs:/app/logs \
  -e TZ=Asia/Shanghai \
  --restart unless-stopped \
  callback-service:latest
```

#### 3. 管理容器

```bash
# 查看日志
docker logs -f callback-service

# 停止容器
docker stop callback-service

# 启动容器
docker start callback-service

# 重启容器
docker restart callback-service

# 删除容器
docker rm callback-service
```

---

## Kubernetes部署

### 1. 创建ConfigMap

```bash
kubectl create configmap callback-config \
  --from-file=config.yaml \
  --namespace=default
```

### 2. 创建Secret

```bash
kubectl create secret generic callback-secret \
  --from-literal=db-password=your_secure_password \
  --from-literal=wechat-token=your_random_token \
  --from-literal=wechat-key=your_43_character_key \
  --namespace=default
```

### 3. 部署MySQL

```yaml
# mysql-deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: mysql
spec:
  replicas: 1
  selector:
    matchLabels:
      app: mysql
  template:
    metadata:
      labels:
        app: mysql
    spec:
      containers:
      - name: mysql
        image: mysql:8.0
        env:
        - name: MYSQL_ROOT_PASSWORD
          value: "root123456"
        - name: MYSQL_DATABASE
          value: "wechat_contacts"
        ports:
        - containerPort: 3306
        volumeMounts:
        - name: mysql-persistent-storage
          mountPath: /var/lib/mysql
        - name: init-script
          mountPath: /docker-entrypoint-initdb.d
      volumes:
      - name: mysql-persistent-storage
        persistentVolumeClaim:
          claimName: mysql-pv-claim
      - name: init-script
        configMap:
          name: mysql-init-script

---
apiVersion: v1
kind: Service
metadata:
  name: mysql
spec:
  ports:
  - port: 3306
  selector:
    app: mysql
  clusterIP: None
```

### 4. 部署应用

```yaml
# callback-deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: callback-service
spec:
  replicas: 2
  selector:
    matchLabels:
      app: callback-service
  template:
    metadata:
      labels:
        app: callback-service
    spec:
      containers:
      - name: callback-service
        image: callback-service:latest
        imagePullPolicy: IfNotPresent
        ports:
        - containerPort: 8080
        env:
        - name: TZ
          value: "Asia/Shanghai"
        volumeMounts:
        - name: config
          mountPath: /app/config.yaml
          subPath: config.yaml
        - name: logs
          mountPath: /app/logs
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 5
        resources:
          requests:
            memory: "256Mi"
            cpu: "250m"
          limits:
            memory: "512Mi"
            cpu: "500m"
      volumes:
      - name: config
        configMap:
          name: callback-config
      - name: logs
        emptyDir: {}

---
apiVersion: v1
kind: Service
metadata:
  name: callback-service
spec:
  selector:
    app: callback-service
  ports:
  - protocol: TCP
    port: 80
    targetPort: 8080
  type: LoadBalancer
```

### 5. 部署到集群

```bash
kubectl apply -f mysql-deployment.yaml
kubectl apply -f callback-deployment.yaml
```

---

## 监控和维护

### 日志监控

#### 查看应用日志

```bash
# 系统服务部署
sudo journalctl -u callback-service -f

# Docker部署
docker logs -f callback-service

# Kubernetes部署
kubectl logs -f deployment/callback-service
```

#### 日志文件位置

- **默认位置**: `/opt/callback-service/logs/callback.log`
- **日志轮转**: 按日期分割，保留7天
- **日志级别**: 生产环境建议使用 `info`

### 健康检查

定期检查服务状态：

```bash
# 简单检查
curl http://localhost:8080/health

# 详细检查
watch -n 5 'curl -s http://localhost:8080/health | jq'
```

### 性能监控

#### 使用Prometheus监控

添加Prometheus配置：

```yaml
scrape_configs:
  - job_name: 'callback-service'
    metrics_path: '/metrics'
    static_configs:
      - targets: ['localhost:8080']
```

#### 数据库监控

```sql
-- 查看连接数
SHOW STATUS LIKE 'Threads_connected';

-- 查看数据库大小
SELECT
  table_schema AS 'Database',
  ROUND(SUM(data_length + index_length) / 1024 / 1024, 2) AS 'Size (MB)'
FROM information_schema.tables
GROUP BY table_schema;
```

### 备份策略

#### 数据库备份

```bash
# 全量备份
mysqldump -u root -p wechat_contacts > backup_$(date +%Y%m%d).sql

# 压缩备份
mysqldump -u root -p wechat_contacts | gzip > backup_$(date +%Y%m%d).sql.gz

# 自动备份脚本
#!/bin/bash
BACKUP_DIR="/opt/backups"
DATE=$(date +%Y%m%d_%H%M%S)
mysqldump -u root -p$MYSQL_PASSWORD wechat_contacts | gzip > $BACKUP_DIR/backup_$DATE.sql.gz
find $BACKUP_DIR -name "backup_*.sql.gz" -mtime +7 -delete
```

#### 配置文件备份

```bash
# 备份配置文件
cp /opt/callback-service/config.yaml /opt/backups/config.yaml.$(date +%Y%m%d)
```

### 故障排查

#### 常见问题

1. **服务无法启动**

   ```bash
   # 查看详细日志
   sudo journalctl -u callback-service -n 50

   # 检查配置文件
   /opt/callback-service/bin/callback-service -config /opt/callback-service/config.yaml -check
   ```

2. **数据库连接失败**

   ```bash
   # 测试数据库连接
   mysql -u callback_user -p -h localhost wechat_contacts

   # 检查MySQL状态
   sudo systemctl status mysql
   ```

3. **内存不足**

   ```bash
   # 查看内存使用
   free -h

   # 查看进程内存
   ps aux | grep callback-service
   ```

4. **磁盘空间不足**

   ```bash
   # 检查磁盘空间
   df -h

   # 清理旧日志
   find /opt/callback-service/logs -name "*.log" -mtime +7 -delete
   ```

### 更新部署

#### 滚动更新

```bash
# 1. 备份当前版本
cp /opt/callback-service/bin/callback-service /opt/callback-service/bin/callback.service.bak

# 2. 停止服务
sudo systemctl stop callback-service

# 3. 部署新版本
cp bin/callback-service /opt/callback-service/bin/

# 4. 启动服务
sudo systemctl start callback-service

# 5. 验证
sudo systemctl status callback-service
curl http://localhost:8080/health
```

#### Docker更新

```bash
# 1. 构建新镜像
docker build -t callback-service:v2 .

# 2. 停止旧容器
docker stop callback-service

# 3. 启动新容器
docker run -d --name callback-service-new \
  -p 8080:8080 \
  -v $(pwd)/config.yaml:/app/config.yaml:ro \
  callback-service:v2

# 4. 验证后删除旧容器
docker rm callback-service
docker rename callback-service-new callback-service
```

### 安全建议

1. **定期更新依赖**

   ```bash
   go get -u ./...
   go mod tidy
   ```

2. **使用防火墙**

   ```bash
   sudo ufw allow 8080/tcp
   sudo ufw enable
   ```

3. **配置SSL证书**

   使用Let's Encrypt获取免费SSL证书：

   ```bash
   sudo apt install certbot python3-certbot-nginx
   sudo certbot --nginx -d your-domain.com
   ```

4. **限制访问**

   在Nginx配置中添加IP白名单：

   ```nginx
   location /callback {
       allow 1.2.3.4;  # 企业微信IP
       deny all;
       proxy_pass http://callback_service;
   }
   ```

---

## 参考资料

- [企业微信官方文档](https://developer.work.weixin.qq.com/)
- [Gin框架文档](https://gin-gonic.com/docs/)
- [MySQL文档](https://dev.mysql.com/doc/)
- [Docker文档](https://docs.docker.com/)
- [Kubernetes文档](https://kubernetes.io/docs/)
