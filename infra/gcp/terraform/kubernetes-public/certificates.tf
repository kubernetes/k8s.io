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

resource "google_certificate_manager_dns_authorization" "k8s" {
  name        = "dns-authz-k8s-io"
  description = "*.k8s.io challenge"
  domain      = "k8s.io"
  type        = "PER_PROJECT_RECORD"
  project     = data.google_project.project.project_id
}

resource "google_certificate_manager_dns_authorization" "kubernetes" {
  name        = "dns-authz-kubernetes-io"
  description = "*.kubernetes.io challenge"
  domain      = "kubernetes.io"
  type        = "PER_PROJECT_RECORD"
  project     = data.google_project.project.project_id
}

resource "google_certificate_manager_certificate" "kubernetes" {
  name        = "kubernetes-certificates"
  description = "Kubernetes Certificates"
  project     = data.google_project.project.project_id
  managed {
    domains = [
      "k8s.io",
      "*.k8s.io",
      "kubernetes.io",
      "*.kubernetes.io"
    ]
    dns_authorizations = [
      google_certificate_manager_dns_authorization.k8s.id,
      google_certificate_manager_dns_authorization.kubernetes.id,
    ]
  }
}

resource "google_certificate_manager_certificate_map" "kubernetes" {
  project = data.google_project.project.project_id
  name    = "kubernetes-certificates"
}
resource "google_certificate_manager_certificate_map_entry" "kubernetes" {
  project      = data.google_project.project.project_id
  name         = "kubernetes-certificates"
  map          = google_certificate_manager_certificate_map.kubernetes.name
  certificates = [google_certificate_manager_certificate.kubernetes.id]
  matcher      = "PRIMARY"
}
