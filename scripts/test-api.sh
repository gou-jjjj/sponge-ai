#!/bin/bash

# 测试Sponge.AI后端API

BASE_URL="http://localhost:8080"
TOKEN=""

echo "🧪 Sponge.AI API 测试"
echo "===================="

# 1. 注册用户
echo ""
echo "1️⃣  注册用户..."
REGISTER_RESPONSE=$(curl -s -X POST $BASE_URL/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"username":"demo","email":"demo@sponge.ai","password":"demo123"}')
echo $REGISTER_RESPONSE | python3 -m json.tool 2>/dev/null || echo $REGISTER_RESPONSE

# 2. 登录
echo ""
echo "2️⃣  登录..."
LOGIN_RESPONSE=$(curl -s -X POST $BASE_URL/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"demo@sponge.ai","password":"demo123"}')
TOKEN=$(echo $LOGIN_RESPONSE | grep -o '"token":"[^"]*"' | cut -d'"' -f4)
echo "Token: ${TOKEN:0:50}..."

# 3. 创建学习集
echo ""
echo "3️⃣  创建学习集..."
STUDYSET_RESPONSE=$(curl -s -X POST $BASE_URL/api/v1/study-sets \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"title":"English Vocabulary","description":"Common English words","is_public":false}')
STUDYSET_ID=$(echo $STUDYSET_RESPONSE | grep -o '"id":[0-9]*' | head -1 | cut -d':' -f2)
echo "Study Set ID: $STUDYSET_ID"

# 4. 创建闪卡
echo ""
echo "4️⃣  创建闪卡..."
curl -s -X POST $BASE_URL/api/v1/study-sets/$STUDYSET_ID/flashcards \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"front":"Hello","back":"你好"}' | python3 -m json.tool 2>/dev/null

curl -s -X POST $BASE_URL/api/v1/study-sets/$STUDYSET_ID/flashcards \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"front":"World","back":"世界"}' > /dev/null

# 5. 获取闪卡列表
echo ""
echo "5️⃣  获取闪卡列表..."
curl -s -H "Authorization: Bearer $TOKEN" \
  $BASE_URL/api/v1/study-sets/$STUDYSET_ID/flashcards | python3 -m json.tool 2>/dev/null

# 6. 复习闪卡
echo ""
echo "6️⃣  复习闪卡（质量=4）..."
curl -s -X POST $BASE_URL/api/v1/flashcards/1/review \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"quality":4}' | python3 -m json.tool 2>/dev/null

# 7. 获取学习进度
echo ""
echo "7️⃣  获取学习进度..."
curl -s -H "Authorization: Bearer $TOKEN" \
  $BASE_URL/api/v1/study-sets/$STUDYSET_ID/progress | python3 -m json.tool 2>/dev/null

# 8. 获取待复习卡片
echo ""
echo "8️⃣  获取待复习卡片..."
curl -s -H "Authorization: Bearer $TOKEN" \
  "$BASE_URL/api/v1/flashcards/due?limit=10" | python3 -m json.tool 2>/dev/null

echo ""
echo "✅ 测试完成！"
