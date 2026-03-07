#!/bin/bash

# Sponge.AI 快速启动脚本

set -e

echo "🚀 Sponge.AI 快速启动脚本"
echo "================================"

# 检查Docker
if ! command -v docker &> /dev/null; then
    echo "❌ Docker未安装，请先安装Docker"
    exit 1
fi

if ! command -v docker-compose &> /dev/null; then
    echo "❌ Docker Compose未安装，请先安装Docker Compose"
    exit 1
fi

# 检查.env文件
if [ ! -f .env ]; then
    echo "📝 创建.env文件..."
    cp .env.example .env
    echo "⚠️  请编辑.env文件，填入你的API密钥"
    echo "   nano .env"
    read -p "按Enter继续..."
fi

# 选择启动模式
echo ""
echo "请选择启动模式:"
echo "1) 完整启动（所有服务）"
echo "2) 仅启动数据库和Redis"
echo "3) 停止所有服务"
echo "4) 查看日志"
echo "5) 重新构建并启动"
read -p "请输入选项 (1-5): " choice

case $choice in
    1)
        echo "🐳 启动所有服务..."
        docker-compose up -d
        echo ""
        echo "✅ 服务已启动！"
        echo "   前端: http://localhost:3000"
        echo "   后端: http://localhost:8080"
        echo "   AI服务: http://localhost:8000"
        echo ""
        echo "查看日志: docker-compose logs -f"
        ;;
    2)
        echo "🐳 启动数据库和Redis..."
        docker-compose up -d mysql redis
        echo "✅ 数据库和Redis已启动！"
        ;;
    3)
        echo "🛑 停止所有服务..."
        docker-compose down
        echo "✅ 所有服务已停止"
        ;;
    4)
        echo "📋 查看日志..."
        docker-compose logs -f
        ;;
    5)
        echo "🔨 重新构建并启动..."
        docker-compose down
        docker-compose build --no-cache
        docker-compose up -d
        echo "✅ 服务已重新构建并启动！"
        ;;
    *)
        echo "❌ 无效选项"
        exit 1
        ;;
esac
