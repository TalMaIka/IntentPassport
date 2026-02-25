from dataclasses import dataclass, field
from datetime import datetime, timezone
from typing import Callable, Optional
import uuid

import structlog

logger = structlog.get_logger()


@dataclass
class SimulationResult:
    action: str
    confidence: float
    top_signals: list[str]
    risk_score: float
    simulation_id: str = field(default_factory=lambda: str(uuid.uuid4()))


@dataclass
class Rule:
    name: str
    description: str
    priority: int
    condition: Callable[[dict, dict | None], bool]
    action: str
    confidence: float
    signals: list[str]
    risk_modifier: float = 0.0


class RuleEngine:
    def __init__(self):
        self.rules: list[Rule] = []
        self._load_default_rules()
    
    def _load_default_rules(self):
        self.rules = [
            Rule(
                name="same_pipeline_same_code",
                description="Same pipeline with matching code hash - low risk read",
                priority=100,
                condition=self._same_pipeline_same_code,
                action="read",
                confidence=0.95,
                signals=["pipeline-history", "code-hash-match"],
                risk_modifier=-0.2,
            ),
            Rule(
                name="known_scheduled_job",
                description="Known scheduled job within expected time window",
                priority=90,
                condition=self._known_scheduled_job,
                action="read",
                confidence=0.92,
                signals=["schedule-match", "time-pattern"],
                risk_modifier=-0.15,
            ),
            Rule(
                name="first_time_resource_access",
                description="First time accessing this resource",
                priority=80,
                condition=self._first_time_resource,
                action="read",
                confidence=0.6,
                signals=["new-resource-target"],
                risk_modifier=0.3,
            ),
            Rule(
                name="high_sensitivity_resource",
                description="Accessing high sensitivity resource",
                priority=85,
                condition=self._high_sensitivity_resource,
                action="read",
                confidence=0.7,
                signals=["high-sensitivity-target"],
                risk_modifier=0.4,
            ),
            Rule(
                name="anomalous_time_pattern",
                description="Access at unusual time",
                priority=70,
                condition=self._anomalous_time,
                action="read",
                confidence=0.5,
                signals=["anomalous-time"],
                risk_modifier=0.25,
            ),
            Rule(
                name="write_operation_detected",
                description="Write or modify operation detected",
                priority=75,
                condition=self._write_operation,
                action="write",
                confidence=0.8,
                signals=["write-intent"],
                risk_modifier=0.2,
            ),
            Rule(
                name="admin_operation_detected",
                description="Administrative operation detected",
                priority=95,
                condition=self._admin_operation,
                action="admin",
                confidence=0.85,
                signals=["admin-intent"],
                risk_modifier=0.5,
            ),
            Rule(
                name="default_read",
                description="Default rule - assume read intent",
                priority=0,
                condition=lambda req, dit: True,
                action="read",
                confidence=0.5,
                signals=["default"],
                risk_modifier=0.1,
            ),
        ]
        
        self.rules.sort(key=lambda r: r.priority, reverse=True)
    
    def _same_pipeline_same_code(self, request: dict, dit: dict | None) -> bool:
        if not dit:
            return False
        
        context = request.get("context", {})
        pipeline_name = context.get("pipelineName", "")
        code_hash = context.get("codeHash", "")
        
        dit_pipeline = dit.get("pipelineName", "")
        dit_code_hash = dit.get("codeHash", "")
        
        return pipeline_name and pipeline_name == dit_pipeline and code_hash == dit_code_hash
    
    def _known_scheduled_job(self, request: dict, dit: dict | None) -> bool:
        context = request.get("context", {})
        trigger_type = context.get("triggerType", "")
        
        return trigger_type == "schedule"
    
    def _first_time_resource(self, request: dict, dit: dict | None) -> bool:
        if not dit:
            return True
        
        action = request.get("action", {})
        target = action.get("target", "")
        
        if not target:
            return False
        
        known_targets = dit.get("targets", "").split(",") if dit.get("targets") else []
        return target not in known_targets
    
    def _high_sensitivity_resource(self, request: dict, dit: dict | None) -> bool:
        action = request.get("action", {})
        target = action.get("target", "").lower()
        
        high_sensitivity_patterns = [
            "prod", "production",
            "admin", "root",
            "master", "main",
            "secret", "credential",
            "key", "token",
            "password", "auth",
        ]
        
        return any(pattern in target for pattern in high_sensitivity_patterns)
    
    def _anomalous_time(self, request: dict, dit: dict | None) -> bool:
        now = datetime.now(timezone.utc)
        hour = now.hour
        
        return hour < 6 or hour > 22
    
    def _write_operation(self, request: dict, dit: dict | None) -> bool:
        action = request.get("action", {})
        action_type = action.get("type", "").lower()
        
        write_patterns = ["write", "put", "post", "update", "modify", "create", "delete"]
        return any(pattern in action_type for pattern in write_patterns)
    
    def _admin_operation(self, request: dict, dit: dict | None) -> bool:
        action = request.get("action", {})
        metadata = action.get("metadata", {})
        
        if metadata.get("admin") or metadata.get("privileged"):
            return True
        
        secret_request = action.get("secretRequest", {})
        permissions = secret_request.get("requestedPermissions", [])
        
        admin_patterns = ["admin", "root", "iam:", "sts:assume", "kms:decrypt"]
        return any(
            any(pattern in perm.lower() for pattern in admin_patterns)
            for perm in permissions
        )
    
    def evaluate(self, request: dict, dit: dict | None) -> SimulationResult:
        matching_rules: list[Rule] = []
        
        for rule in self.rules:
            try:
                if rule.condition(request, dit):
                    matching_rules.append(rule)
                    logger.debug("Rule matched", rule=rule.name, priority=rule.priority)
            except Exception as e:
                logger.warning("Rule evaluation error", rule=rule.name, error=str(e))
        
        if not matching_rules:
            return SimulationResult(
                action="read",
                confidence=0.3,
                top_signals=["no-rules-matched"],
                risk_score=0.5,
            )
        
        top_rule = matching_rules[0]
        
        all_signals = []
        total_risk_modifier = 0.0
        for rule in matching_rules[:3]:
            all_signals.extend(rule.signals)
            total_risk_modifier += rule.risk_modifier
        
        unique_signals = list(dict.fromkeys(all_signals))[:5]
        
        base_risk = 0.3
        final_risk = max(0.0, min(1.0, base_risk + total_risk_modifier))
        
        logger.info(
            "Rule evaluation complete",
            top_rule=top_rule.name,
            action=top_rule.action,
            confidence=top_rule.confidence,
            risk_score=final_risk,
        )
        
        return SimulationResult(
            action=top_rule.action,
            confidence=top_rule.confidence,
            top_signals=unique_signals,
            risk_score=final_risk,
        )
    
    def add_rule(self, rule: Rule):
        self.rules.append(rule)
        self.rules.sort(key=lambda r: r.priority, reverse=True)
    
    def remove_rule(self, name: str):
        self.rules = [r for r in self.rules if r.name != name]
    
    def list_rules(self) -> list[dict]:
        return [
            {
                "name": r.name,
                "description": r.description,
                "priority": r.priority,
                "action": r.action,
                "confidence": r.confidence,
            }
            for r in self.rules
        ]
