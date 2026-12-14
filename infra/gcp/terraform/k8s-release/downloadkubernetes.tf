/*
Copyright 2026 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

// Runs the downloadkubernetes build of the dl.k8s.io and dl.k8s.dev pages
resource "google_service_account" "downloadkubernetes_builder" {
  project      = module.project.project_id
  account_id   = "downloadkubernetes-builder"
  display_name = "downloadkubernetes Builder"
}

resource "google_service_account_iam_member" "downloadkubernetes_builder" {
  service_account_id = google_service_account.downloadkubernetes_builder.name
  role               = "roles/iam.serviceAccountUser"
  member             = "serviceAccount:${google_service_account.downloadkubernetes_submitter.email}"
}

// Submits the downloadkubernetes build from the downloadkubernetes Prow jobs
resource "google_service_account" "downloadkubernetes_submitter" {
  project      = module.project.project_id
  account_id   = "downloadkubernetes-submitter"
  display_name = "downloadkubernetes Submitter"
}

resource "google_service_account_iam_member" "downloadkubernetes_submitter_workload_identity" {
  service_account_id = google_service_account.downloadkubernetes_submitter.name
  role               = "roles/iam.workloadIdentityUser"
  member             = "serviceAccount:k8s-infra-prow-build-trusted.svc.id.goog[test-pods/downloadkubernetes]"
}

data "google_secret_manager_secret" "fastly_purge_token" {
  project   = module.project.project_id
  secret_id = "fastly-purge-token"
}

resource "google_secret_manager_secret_iam_member" "downloadkubernetes_fastly_purge_token" {
  project   = module.project.project_id
  secret_id = data.google_secret_manager_secret.fastly_purge_token.id
  role      = "roles/secretmanager.secretAccessor"
  member    = "serviceAccount:${google_service_account.downloadkubernetes_builder.email}"
}
