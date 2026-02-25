import os
from pydantic_settings import BaseSettings


class Settings(BaseSettings):
    SERVICE_NAME: str = "intent-gate-psim"
    ENVIRONMENT: str = "development"
    LOG_LEVEL: str = "INFO"
    
    PORT: int = 8080
    
    REDIS_HOST: str = "localhost"
    REDIS_PORT: int = 6379
    REDIS_PASSWORD: str | None = None
    REDIS_DB: int = 0
    
    DIT_STORE_GRPC_ADDR: str = "localhost:50051"
    ATTESTATION_SERVICE_URL: str = "http://localhost:8081"
    
    MODEL_PATH: str | None = None
    
    SIMULATION_TIMEOUT_MS: int = 500
    MAX_CONCURRENT_SIMULATIONS: int = 100
    
    class Config:
        env_file = ".env"


settings = Settings()
