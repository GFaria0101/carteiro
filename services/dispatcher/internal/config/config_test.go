package config

import "testing"

func TestDefaults(t *testing.T) {
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.TopicOutbound != "email.outbound" || c.MaxAttempts != 5 || c.SMTPPort != 25 || c.Workers != 2 {
		t.Fatalf("%+v", c)
	}
}

func TestEventHubsSettings(t *testing.T) {
	t.Setenv("KAFKA_SECURITY_PROTOCOL", "sasl_ssl")
	t.Setenv("KAFKA_BROKERS", "ns.servicebus.windows.net:9093")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.KafkaSecurityProtocol != "SASL_SSL" || c.KafkaBrokers[0] != "ns.servicebus.windows.net:9093" {
		t.Fatalf("%+v", c)
	}
}

func TestInvalidValuesAreRejected(t *testing.T) {
	for k, v := range map[string]string{"KAFKA_SECURITY_PROTOCOL": "SSL", "MAX_ATTEMPTS": "0", "SMTP_PORT": "abc", "RETRY_BASE": "rápido"} {
		t.Run(k, func(t *testing.T) {
			t.Setenv(k, v)
			if _, err := Load(); err == nil {
				t.Fatalf("%s=%s deveria ser recusado", k, v)
			}
		})
	}
}
