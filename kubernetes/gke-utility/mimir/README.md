# Monitoring stack

Metrics for the Prow build clusters, Fastly, Mimir and Boskos are stored in Grafana Mimir and shown in Grafana. Both run in the `gke-utility` cluster.

- Grafana: <https://monitoring.prow.k8s.io>
- Mimir push/query endpoint: `https://mimir.prow.k8s.io`
- Argo CD: [`mimir-gke-utility`](https://argo.k8s.io/applications/mimir-gke-utility), [`monitoring-gke-utility`](https://argo.k8s.io/applications/monitoring-gke-utility)

## Flow

1. Each build cluster runs kube-prometheus-stack with Prometheus in agent mode. They scrape metrics and remote-writes to `https://mimir.prow.k8s.io/api/v1/push`.
2. Every cluster sends to the single tenant `prow` (`X-Scope-OrgID: prow`) and adds the external labels `cluster` and `cloud`.
3. Mimir writes incoming samples to Google Managed Kafka (topic `mimir-ingest`). Ingesters consume from Kafka and upload blocks to the `k8s-infra-prow-mimir` GCS bucket.
4. The Mimir ruler evaluates the `prow:*` recording rules and the alert rules, and sends alerts to the Alertmanager in the `monitoring` namespace, which posts to `#k8s-infra-alerts` on Slack.
5. Grafana queries Mimir through the `mimir-gateway` service.

Clusters sending metrics: `gke-utility`, `gke-prow-build`, `eks-prow-build`, `aks-prow-build`, `ibm-ppc64le`, `ibm-s390x`.

## Directories

| What | Path |
| --- | --- |
| Mimir Helm values | `kubernetes/gke-utility/helm/mimir.yaml` |
| Mimir manifests (credentials, HTTPRoute, rules) | `kubernetes/gke-utility/mimir/` |
| Recording rules | `kubernetes/gke-utility/mimir/rules/prow.yaml` |
| Alert rules | `kubernetes/gke-utility/mimir/rules/alerts.yaml` |
| Grafana, Alertmanager and gke-utility Prometheus values | `kubernetes/gke-utility/helm/monitoring.yaml` |
| Dashboards and Slack routing | `kubernetes/gke-utility/monitoring/` |
| Build cluster agent values | `kubernetes/<cluster>/helm/monitoring.yaml` |
| Argo CD ApplicationSets | `kubernetes/apps/mimir.yaml`, `kubernetes/apps/monitoring.yaml` |
| Kafka, GCS bucket, IAM | `infra/gcp/terraform/k8s-infra-prow/` (`kafka.tf`, `buckets.tf`, `iam.tf`) |

## Adding a cluster

1. Add the cluster name to the list in `kubernetes/apps/monitoring.yaml`.
2. Create `kubernetes/<cluster>/helm/monitoring.yaml`. Copy `kubernetes/aks-prow-build/helm/monitoring.yaml` and change `externalLabels`:
   - `prometheus.agentMode: true`
   - `externalLabels` with `cluster: <cluster>` and `cloud: <gcp|aws|azure|ibm>`
   - `remoteWrite` to `https://mimir.prow.k8s.io/api/v1/push` with the `mimir-credentials` secret and `X-Scope-OrgID: prow`
3. Create `kubernetes/<cluster>/monitoring/secrets.yaml` with an `ExternalSecret` named `mimir-credentials` that pulls `username` and `password` from the `mimir-credentials` secret in Secret Manager, through the cluster's `ClusterSecretStore`.
4. After Argo CD syncs, check the cluster shows up in the `cluster` variable on the Prow dashboards. The `ClusterNotSendingMetrics` alert fires if it stops sending.

## Adding a dashboard
1. Add the json document to a folder under `kubernetes/gke-utility/monitoring/` and list it in the matching `configMapGenerator` in `kustomization.yaml`.
2. For a new Grafana folder, add a `ConfigMap` to `dashboards.yaml` with the label `grafana_dashboard: "1"` and the annotation `grafana_folder: <Folder>`, and a matching `configMapGenerator` entry with `behavior: merge`.

## Adding a rule or alert

1. Add it to `rules/prow.yaml` (recording rules) or `rules/alerts.yaml` (alerts).
