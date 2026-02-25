package io.intentgate.jenkins.model;

import com.fasterxml.jackson.annotation.JsonInclude;
import com.fasterxml.jackson.annotation.JsonProperty;

import java.time.Instant;
import java.util.Map;
import java.util.UUID;

@JsonInclude(JsonInclude.Include.NON_NULL)
public class TelemetryEvent {

    @JsonProperty("eventId")
    private String eventId;

    @JsonProperty("timestamp")
    private String timestamp;

    @JsonProperty("source")
    private EventSource source;

    @JsonProperty("context")
    private EventContext context;

    @JsonProperty("action")
    private EventAction action;

    @JsonProperty("tracing")
    private TracingInfo tracing;

    public TelemetryEvent() {
        this.eventId = UUID.randomUUID().toString();
        this.timestamp = Instant.now().toString();
    }

    public static class EventSource {
        @JsonProperty("type")
        private String type = "jenkins";

        @JsonProperty("id")
        private String id;

        @JsonProperty("did")
        private String did;

        @JsonProperty("collector")
        private CollectorInfo collector;

        public EventSource() {
            this.collector = new CollectorInfo();
        }

        public void setId(String id) {
            this.id = id;
            this.did = "did:intent:job:" + id;
        }

        public String getId() {
            return id;
        }

        public String getDid() {
            return did;
        }
    }

    public static class CollectorInfo {
        @JsonProperty("name")
        private String name = "intent-gate-jenkins-plugin";

        @JsonProperty("version")
        private String version = "1.0.0";
    }

    public static class EventContext {
        @JsonProperty("pipelineName")
        private String pipelineName;

        @JsonProperty("buildNumber")
        private Integer buildNumber;

        @JsonProperty("triggerUser")
        private String triggerUser;

        @JsonProperty("triggerType")
        private String triggerType;

        @JsonProperty("repoUrl")
        private String repoUrl;

        @JsonProperty("commitHash")
        private String commitHash;

        @JsonProperty("codeHash")
        private String codeHash;

        @JsonProperty("branch")
        private String branch;

        @JsonProperty("environment")
        private String environment;

        public void setPipelineName(String pipelineName) {
            this.pipelineName = pipelineName;
        }

        public void setBuildNumber(Integer buildNumber) {
            this.buildNumber = buildNumber;
        }

        public void setTriggerUser(String triggerUser) {
            this.triggerUser = triggerUser;
        }

        public void setTriggerType(String triggerType) {
            this.triggerType = triggerType;
        }

        public void setRepoUrl(String repoUrl) {
            this.repoUrl = repoUrl;
        }

        public void setCommitHash(String commitHash) {
            this.commitHash = commitHash;
        }

        public void setCodeHash(String codeHash) {
            this.codeHash = codeHash;
        }

        public void setBranch(String branch) {
            this.branch = branch;
        }

        public void setEnvironment(String environment) {
            this.environment = environment;
        }
    }

    public static class EventAction {
        @JsonProperty("type")
        private String type;

        @JsonProperty("target")
        private String target;

        @JsonProperty("outcome")
        private String outcome;

        @JsonProperty("duration")
        private Long duration;

        @JsonProperty("metadata")
        private Map<String, Object> metadata;

        @JsonProperty("secretRequest")
        private SecretRequestInfo secretRequest;

        public void setType(String type) {
            this.type = type;
        }

        public void setTarget(String target) {
            this.target = target;
        }

        public void setOutcome(String outcome) {
            this.outcome = outcome;
        }

        public void setDuration(Long duration) {
            this.duration = duration;
        }

        public void setMetadata(Map<String, Object> metadata) {
            this.metadata = metadata;
        }

        public void setSecretRequest(SecretRequestInfo secretRequest) {
            this.secretRequest = secretRequest;
        }
    }

    public static class SecretRequestInfo {
        @JsonProperty("secretId")
        private String secretId;

        @JsonProperty("secretType")
        private String secretType;

        @JsonProperty("requestedPermissions")
        private String[] requestedPermissions;

        public void setSecretId(String secretId) {
            this.secretId = secretId;
        }

        public void setSecretType(String secretType) {
            this.secretType = secretType;
        }

        public void setRequestedPermissions(String[] requestedPermissions) {
            this.requestedPermissions = requestedPermissions;
        }
    }

    public static class TracingInfo {
        @JsonProperty("traceId")
        private String traceId;

        @JsonProperty("spanId")
        private String spanId;

        @JsonProperty("parentSpanId")
        private String parentSpanId;

        public void setTraceId(String traceId) {
            this.traceId = traceId;
        }

        public void setSpanId(String spanId) {
            this.spanId = spanId;
        }

        public void setParentSpanId(String parentSpanId) {
            this.parentSpanId = parentSpanId;
        }
    }

    public void setSource(EventSource source) {
        this.source = source;
    }

    public void setContext(EventContext context) {
        this.context = context;
    }

    public void setAction(EventAction action) {
        this.action = action;
    }

    public void setTracing(TracingInfo tracing) {
        this.tracing = tracing;
    }

    public String getEventId() {
        return eventId;
    }

    public EventSource getSource() {
        return source;
    }

    public EventContext getContext() {
        return context;
    }

    public EventAction getAction() {
        return action;
    }
}
