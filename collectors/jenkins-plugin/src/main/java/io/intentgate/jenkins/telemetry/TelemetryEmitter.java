package io.intentgate.jenkins.telemetry;

import com.fasterxml.jackson.databind.ObjectMapper;
import io.intentgate.jenkins.config.IntentGateConfiguration;
import io.intentgate.jenkins.model.TelemetryEvent;
import org.apache.kafka.clients.producer.KafkaProducer;
import org.apache.kafka.clients.producer.ProducerConfig;
import org.apache.kafka.clients.producer.ProducerRecord;
import org.apache.kafka.common.serialization.StringSerializer;

import java.util.Properties;
import java.util.concurrent.CompletableFuture;
import java.util.logging.Level;
import java.util.logging.Logger;

public class TelemetryEmitter {

    private static final Logger LOGGER = Logger.getLogger(TelemetryEmitter.class.getName());
    private static TelemetryEmitter instance;

    private KafkaProducer<String, String> producer;
    private final ObjectMapper objectMapper;
    private String topic;
    private boolean initialized;

    private TelemetryEmitter() {
        this.objectMapper = new ObjectMapper();
        this.initialized = false;
    }

    public static synchronized TelemetryEmitter getInstance() {
        if (instance == null) {
            instance = new TelemetryEmitter();
        }
        return instance;
    }

    public synchronized void initialize() {
        if (initialized) {
            return;
        }

        IntentGateConfiguration config = IntentGateConfiguration.get();
        if (config == null || !config.isEnabled()) {
            LOGGER.info("Intent Gate telemetry is disabled");
            return;
        }

        try {
            Properties props = new Properties();
            props.put(ProducerConfig.BOOTSTRAP_SERVERS_CONFIG, config.getKafkaBrokers());
            props.put(ProducerConfig.KEY_SERIALIZER_CLASS_CONFIG, StringSerializer.class.getName());
            props.put(ProducerConfig.VALUE_SERIALIZER_CLASS_CONFIG, StringSerializer.class.getName());
            props.put(ProducerConfig.ACKS_CONFIG, "1");
            props.put(ProducerConfig.RETRIES_CONFIG, 3);
            props.put(ProducerConfig.LINGER_MS_CONFIG, 10);
            props.put(ProducerConfig.BATCH_SIZE_CONFIG, 16384);

            this.producer = new KafkaProducer<>(props);
            this.topic = config.getKafkaTopic();
            this.initialized = true;

            LOGGER.info("Intent Gate telemetry emitter initialized with brokers: " + config.getKafkaBrokers());
        } catch (Exception e) {
            LOGGER.log(Level.SEVERE, "Failed to initialize Kafka producer", e);
        }
    }

    public CompletableFuture<Void> emit(TelemetryEvent event) {
        if (!initialized || producer == null) {
            initialize();
            if (!initialized) {
                return CompletableFuture.completedFuture(null);
            }
        }

        return CompletableFuture.runAsync(() -> {
            try {
                String json = objectMapper.writeValueAsString(event);
                String key = event.getSource() != null ? event.getSource().getId() : event.getEventId();

                ProducerRecord<String, String> record = new ProducerRecord<>(topic, key, json);
                producer.send(record, (metadata, exception) -> {
                    if (exception != null) {
                        LOGGER.log(Level.WARNING, "Failed to send telemetry event", exception);
                    } else {
                        LOGGER.fine("Telemetry event sent to partition " + metadata.partition() +
                                " at offset " + metadata.offset());
                    }
                });
            } catch (Exception e) {
                LOGGER.log(Level.WARNING, "Failed to emit telemetry event", e);
            }
        });
    }

    public synchronized void shutdown() {
        if (producer != null) {
            producer.flush();
            producer.close();
            producer = null;
            initialized = false;
            LOGGER.info("Intent Gate telemetry emitter shut down");
        }
    }
}
