package io.intentgate.jenkins.config;

import hudson.Extension;
import hudson.util.FormValidation;
import jenkins.model.GlobalConfiguration;
import net.sf.json.JSONObject;
import org.kohsuke.stapler.DataBoundSetter;
import org.kohsuke.stapler.QueryParameter;
import org.kohsuke.stapler.StaplerRequest;

@Extension
public class IntentGateConfiguration extends GlobalConfiguration {

    private String kafkaBrokers = "localhost:9092";
    private String kafkaTopic = "telemetry-events";
    private String ingestEndpoint = "http://localhost:8080";
    private boolean enabled = true;
    private String issuerDid = "did:intent:issuer:jenkins";

    public IntentGateConfiguration() {
        load();
    }

    public static IntentGateConfiguration get() {
        return GlobalConfiguration.all().get(IntentGateConfiguration.class);
    }

    public String getKafkaBrokers() {
        return kafkaBrokers;
    }

    @DataBoundSetter
    public void setKafkaBrokers(String kafkaBrokers) {
        this.kafkaBrokers = kafkaBrokers;
        save();
    }

    public String getKafkaTopic() {
        return kafkaTopic;
    }

    @DataBoundSetter
    public void setKafkaTopic(String kafkaTopic) {
        this.kafkaTopic = kafkaTopic;
        save();
    }

    public String getIngestEndpoint() {
        return ingestEndpoint;
    }

    @DataBoundSetter
    public void setIngestEndpoint(String ingestEndpoint) {
        this.ingestEndpoint = ingestEndpoint;
        save();
    }

    public boolean isEnabled() {
        return enabled;
    }

    @DataBoundSetter
    public void setEnabled(boolean enabled) {
        this.enabled = enabled;
        save();
    }

    public String getIssuerDid() {
        return issuerDid;
    }

    @DataBoundSetter
    public void setIssuerDid(String issuerDid) {
        this.issuerDid = issuerDid;
        save();
    }

    public FormValidation doCheckKafkaBrokers(@QueryParameter String value) {
        if (value == null || value.trim().isEmpty()) {
            return FormValidation.error("Kafka brokers cannot be empty");
        }
        return FormValidation.ok();
    }

    public FormValidation doCheckKafkaTopic(@QueryParameter String value) {
        if (value == null || value.trim().isEmpty()) {
            return FormValidation.error("Kafka topic cannot be empty");
        }
        return FormValidation.ok();
    }

    @Override
    public boolean configure(StaplerRequest req, JSONObject json) throws FormException {
        req.bindJSON(this, json);
        save();
        return true;
    }

    @Override
    public String getDisplayName() {
        return "Intent Gate Configuration";
    }
}
