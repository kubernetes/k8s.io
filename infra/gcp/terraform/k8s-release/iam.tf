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

/*
Ensure audit logging is enabled for Secret Manager.
*/
module "audit_log_config" {
  source  = "terraform-google-modules/iam/google//modules/audit_config"
  version = "~> 8.2"

  project = module.project.project_id

  audit_log_config = [
    {
      service          = "secretmanager.googleapis.com"
      log_type         = "DATA_READ"
      exempted_members = []
    }
  ]
}

module "iam" {
  source  = "terraform-google-modules/iam/google//modules/projects_iam"
  version = "~> 8.2"

  projects = [module.project.project_id]

  mode = "authoritative"

  bindings = {
    "roles/cloudbuild.builds.editor" = [
      "group:k8s-infra-release-editors@kubernetes.io",
      "serviceAccount:${google_service_account.downloadkubernetes_submitter.email}",
    ]
    # The level 3 signing build in k8s-releng-prod reads the records of the
    # stage builds it signs the provenance of.
    "roles/cloudbuild.builds.viewer" = [
      "serviceAccount:krel-provenance-builder@k8s-releng-prod.iam.gserviceaccount.com",
      "serviceAccount:krel-provenance-mock-builder@k8s-releng-prod.iam.gserviceaccount.com",
    ]
    "roles/cloudbuild.workerPoolUser" = [
      "group:k8s-infra-release-editors@kubernetes.io",
    ]
    "roles/owner" = [
      "group:k8s-infra-release-admins@kubernetes.io",
    ]
    "roles/storage.admin" = [
      "group:k8s-infra-release-editors@kubernetes.io",
    ]
    "roles/secretmanager.secretAccessor" = [
      "serviceAccount:304687256732@cloudbuild.gserviceaccount.com"
    ]
    "roles/viewer" = [
      "group:k8s-infra-release-viewers@kubernetes.io",
      "group:k8s-infra-release-editors@kubernetes.io",
    ]
    "roles/serviceusage.serviceUsageConsumer" = [
      "group:k8s-infra-release-editors@kubernetes.io",
    ]
  }
}
