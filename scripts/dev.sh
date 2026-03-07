#!/bin/bash

# 本地开发启动脚本

set -e

echo "🔧 Sponge.AI 本地开发模式"
echo "================================"

# 检查Go
if ! command -v go &> /dev/null; then
    if [ -f /usr/local/go/bin/go ]; then
        export PATH=$PATH:/usr/local/go/bin
    else
        echo "❌ Go未安装"
        exit 1
    fi
fi

# 检查Node.js
if ! command -v node &> /dev/null; then
    echo "❌ Node.js未安装"
    exit 1
fi

# 检查Python
if ! command -v python3 &> /dev/null; then
    echo "❌ Python未安装"
    exit 1
fi

echo ""
echo "请选择要启动的服务:"
echo "1) 后端服务 (Go)"
echo "2) AI服务 (Python)"
echo "3) 前端服务 (React)"
echo "4) 启动数据库和Redis (Docker)"
read -p "请输入选项 (1-4): " choice

case $choice in
    1)
        echo "🚀 启动后端服务..."
        cd backend
        go run cmd/server/main.go
        ;;
    2)
        echo "🤖 启动AI服务..."
        cd ai-service
        if [ ! -d "venv" ]; then
            echo "创建Python虚拟环境..."
            python3 -m venv venv
        fi
        source venv/bin/activate
        pip install -q -r requirements.txt
        uvicorn app.main:app --reload --port 8000
        ;;
    3)
        echo "⚛️  启动前端服务..."
        cd frontend
        if [ ! -d "node_modules" ]; then
            echo "安装依赖..."
            npm install
        fi
        npm run dev
        ;;
    4)
        echo "🐳 启动数据库和Redis..."
        docker-compose up -d mysql redis
        echo "✅ 数据库和Redis已启动！"
        echo "   MySQL: localhost:3306"
        echo "   Redis: localhost:6379"
        ;;
    *)
        echo "❌ 无效选项"
        exit 1
        ;;
esac
