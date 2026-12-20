package dev.carteiro.api.delivery;

import org.apache.kafka.clients.consumer.ConsumerRecord;
import org.springframework.kafka.annotation.KafkaListener;
import org.springframework.stereotype.Component;
import tools.jackson.databind.json.JsonMapper;

@Component
class DeliveryEventListener {

    private final DeliveryService service;
    private final JsonMapper json;

    DeliveryEventListener(DeliveryService service, JsonMapper json) {
        this.service = service;
        this.json = json;
    }

    @KafkaListener(topics = "${carteiro.topics.delivery}", concurrency = "${CARTEIRO_DELIVERY_CONSUMERS:2}")
    void onDelivery(ConsumerRecord<String, String> record) {
        service.apply(json.readValue(record.value(), DeliveryEvent.class));
    }
}
