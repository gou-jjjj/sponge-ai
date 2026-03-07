# Sponge.AI 快速启动指南

## 🚀 启动后端服务

### 方式1：直接运行（推荐）

```bash
cd /home/ca/aidocx/sponge-ai/backend

# 编译
CGO_ENABLED=0 go build -o sponge-backend cmd/server/main.go

# 运行
./sponge-backend
```

服务将在 `http://localhost:8080` 启动

### 方式2：使用脚本

```bash
cd /home/ca/aidocx/sponge-ai
bash scripts/dev.sh
# 选择 1) 后端服务
```

## 🧪 测试API

### 自动化测试

```bash
# 确保后端正在运行
cd /home/ca/aidocx/sponge-ai
bash scripts/test-api.sh
```

### 手动测试

#### 1. 健康检查
```bash
curl http://localhost:8080/health
```

#### 2. 注册用户
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "email": "test@example.com",
    "password": "password123"
  }'
```

#### 3. 登录
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "password123"
  }'
```

保存返回的token，用于后续请求。

#### 4. 创建学习集
```bash
TOKEN="your_token_here"

curl -X POST http://localhost:8080/api/v1/study-sets \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "My Study Set",
    "description": "Learning materials",
    "is_public": false
  }'
```

#### 5. 创建闪卡
```bash
STUDYSET_ID=1

curl -X POST http://localhost:8080/api/v1/study-sets/$STUDYSET_ID/flashcards \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "front": "Question",
    "back": "Answer"
  }'
```

#### 6. 复习闪卡
```bash
FLASHCARD_ID=1

curl -X POST http://localhost:8080/api/v1/flashcards/$FLASHCARD_ID/review \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "quality": 4
  }'
```

质量评分：
- 0: 完全不记得
- 1: 错误
- 2: 困难
- 3: 正确但犹豫
- 4: 正确且轻松
- 5: 完美记忆

#### 7. 获取学习进度
```bash
curl -H "Authorization: Bearer $TOKEN" \
  http://localhost:8080/api/v1/study-sets/$STUDYSET_ID/progress
```

#### 8. 获取待复习卡片
```bash
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8080/api/v1/flashcards/due?limit=20"
```

## 📊 API端点列表

### 认证
- `POST /api/v1/auth/register` - 注册
- `POST /api/v1/auth/login` - 登录
- `GET /api/v1/auth/me` - 获取当前用户
- `POST /api/v1/auth/logout` - 登出

### 学习集
- `GET /api/v1/study-sets` - 获取列表
- `POST /api/v1/study-sets` - 创建
- `GET /api/v1/study-sets/:id` - 获取详情
- `PUT /api/v1/study-sets/:id` - 更新
- `DELETE /api/v1/study-sets/:id` - 删除

### 闪卡
- `GET /api/v1/study-sets/:id/flashcards` - 获取列表
- `POST /api/v1/study-sets/:id/flashcards` - 创建
- `PUT /api/v1/flashcards/:id` - 更新
- `DELETE /api/v1/flashcards/:id` - 删除
- `POST /api/v1/flashcards/:id/review` - 复习
- `GET /api/v1/flashcards/due` - 获取待复习

### 进度
- `GET /api/v1/study-sets/:id/progress` - 获取学习进度

## 🔧 配置

### 环境变量

创建 `.env` 文件：

```env
# 服务器配置
SERVER_HOST=0.0.0.0
SERVER_PORT=8080

# 数据库配置
DB_TYPE=sqlite
DB_PATH=./data/sponge.db

# 缓存配置
CACHE_TYPE=memory

# JWT配置
JWT_SECRET=your-super-secret-key-change-in-production

# LLM配置（可选）
DEFAULT_LLM_PROVIDER=openai
OPENAI_API_KEY=
CLAUDE_API_KEY=
```

## 📁 数据文件

- **数据库**: `./data/sponge.db`
- **日志**: `/tmp/backend.log`

## 🐛 故障排除

### 端口被占用
```bash
# 查找占用8080端口的进程
lsof -i :8080

# 或使用
netstat -tlnp | grep 8080

# 杀死进程
kill -9 <PID>
```

### 数据库锁定
```bash
# 删除数据库重新开始
rm -f ./data/sponge.db
```

### 编译错误
```bash
# 清理并重新下载依赖
go clean -modcache
go mod tidy
go mod download
```

## 📝 开发提示

### 查看日志
```bash
tail -f /tmp/backend.log
```

### 重新编译
```bash
cd backend
CGO_ENABLED=0 go build -o sponge-backend cmd/server/main.go
```

### 运行测试
```bash
go test ./...
```

## 🎯 下一步

1. 开发前端界面
2. 集成AI功能
3. 添加测试系统
4. 部署到生产环境

---

**项目地址**: /home/ca/aidocx/sponge-ai
**文档**: 查看 README.md 和 DEVELOPMENT_COMPLETE.md
