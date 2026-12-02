job "nomad-state-metrics" {
  # Run a single instance. Every exporter polls the whole cluster, so more
  # than one just multiplies API load and duplicates series.
  type = "service"

  group "exporter" {
    count = 1

    network {
      port "metrics" {}
      port "telemetry" {}
    }

    task "nomad-state-metrics" {
      driver = "docker"

      config {
        image = "ghcr.io/bhope/nomad-state-metrics:v0.1.7"
        ports = ["metrics", "telemetry"]

        args = [
          "-nomad-address", "http://${attr.unique.network.ip-address}:4646",
          "-port", "${NOMAD_PORT_metrics}",
          "-telemetry-port", "${NOMAD_PORT_telemetry}",
          "-poll-interval", "30s",
          "-log-level", "info",
        ]
      }

      resources {
        cpu    = 50
        memory = 64
      }

      service {
        name = "nomad-state-metrics"
        port = "metrics"
        tags = ["prometheus"]

        check {
          type     = "http"
          path     = "/healthz"
          port     = "telemetry"
          interval = "15s"
          timeout  = "3s"
        }
      }
    }
  }
}
