from dataclasses import dataclass
from datetime import datetime, timezone
from typing import Optional
import uuid

import numpy as np
import structlog

try:
    import onnxruntime as ort
    ONNX_AVAILABLE = True
except ImportError:
    ONNX_AVAILABLE = False

try:
    import xgboost as xgb
    XGBOOST_AVAILABLE = True
except ImportError:
    XGBOOST_AVAILABLE = False

from rules.engine import SimulationResult

logger = structlog.get_logger()


@dataclass
class FeatureVector:
    action_sequence_embedding: list[float]
    temporal_features: list[float]
    provenance_features: list[float]
    resource_features: list[float]
    
    def to_array(self) -> np.ndarray:
        return np.concatenate([
            self.action_sequence_embedding,
            self.temporal_features,
            self.provenance_features,
            self.resource_features,
        ])


class IntentPredictor:
    ACTION_LABELS = ["read", "write", "execute", "delete", "admin"]
    
    def __init__(self, model_path: Optional[str] = None):
        self.model_path = model_path
        self.onnx_session = None
        self.xgb_model = None
        self.model_loaded = False
        
        if model_path:
            self._load_model(model_path)
        else:
            logger.info("No model path provided, using heuristic predictor")
    
    def _load_model(self, path: str):
        if path.endswith(".onnx") and ONNX_AVAILABLE:
            try:
                self.onnx_session = ort.InferenceSession(path)
                self.model_loaded = True
                logger.info("Loaded ONNX model", path=path)
            except Exception as e:
                logger.error("Failed to load ONNX model", error=str(e))
        elif path.endswith(".json") and XGBOOST_AVAILABLE:
            try:
                self.xgb_model = xgb.Booster()
                self.xgb_model.load_model(path)
                self.model_loaded = True
                logger.info("Loaded XGBoost model", path=path)
            except Exception as e:
                logger.error("Failed to load XGBoost model", error=str(e))
    
    def predict(self, request: dict, dit: dict | None) -> SimulationResult:
        features = self._extract_features(request, dit)
        
        if self.model_loaded:
            return self._model_predict(features)
        else:
            return self._heuristic_predict(features, request, dit)
    
    def _extract_features(self, request: dict, dit: dict | None) -> FeatureVector:
        action_embedding = self._compute_action_embedding(dit)
        
        temporal = self._extract_temporal_features(request)
        
        provenance = self._extract_provenance_features(request, dit)
        
        resource = self._extract_resource_features(request)
        
        return FeatureVector(
            action_sequence_embedding=action_embedding,
            temporal_features=temporal,
            provenance_features=provenance,
            resource_features=resource,
        )
    
    def _compute_action_embedding(self, dit: dict | None) -> list[float]:
        embedding = [0.0] * 16
        
        if not dit:
            return embedding
        
        action_counts = {
            "build-start": 0, "build-end": 0,
            "secret-request": 0, "secret-access": 0,
            "deploy": 0, "api-call": 0,
        }
        
        return embedding
    
    def _extract_temporal_features(self, request: dict) -> list[float]:
        now = datetime.now(timezone.utc)
        
        hour_sin = np.sin(2 * np.pi * now.hour / 24)
        hour_cos = np.cos(2 * np.pi * now.hour / 24)
        
        day_sin = np.sin(2 * np.pi * now.weekday() / 7)
        day_cos = np.cos(2 * np.pi * now.weekday() / 7)
        
        is_weekend = 1.0 if now.weekday() >= 5 else 0.0
        is_business_hours = 1.0 if 9 <= now.hour <= 17 else 0.0
        
        return [hour_sin, hour_cos, day_sin, day_cos, is_weekend, is_business_hours]
    
    def _extract_provenance_features(self, request: dict, dit: dict | None) -> list[float]:
        context = request.get("context", {})
        
        has_code_hash = 1.0 if context.get("codeHash") else 0.0
        has_commit_hash = 1.0 if context.get("commitHash") else 0.0
        has_pipeline = 1.0 if context.get("pipelineName") else 0.0
        
        trigger_type_map = {
            "push": 0.0, "pull_request": 0.2, "schedule": 0.4,
            "manual": 0.6, "api": 0.8, "webhook": 1.0,
        }
        trigger_encoded = trigger_type_map.get(context.get("triggerType", ""), 0.5)
        
        code_hash_match = 0.0
        if dit and context.get("codeHash") == dit.get("codeHash"):
            code_hash_match = 1.0
        
        return [has_code_hash, has_commit_hash, has_pipeline, trigger_encoded, code_hash_match]
    
    def _extract_resource_features(self, request: dict) -> list[float]:
        action = request.get("action", {})
        target = action.get("target", "").lower()
        
        is_secret = 1.0 if "secret" in target else 0.0
        is_database = 1.0 if any(x in target for x in ["db", "database", "rds"]) else 0.0
        is_storage = 1.0 if any(x in target for x in ["s3", "storage", "bucket"]) else 0.0
        is_compute = 1.0 if any(x in target for x in ["ec2", "lambda", "ecs"]) else 0.0
        
        is_prod = 1.0 if any(x in target for x in ["prod", "production"]) else 0.0
        is_staging = 1.0 if any(x in target for x in ["staging", "stage"]) else 0.0
        is_dev = 1.0 if any(x in target for x in ["dev", "development"]) else 0.0
        
        return [is_secret, is_database, is_storage, is_compute, is_prod, is_staging, is_dev]
    
    def _model_predict(self, features: FeatureVector) -> SimulationResult:
        feature_array = features.to_array().reshape(1, -1)
        
        if self.onnx_session:
            input_name = self.onnx_session.get_inputs()[0].name
            output = self.onnx_session.run(None, {input_name: feature_array.astype(np.float32)})
            probabilities = output[0][0]
        elif self.xgb_model:
            dmatrix = xgb.DMatrix(feature_array)
            probabilities = self.xgb_model.predict(dmatrix)[0]
        else:
            probabilities = [0.6, 0.2, 0.1, 0.05, 0.05]
        
        action_idx = int(np.argmax(probabilities))
        confidence = float(probabilities[action_idx])
        
        sorted_indices = np.argsort(probabilities)[::-1]
        top_signals = [
            f"ml-{self.ACTION_LABELS[i]}-{probabilities[i]:.2f}"
            for i in sorted_indices[:3]
        ]
        
        risk_score = 1.0 - confidence
        if self.ACTION_LABELS[action_idx] in ["admin", "delete"]:
            risk_score = min(1.0, risk_score + 0.2)
        
        return SimulationResult(
            action=self.ACTION_LABELS[action_idx],
            confidence=confidence,
            top_signals=top_signals,
            risk_score=risk_score,
        )
    
    def _heuristic_predict(self, features: FeatureVector, request: dict, dit: dict | None) -> SimulationResult:
        action = request.get("action", {})
        action_type = action.get("type", "").lower()
        
        if "delete" in action_type:
            predicted_action = "delete"
            confidence = 0.7
        elif "write" in action_type or "put" in action_type or "create" in action_type:
            predicted_action = "write"
            confidence = 0.7
        elif "exec" in action_type or "run" in action_type:
            predicted_action = "execute"
            confidence = 0.65
        else:
            predicted_action = "read"
            confidence = 0.6
        
        temporal = features.temporal_features
        if temporal[4] == 1.0:  # is_weekend
            confidence *= 0.9
        if temporal[5] == 0.0:  # not business hours
            confidence *= 0.95
        
        provenance = features.provenance_features
        if provenance[4] == 1.0:  # code_hash_match
            confidence = min(1.0, confidence * 1.2)
        
        top_signals = ["heuristic-action-type"]
        if provenance[4] == 1.0:
            top_signals.append("code-hash-match")
        if temporal[5] == 1.0:
            top_signals.append("business-hours")
        
        resource = features.resource_features
        risk_score = 0.3
        if resource[4] == 1.0:  # is_prod
            risk_score += 0.3
        if resource[0] == 1.0:  # is_secret
            risk_score += 0.1
        
        return SimulationResult(
            action=predicted_action,
            confidence=confidence,
            top_signals=top_signals[:5],
            risk_score=min(1.0, risk_score),
        )
    
    def get_model_info(self) -> dict:
        return {
            "model_loaded": self.model_loaded,
            "model_path": self.model_path,
            "model_type": "onnx" if self.onnx_session else "xgboost" if self.xgb_model else "heuristic",
            "action_labels": self.ACTION_LABELS,
            "feature_dimensions": {
                "action_embedding": 16,
                "temporal": 6,
                "provenance": 5,
                "resource": 7,
            },
        }
