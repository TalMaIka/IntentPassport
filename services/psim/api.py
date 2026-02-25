from datetime import datetime, timezone
from typing import Optional
import uuid

from fastapi import APIRouter, HTTPException, Request
from pydantic import BaseModel
import structlog

from rules.engine import SimulationResult

logger = structlog.get_logger()

router = APIRouter()


class SimulationRequest(BaseModel):
    did: str
    target_resource: str
    requested_permissions: list[str]
    context: Optional[dict] = None


class SimulationResponse(BaseModel):
    simulation_id: str
    did: str
    predicted_intent: dict
    timestamp: str
    latency_ms: float


class BatchSimulationRequest(BaseModel):
    requests: list[SimulationRequest]


class BatchSimulationResponse(BaseModel):
    results: list[SimulationResponse]
    total_latency_ms: float


@router.post("/simulate", response_model=SimulationResponse)
async def simulate(request: SimulationRequest, req: Request):
    start_time = datetime.now(timezone.utc)
    
    rule_engine = req.app.state.rule_engine
    predictor = req.app.state.predictor
    redis_client = req.app.state.redis_client
    
    cached = await redis_client.client.hgetall(f"dit:{request.did}")
    dit = {k.decode(): v.decode() for k, v in cached.items()} if cached else None
    
    if not dit:
        logger.warning("DIT not found, using minimal context", did=request.did)
        dit = {"did": request.did, "type": "unknown"}
    
    sim_request = {
        "did": request.did,
        "action": {
            "type": "secret-request",
            "target": request.target_resource,
        },
        "context": request.context or {},
    }
    
    rule_result = rule_engine.evaluate(sim_request, dit)
    
    if rule_result.confidence < 0.9:
        ml_result = predictor.predict(sim_request, dit)
        result = combine_results(rule_result, ml_result)
    else:
        result = rule_result
    
    end_time = datetime.now(timezone.utc)
    latency_ms = (end_time - start_time).total_seconds() * 1000
    
    return SimulationResponse(
        simulation_id=result.simulation_id,
        did=request.did,
        predicted_intent={
            "action": result.action,
            "confidence": result.confidence,
            "top_signals": result.top_signals,
            "risk_score": result.risk_score,
        },
        timestamp=end_time.isoformat(),
        latency_ms=latency_ms,
    )


@router.post("/simulate/batch", response_model=BatchSimulationResponse)
async def simulate_batch(request: BatchSimulationRequest, req: Request):
    start_time = datetime.now(timezone.utc)
    
    results = []
    for sim_request in request.requests:
        result = await simulate(sim_request, req)
        results.append(result)
    
    end_time = datetime.now(timezone.utc)
    total_latency_ms = (end_time - start_time).total_seconds() * 1000
    
    return BatchSimulationResponse(
        results=results,
        total_latency_ms=total_latency_ms,
    )


@router.get("/rules")
async def list_rules(req: Request):
    rule_engine = req.app.state.rule_engine
    return {"rules": rule_engine.list_rules()}


@router.get("/model/info")
async def model_info(req: Request):
    predictor = req.app.state.predictor
    return predictor.get_model_info()


def combine_results(rule_result: SimulationResult, ml_result: SimulationResult) -> SimulationResult:
    rule_weight = 0.6
    ml_weight = 0.4
    
    if rule_result.action == ml_result.action:
        combined_confidence = rule_result.confidence * rule_weight + ml_result.confidence * ml_weight
        combined_signals = list(set(rule_result.top_signals + ml_result.top_signals))[:5]
        return SimulationResult(
            action=rule_result.action,
            confidence=min(combined_confidence, 1.0),
            top_signals=combined_signals,
            risk_score=(rule_result.risk_score + ml_result.risk_score) / 2,
            simulation_id=rule_result.simulation_id,
        )
    
    if rule_result.confidence > ml_result.confidence:
        return rule_result
    return ml_result
