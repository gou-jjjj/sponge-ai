from fastapi import FastAPI
from fastapi.middleware.cors import CORSMiddleware
from app.api import router

app = FastAPI(
    title="Sponge.AI - AI Service",
    description="AI服务，提供LLM集成和智能学习功能",
    version="1.0.0"
)

# CORS配置
app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],  # 生产环境应该限制具体域名
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)

# 注册路由
app.include_router(router, prefix="/api/v1")

@app.get("/health")
async def health_check():
    return {
        "status": "ok",
        "message": "Sponge.AI AI Service is running"
    }

@app.get("/")
async def root():
    return {
        "name": "Sponge.AI AI Service",
        "version": "1.0.0",
        "docs": "/docs"
    }
