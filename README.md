NATS JetStream config

````hookr_nats:
image: nats:2.10-alpine
container_name: hookr_nats
command: [
"-js",
"-m",
"8222",
"--user",
"${NATS_USER}",
"--pass",
"${NATS_PASSWORD}",
] # -js: Jetstream -m: monitoring port 8222
ports: - 8222:8222 - 4222:4222
volumes: - nats_data:/data
healthcheck:
test:
[
"CMD-SHELL",
"wget --spider -q http://localhost:8222/healthz || exit 1",
]
interval: 10s
timeout: 5s
retries: 5
start_period: 10s```
````
