package io.intentgate.jenkins.listener;

import hudson.Extension;
import hudson.model.Cause;
import hudson.model.Result;
import hudson.model.Run;
import hudson.model.TaskListener;
import hudson.model.listeners.RunListener;
import hudson.scm.SCM;
import hudson.triggers.SCMTrigger;
import hudson.triggers.TimerTrigger;
import io.intentgate.jenkins.config.IntentGateConfiguration;
import io.intentgate.jenkins.model.TelemetryEvent;
import io.intentgate.jenkins.telemetry.TelemetryEmitter;
import jenkins.model.Jenkins;
import org.jenkinsci.plugins.workflow.job.WorkflowJob;
import org.jenkinsci.plugins.workflow.job.WorkflowRun;

import java.security.MessageDigest;
import java.util.HashMap;
import java.util.List;
import java.util.Map;
import java.util.logging.Level;
import java.util.logging.Logger;

@Extension
public class IntentGateRunListener extends RunListener<Run<?, ?>> {

    private static final Logger LOGGER = Logger.getLogger(IntentGateRunListener.class.getName());
    private final Map<String, Long> buildStartTimes = new HashMap<>();

    @Override
    public void onStarted(Run<?, ?> run, TaskListener listener) {
        if (!isEnabled()) return;

        try {
            String buildId = getBuildId(run);
            buildStartTimes.put(buildId, System.currentTimeMillis());

            TelemetryEvent event = createBaseEvent(run);

            TelemetryEvent.EventAction action = new TelemetryEvent.EventAction();
            action.setType("build-start");
            action.setOutcome("pending");

            Map<String, Object> metadata = new HashMap<>();
            metadata.put("jenkinsUrl", getJenkinsUrl());
            metadata.put("jobUrl", run.getUrl());
            action.setMetadata(metadata);

            event.setAction(action);

            TelemetryEmitter.getInstance().emit(event);

            LOGGER.fine("Emitted build-start event for " + buildId);
        } catch (Exception e) {
            LOGGER.log(Level.WARNING, "Failed to emit build-start event", e);
        }
    }

    @Override
    public void onCompleted(Run<?, ?> run, TaskListener listener) {
        if (!isEnabled()) return;

        try {
            String buildId = getBuildId(run);
            Long startTime = buildStartTimes.remove(buildId);

            TelemetryEvent event = createBaseEvent(run);

            TelemetryEvent.EventAction action = new TelemetryEvent.EventAction();
            action.setType("build-end");

            Result result = run.getResult();
            if (result != null) {
                if (result == Result.SUCCESS) {
                    action.setOutcome("success");
                } else if (result == Result.FAILURE) {
                    action.setOutcome("failure");
                } else if (result == Result.ABORTED) {
                    action.setOutcome("denied");
                } else {
                    action.setOutcome("pending");
                }
            }

            if (startTime != null) {
                action.setDuration(System.currentTimeMillis() - startTime);
            }

            Map<String, Object> metadata = new HashMap<>();
            metadata.put("result", result != null ? result.toString() : "UNKNOWN");
            action.setMetadata(metadata);

            event.setAction(action);

            TelemetryEmitter.getInstance().emit(event);

            LOGGER.fine("Emitted build-end event for " + buildId);
        } catch (Exception e) {
            LOGGER.log(Level.WARNING, "Failed to emit build-end event", e);
        }
    }

    private TelemetryEvent createBaseEvent(Run<?, ?> run) {
        TelemetryEvent event = new TelemetryEvent();

        TelemetryEvent.EventSource source = new TelemetryEvent.EventSource();
        source.setId(getBuildId(run));
        event.setSource(source);

        TelemetryEvent.EventContext context = new TelemetryEvent.EventContext();
        context.setPipelineName(run.getParent().getFullName());
        context.setBuildNumber(run.getNumber());
        context.setTriggerUser(getTriggerUser(run));
        context.setTriggerType(getTriggerType(run));

        if (run instanceof WorkflowRun) {
            WorkflowRun workflowRun = (WorkflowRun) run;
            WorkflowJob job = workflowRun.getParent();

            try {
                String pipelineScript = job.getDefinition().toString();
                context.setCodeHash(computeHash(pipelineScript));
            } catch (Exception e) {
                LOGGER.fine("Could not compute code hash: " + e.getMessage());
            }
        }

        Map<String, String> scmInfo = getScmInfo(run);
        if (scmInfo != null) {
            context.setRepoUrl(scmInfo.get("repoUrl"));
            context.setCommitHash(scmInfo.get("commitHash"));
            context.setBranch(scmInfo.get("branch"));
        }

        event.setContext(context);

        return event;
    }

    private String getBuildId(Run<?, ?> run) {
        return run.getParent().getFullName().replaceAll("[^a-zA-Z0-9_-]", "-") +
                "-" + run.getNumber();
    }

    private String getTriggerUser(Run<?, ?> run) {
        List<Cause> causes = run.getCauses();
        for (Cause cause : causes) {
            if (cause instanceof Cause.UserIdCause) {
                return ((Cause.UserIdCause) cause).getUserId();
            }
        }
        return "system";
    }

    private String getTriggerType(Run<?, ?> run) {
        List<Cause> causes = run.getCauses();
        for (Cause cause : causes) {
            if (cause instanceof Cause.UserIdCause) {
                return "manual";
            } else if (cause instanceof SCMTrigger.SCMTriggerCause) {
                return "push";
            } else if (cause instanceof TimerTrigger.TimerTriggerCause) {
                return "schedule";
            } else if (cause instanceof Cause.RemoteCause) {
                return "webhook";
            } else if (cause instanceof Cause.UpstreamCause) {
                return "api";
            }
        }
        return "manual";
    }

    private Map<String, String> getScmInfo(Run<?, ?> run) {
        try {
            Map<String, String> envVars = run.getEnvironment(TaskListener.NULL);
            Map<String, String> scmInfo = new HashMap<>();

            if (envVars.containsKey("GIT_URL")) {
                scmInfo.put("repoUrl", envVars.get("GIT_URL"));
            }
            if (envVars.containsKey("GIT_COMMIT")) {
                scmInfo.put("commitHash", envVars.get("GIT_COMMIT"));
            }
            if (envVars.containsKey("GIT_BRANCH")) {
                scmInfo.put("branch", envVars.get("GIT_BRANCH"));
            }

            return scmInfo.isEmpty() ? null : scmInfo;
        } catch (Exception e) {
            return null;
        }
    }

    private String computeHash(String content) {
        try {
            MessageDigest md = MessageDigest.getInstance("SHA-256");
            byte[] hash = md.digest(content.getBytes());
            StringBuilder sb = new StringBuilder("sha256:");
            for (byte b : hash) {
                sb.append(String.format("%02x", b));
            }
            return sb.toString();
        } catch (Exception e) {
            return null;
        }
    }

    private String getJenkinsUrl() {
        Jenkins jenkins = Jenkins.getInstanceOrNull();
        if (jenkins != null) {
            return jenkins.getRootUrl();
        }
        return "unknown";
    }

    private boolean isEnabled() {
        IntentGateConfiguration config = IntentGateConfiguration.get();
        return config != null && config.isEnabled();
    }
}
