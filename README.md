# Sponge.AI - 智能学习平台

<div align="center">

![Sponge.AI Logo](docs/logo.png)

**AI驱动的通用学习平台**

[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Go Version](https://img.shields.io/badge/go-1.21+-00ADD8.svg)](https://golang.org)
[![Node Version](https://img.shields.io/badge/node-18+-339933.svg)](https://nodejs.org)
[![Python Version](https://img.shields.io/badge/python-3.10+-3776AB.svg)](https://python.org)

</div>

## 📖 项目简介

Sponge.AI 是一个现代化的智能学习平台，灵感来自 Thea.study，采用微服务架构，集成了先进的AI技术，为学习者提供个性化的学习体验。

### 核心功能

- 🎴 **Flashcard记忆系统** - 基于SM-2算法的间隔重复学习
- 🤖 **AI智能学习** - 自适应学习路径和内容推荐
- 📝 **测试/测验** - 多种题型，自动评分
- 📚 **学习指南生成** - AI自动生成学习大纲和总结
- 📊 **学习进度跟踪** - 可视化学习数据和成就系统
- 🔄 **多模型LLM支持** - OpenAI、Claude、本地模型

## 🏗️ 技术架构

### 技术栈

- **前端**: React 18 + TypeScript + Vite + Tailwind CSS
- **后端**: Go 1.21 + Gin + GORM
- **AI服务**: Python 3.10 + FastAPI + LangChain
- **数据库**: MySQL 8.0
- **缓存**: Redis 7.0
- **容器化**: Docker + Docker Compose
- **LLM**: OpenAI GPT-4, Claude, Local Models

### 项目结构

```
sponge-ai/
├── frontend/              # React前端应用
│   ├── src/
│   │   ├── components/    # React组件
│   │   ├── pages/         # 页面
│   │   ├── hooks/         # 自定义Hooks
│   │   ├── services/      # API服务
│   │   ├── store/         # 状态管理
│   │   └── utils/         # 工具函数
│   └── package.json
│
├── backend/               # Go后端服务
│   ├── cmd/server/        # 主程序入口
│   ├── internal/          # 内部包
│   │   ├── api/           # API路由
│   │   ├── model/         # 数据模型
│   │   ├── service/       # 业务逻辑
│   │   └── repository/    # 数据访问
│   ├── pkg/               # 公共包
│   │   ├── llm/           # LLM集成
│   │   ├── algorithm/     # 学习算法
│   │   └── cache/         # 缓存
│   └── go.mod
│
├── ai-service/            # Python AI服务
│   ├── app/
│   │   ├── api/           # FastAPI路由
│   │   ├── services/      # AI服务
│   │   └── models/        # 数据模型
│   └── requirements.txt
│
├── docs/                  # 文档
├── scripts/               # 脚本
└── docker-compose.yml     # Docker编排
```

## 🚀 快速开始

### 前置要求

- Go 1.21+
- Node.js 18+
- Python 3.10+
- MySQL 8.0+
- Redis 7.0+
- Docker & Docker Compose (可选)

### 使用Docker Compose（推荐）

```bash
# 克隆项目
git clone https://github.com/yourusername/sponge-ai.git
cd sponge-ai

# 配置环境变量
cp .env.example .env
# 编辑 .env 文件，填入必要的配置

# 启动所有服务
docker-compose up -d

# 查看日志
docker-compose logs -f

# 访问应用
# 前端: http://localhost:3000
# 后端API: http://localhost:8080
# AI服务: http://localhost:8000
```

### 本地开发

#### 1. 启动数据库和Redis

```bash
docker-compose up -d mysql redis
```

#### 2. 启动后端服务

```bash
cd backend
go mod download
go run cmd/server/main.go
```

#### 3. 启动AI服务

```bash
cd ai-service
python -m venv venv
source venv/bin/activate  # Windows: venv\Scripts\activate
pip install -r requirements.txt
uvicorn app.main:app --reload --port 8000
```

#### 4. 启动前端

```bash
cd frontend
npm install
npm run dev
```

## 📚 文档

- [项目规划](../SPONGE_AI_PROJECT_PLAN.md)
- [开发TODO](../SPONGE_AI_TODO.md)
- [API文档](docs/api.md)
- [数据库设计](docs/database.md)
- [部署指南](docs/deployment.md)

## 🔧 配置

### 环境变量

创建 `.env` 文件：

```env
# 数据库配置
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=your_password
DB_NAME=sponge_ai

# Redis配置
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=

# JWT配置
JWT_SECRET=your_jwt_secret
JWT_EXPIRE_HOURS=24

# LLM配置
OPENAI_API_KEY=your_openai_key
CLAUDE_API_KEY=your_claude_key
DEFAULT_LLM_PROVIDER=openai

# 服务端口
BACKEND_PORT=8080
AI_SERVICE_PORT=8000
FRONTEND_PORT=3000
```

## 🧪 测试

```bash
# 后端测试
cd backend
go test ./...

# AI服务测试
cd ai-service
pytest

# 前端测试
cd frontend
npm test
```

## 📦 部署

### Docker部署

```bash
# 构建镜像
docker-compose build

# 启动服务
docker-compose up -d

# 查看状态
docker-compose ps
```

### Kubernetes部署

```bash
# 应用配置
kubectl apply -f k8s/

# 查看状态
kubectl get pods
```

详细部署指南请参考 [部署文档](docs/deployment.md)

## 🤝 贡献

欢迎贡献！请查看 [贡献指南](CONTRIBUTING.md)

1. Fork 项目
2. 创建特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 开启 Pull Request

## 📄 许可证

本项目采用 MIT 许可证 - 查看 [LICENSE](LICENSE) 文件了解详情

## 👥 团队

- **项目负责人**: [Your Name]
- **前端开发**: [Frontend Dev]
- **后端开发**: [Backend Dev]
- **AI工程师**: [AI Engineer]

## 📞 联系方式

- 项目主页: https://github.com/yourusername/sponge-ai
- 问题反馈: https://github.com/yourusername/sponge-ai/issues
- 邮箱: contact@sponge-ai.com

## 🙏 致谢

- 灵感来源: [Thea.study](https://www.thea.study)
- UI组件: [Ant Design](https://ant.design)
- 图标: [Font Awesome](https://fontawesome.com)

---

<div align="center">
Made with ❤️ by Sponge.AI Team
</div>
