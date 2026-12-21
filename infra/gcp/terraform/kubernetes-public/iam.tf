/*
Copyright 2024 The Kubernetes Authors.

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

module "iam" {
  source  = "terraform-google-modules/iam/google//modules/projects_iam"
  version = "~> 8.0"

  projects = ["kubernetes-public"]

  mode = "authoritative"

  bindings = {
    "roles/container.admin" = [
      "serviceAccount:argocd@k8s-infra-prow.iam.gserviceaccount.com",
    ]
    "roles/secretmanager.secretAccessor" = [
      "serviceAccount:kubernetes-external-secrets@kubernetes-public.iam.gserviceaccount.com",
      "principal://iam.googleapis.com/projects/16065310909/locations/global/workloadIdentityPools/k8s-infra-prow.svc.id.goog/subject/ns/external-secrets/sa/external-secrets",
      "principal://iam.googleapis.com/projects/127754664067/locations/global/workloadIdentityPools/kubernetes-public.svc.id.goog/subject/ns/external-secrets/sa/external-secrets",
    ]
    "roles/dns.admin" = [
      "group:k8s-infra-dns-admins@kubernetes.io",
      "principal://iam.googleapis.com/projects/16065310909/locations/global/workloadIdentityPools/k8s-infra-prow.svc.id.goog/subject/ns/cert-manager/sa/cert-manager",
      "principal://iam.googleapis.com/projects/180382678033/locations/global/workloadIdentityPools/k8s-infra-prow-build-trusted.svc.id.goog/subject/ns/test-pods/sa/dns-updater",
    ]
    "roles/dns.reader" = [
      "principal://iam.googleapis.com/projects/773781448124/locations/global/workloadIdentityPools/k8s-infra-prow-build.svc.id.goog/subject/ns/test-pods/sa/dns-reader",
    ]
    "roles/bigquery.admin" = [
      "serviceAccount:datadog@k8s-infra-seed.iam.gserviceaccount.com"
    ]
  }
}
