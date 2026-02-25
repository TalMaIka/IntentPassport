import asyncio
import signal
import sys
from contextlib import asynccontextmanager

import structlog
import uvicorn
from fastapi import FastAPI
from prometheus_client import make_asgi_app

from config import settings
from api import router
from rules.engine import RuleEngine
from ml.predictor import IntentPredictor
from services.redis_client import RedisClient

logger = structlog.get_logger()

rule_engine: RuleEngine | None = None
predictor: IntentPredictor | None = None
redis_client: RedisClient | None = None


@asynccontextmanager
async def lifespan(app: FastAPI):
    global rule_engine, predictor, redis_client
    
    logger.info("Starting PSim Engine", service=settings.SERVICE_NAME)
    
    redis_client = RedisClient(
        host=settings.REDIS_HOST,
        port=settings.REDIS_PORT,
        password=settings.REDIS_PASSWORD,
        db=settings.REDIS_DB,
    )
    await redis_client.connect()
    
    rule_engine = RuleEngine()
    predictor = IntentPredictor(model_path=settings.MODEL_PATH)
    
    app.state.rule_engine = rule_engine
    app.state.predictor = predictor
    app.state.redis_client = redis_client
    
    asyncio.create_task(subscribe_to_requests())
    
    logger.info("PSim Engine started successfully")
    
    yield
    
    logger.info("Shutting down PSim Engine")
    await redis_client.close()


async def subscribe_to_requests():
    global redis_client, rule_engine, predictor
    
    pubsub = redis_client.client.pubsub()
    await pubsub.subscribe("psim:requests")
    
    logger.info("Subscribed to psim:requests channel")
    
    async for message in pubsub.listen():
        if message["type"] == "message":
            try:
                await process_request(message["data"])
            except Exception as e:
                logger.error("Error processing request", error=str(e))


async def process_request(data: bytes):
    import json
    from datetime import datetime, timezone
    
    request = json.loads(data)
    event_id = request.get("eventId")
    did = request.get("did")
    
    logger.info("Processing PSim request", event_id=event_id, did=did)
    
    dit = await get_dit_from_cache(did)
    
    rule_result = rule_engine.evaluate(request, dit)
    
    if rule_result.confidence >= 0.9:
        result = rule_result
    else:
        ml_result = predictor.predict(request, dit)
        result = combine_results(rule_result, ml_result)
    
    response = {
        "eventId": event_id,
        "did": did,
        "timestamp": datetime.now(timezone.utc).isoformat(),
        "predictedIntent": {
            "action": result.action,
            "confidence": result.confidence,
            "topSignals": result.top_signals,
            "riskScore": result.risk_score,
        },
        "simulationId": result.simulation_id,
    }
    
    await redis_client.client.publish("attestation:requests", json.dumps(response))
    logger.info("PSim result published", event_id=event_id, action=result.action)


async def get_dit_from_cache(did: str) -> dict | None:
    import json
    
    cached = await redis_client.client.hgetall(f"dit:{did}")
    if cached:
        return {k.decode(): v.decode() for k, v in cached.items()}
    return None


def combine_results(rule_result, ml_result):
    from rules.engine import SimulationResult
    
    rule_weight = 0.6
    ml_weight = 0.4
    
    if rule_result.action == ml_result.action:
        combined_confidence = rule_result.confidence * rule_weight + ml_result.confidence * ml_weight
        combined_signals = list(set(rule_result.top_signals + ml_result.top_signals))[:5]
    else:
        if rule_result.confidence > ml_result.confidence:
            return rule_result
        return ml_result
    
    return SimulationResult(
        action=rule_result.action,
        confidence=min(combined_confidence, 1.0),
        top_signals=combined_signals,
        risk_score=(rule_result.risk_score + ml_result.risk_score) / 2,
        simulation_id=rule_result.simulation_id,
    )


app = FastAPI(
    title="Intent Gate PSim Engine",
    description="Predictive Simulation Engine for Intent Attestations",
    version="1.0.0",
    lifespan=lifespan,
)

metrics_app = make_asgi_app()
app.mount("/metrics", metrics_app)

app.include_router(router, prefix="/api/v1")


@app.get("/health")
async def health():
    return {"status": "healthy"}


@app.get("/ready")
async def ready():
    return {"status": "ready"}


def handle_shutdown(signum, frame):
    logger.info("Received shutdown signal")
    sys.exit(0)


if __name__ == "__main__":
    signal.signal(signal.SIGINT, handle_shutdown)
    signal.signal(signal.SIGTERM, handle_shutdown)
    
    uvicorn.run(
        "main:app",
        host="0.0.0.0",
        port=settings.PORT,
        reload=settings.ENVIRONMENT == "development",
    )
