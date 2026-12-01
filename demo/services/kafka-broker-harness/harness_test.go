// Demo harness (PROTO-023): wraps the TEST-ONLY in-process Kafka stub broker
// (pkg/protocol/asyncapi/kafkatest) into a form the AsyncAPI Kafka demo leg
// (demo/demos/23-asyncapi-kafka.sh) can serve for the REAL bin/openapi-cli
// binary. kafkatest.Start needs a *testing.T, so the wrapper runs as a Go
// test: `go test ./demo/services/kafka-broker-harness -run
// TestServeKafkaStubBroker -count=1 -v` with DEMO_KAFKA_HARNESS=1.
//
// Contract with the demo script (all via env, no flags):
//
//	DEMO_KAFKA_HARNESS=1                     arm the harness (else: skip, so
//	                                         plain `go test ./...` stays fast)
//	DEMO_KAFKA_HARNESS_ADDR_FILE             path to write "host:port" to once
//	                                         the loopback listener is serving
//	DEMO_KAFKA_HARNESS_TOPIC                 topic to pre-create (the stub keeps
//	                                         auto-creation OFF for the metadata
//	                                         path producers consult first)
//	DEMO_KAFKA_HARNESS_STOP_FILE             graceful stop: exit 0 when present
//	DEMO_KAFKA_HARNESS_MAX_LIFE              hard wall-clock bound (default 120s)
//	                                         so a crashed script can never leave
//	                                         a broker behind — the demo is
//	                                         bounded by design, no infinite poll
//
// No containers, no external broker, no external network: the stub speaks the
// real Kafka wire protocol on 127.0.0.1 only. The kafkatest closure guard
// (production binaries must not link the stub) is untouched: this wrapper is
// test-only code living under demo/, and the demo drives the prebuilt
// bin/openapi-cli, which never imports kafkatest.
package kafkaharness

import (
	"os"
	"testing"
	"time"

	kafkatest "github.com/wojons/muster/pkg/protocol/asyncapi/kafkatest"
)

func TestServeKafkaStubBroker(t *testing.T) {
	if os.Getenv("DEMO_KAFKA_HARNESS") != "1" {
		t.Skip("demo harness: armed only by demo/demos/23-asyncapi-kafka.sh (DEMO_KAFKA_HARNESS=1)")
	}
	addrFile := os.Getenv("DEMO_KAFKA_HARNESS_ADDR_FILE")
	topic := os.Getenv("DEMO_KAFKA_HARNESS_TOPIC")
	stopFile := os.Getenv("DEMO_KAFKA_HARNESS_STOP_FILE")
	if addrFile == "" || topic == "" {
		t.Fatalf("harness needs DEMO_KAFKA_HARNESS_ADDR_FILE and DEMO_KAFKA_HARNESS_TOPIC")
	}
	maxLife := 120 * time.Second
	if v := os.Getenv("DEMO_KAFKA_HARNESS_MAX_LIFE"); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d > 0 {
			maxLife = d
		}
	}

	// One partition: publish/consume ordering in the demo is then
	// deterministic (earliest → latest), matching what the NDJSON assertions
	// expect.
	stub := kafkatest.Start(t, 1)
	stub.CreateTopic(topic)

	if err := os.WriteFile(addrFile, []byte(stub.Addr()), 0o600); err != nil {
		t.Fatalf("harness: write addr file %s: %v", addrFile, err)
	}
	t.Logf("kafka stub broker ready at %s (topic %q, max life %s)", stub.Addr(), topic, maxLife)

	deadline := time.Now().Add(maxLife)
	for time.Now().Before(deadline) {
		if stopFile != "" {
			if _, err := os.Stat(stopFile); err == nil {
				t.Logf("harness: stop file seen, shutting the broker down")
				return // clean exit through kafkatest.Start's t.Cleanup
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	// Max life reached: return so the process exits and frees the port. The
	// demo script fails loudly on its next CLI call if it still needed the
	// broker — bounded, never a hang.
	t.Logf("harness: max life %s reached, stopping broker", maxLife)
}
