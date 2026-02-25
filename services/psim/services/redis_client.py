from typing import Optional

import redis.asyncio as redis
import structlog

logger = structlog.get_logger()


class RedisClient:
    def __init__(
        self,
        host: str = "localhost",
        port: int = 6379,
        password: Optional[str] = None,
        db: int = 0,
    ):
        self.host = host
        self.port = port
        self.password = password
        self.db = db
        self.client: Optional[redis.Redis] = None
    
    async def connect(self):
        self.client = redis.Redis(
            host=self.host,
            port=self.port,
            password=self.password,
            db=self.db,
            decode_responses=False,
        )
        
        await self.client.ping()
        logger.info("Connected to Redis", host=self.host, port=self.port)
    
    async def close(self):
        if self.client:
            await self.client.close()
            logger.info("Redis connection closed")
    
    async def get_dit(self, did: str) -> Optional[dict]:
        if not self.client:
            return None
        
        data = await self.client.hgetall(f"dit:{did}")
        if data:
            return {k.decode(): v.decode() for k, v in data.items()}
        return None
    
    async def cache_simulation_result(self, simulation_id: str, result: dict, ttl: int = 60):
        if not self.client:
            return
        
        import json
        await self.client.setex(
            f"simulation:{simulation_id}",
            ttl,
            json.dumps(result),
        )
    
    async def get_cached_simulation(self, simulation_id: str) -> Optional[dict]:
        if not self.client:
            return None
        
        import json
        data = await self.client.get(f"simulation:{simulation_id}")
        if data:
            return json.loads(data)
        return None
