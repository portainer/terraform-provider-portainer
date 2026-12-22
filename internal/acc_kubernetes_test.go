package internal

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Acceptance tests of the Kubernetes tier: PORTAINER_ACC_K8S_ENV_ID names a
// Kubernetes environment (k3d, through the Portainer agent on CE or an Edge
// agent on BE). They replace the e2e-tests/kubernetes_* and
// e2e-tests/data_kubernetes_* suites.

// accK8sPath is the Kubernetes API of environment env behind Portainer.
func accK8sPath(env, path string) string { return "/endpoints/" + env + "/kubernetes" + path }

// accK8sGone is a CheckDestroy for an object of the Kubernetes API. It waits
// out finalizers (a PersistentVolumeClaim keeps kubernetes.io/pvc-protection
// for a moment after the delete).
func accK8sGone(t *testing.T, env, path string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		var status int
		var body []byte
		if accWaitFor(time.Minute, 2*time.Second, func() bool {
			status, body = accAPIRaw(t, http.MethodGet, accK8sPath(env, path), nil)
			return status == http.StatusNotFound
		}) {
			return nil
		}
		return fmt.Errorf("%s still exists after destroy (HTTP %d): %s", path, status, body)
	}
}

// accK8sManifestCase applies one manifest-based resource (full cycle: apply,
// empty plan, destroy) and checks the object is gone afterwards.
func accK8sManifestCase(t *testing.T, typ, envAttr, namespace, manifest, apiPath string) {
	t.Helper()
	env := accK8sEnvID(t)
	ns := ""
	if namespace != "" {
		ns = fmt.Sprintf("  namespace   = %q\n", namespace)
	}
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{{
			Config: accConfig(`
resource %q "m" {
  %s = %s
%s  manifest = <<-YAML
%s
YAML
}`, typ, envAttr, env, ns, manifest),
			Check: func(*terraform.State) error {
				accAPI(t, http.MethodGet, accK8sPath(env, apiPath), nil)
				return nil
			},
		}},
		CheckDestroy: accK8sGone(t, env, apiPath),
	})
}

// TestAccKubernetesApplication_deployment: e2e-tests/kubernetes_application.
func TestAccKubernetesApplication_deployment(t *testing.T) {
	name := accName("app")
	accK8sManifestCase(t, "portainer_kubernetes_application", "endpoint_id", "default", fmt.Sprintf(`apiVersion: apps/v1
kind: Deployment
metadata:
  name: %[1]s
spec:
  selector:
    matchLabels:
      app: %[1]s
  replicas: 2
  template:
    metadata:
      labels:
        app: %[1]s
    spec:
      containers:
      - name: nginx
        image: nginx:1.14.2
        ports:
        - containerPort: 80`, name), "/apis/apps/v1/namespaces/default/deployments/"+name)
}

// TestAccKubernetesClusterRole_manifest: e2e-tests/kubernetes_clusterrole.
func TestAccKubernetesClusterRole_manifest(t *testing.T) {
	name := accName("clusterrole")
	accK8sManifestCase(t, "portainer_kubernetes_clusterrole", "endpoint_id", "", fmt.Sprintf(`apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: %s
rules:
  - apiGroups: ["", "apps", "autoscaling", "batch", "extensions", "policy", "rbac.authorization.k8s.io"]
    resources: ["pods", "configmaps", "deployments", "events", "jobs", "namespaces", "nodes", "services"]
    verbs: ["get", "list", "watch", "create", "update", "patch", "delete"]`, name),
		"/apis/rbac.authorization.k8s.io/v1/clusterroles/"+name)
}

// TestAccKubernetesClusterRoleBinding_manifest:
// e2e-tests/kubernetes_clusterrolebinding.
func TestAccKubernetesClusterRoleBinding_manifest(t *testing.T) {
	name := accName("crb")
	accK8sManifestCase(t, "portainer_kubernetes_clusterrolebinding", "endpoint_id", "", fmt.Sprintf(`apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRoleBinding
metadata:
  name: %s
subjects:
- namespace: default
  kind: ServiceAccount
  name: api-service-account
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: ClusterRole
  name: view`, name), "/apis/rbac.authorization.k8s.io/v1/clusterrolebindings/"+name)
}

// TestAccKubernetesCronJob_manifest: e2e-tests/kubernetes_cronjob.
func TestAccKubernetesCronJob_manifest(t *testing.T) {
	name := accName("cron")
	accK8sManifestCase(t, "portainer_kubernetes_cronjob", "endpoint_id", "default", fmt.Sprintf(`apiVersion: batch/v1
kind: CronJob
metadata:
  name: %s
spec:
  schedule: "* * * * *"
  jobTemplate:
    spec:
      template:
        spec:
          containers:
          - name: hello
            image: busybox:1.28
            imagePullPolicy: IfNotPresent
            command: ["/bin/sh", "-c", "date; echo Hello from the Kubernetes cluster"]
          restartPolicy: OnFailure`, name), "/apis/batch/v1/namespaces/default/cronjobs/"+name)
}

// TestAccKubernetesJob_manifest: e2e-tests/kubernetes_job.
func TestAccKubernetesJob_manifest(t *testing.T) {
	name := accName("job")
	accK8sManifestCase(t, "portainer_kubernetes_job", "endpoint_id", "default", fmt.Sprintf(`apiVersion: batch/v1
kind: Job
metadata:
  name: %s
spec:
  template:
    spec:
      containers:
      - name: pi
        image: perl:5.34.0
        command: ["perl", "-Mbignum=bpi", "-wle", "print bpi(2000)"]
      restartPolicy: Never
  backoffLimit: 4`, name), "/apis/batch/v1/namespaces/default/jobs/"+name)
}

// TestAccKubernetesRole_manifest: e2e-tests/kubernetes_role.
func TestAccKubernetesRole_manifest(t *testing.T) {
	name := accName("role")
	accK8sManifestCase(t, "portainer_kubernetes_role", "endpoint_id", "default", fmt.Sprintf(`apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: %s
  namespace: default
rules:
  - apiGroups: [""]
    resources: ["pods"]
    verbs: ["get", "list", "create", "update"]`, name), "/apis/rbac.authorization.k8s.io/v1/namespaces/default/roles/"+name)
}

// TestAccKubernetesRoleBinding_manifest: e2e-tests/kubernetes_rolebinding.
func TestAccKubernetesRoleBinding_manifest(t *testing.T) {
	name := accName("rb")
	accK8sManifestCase(t, "portainer_kubernetes_rolebinding", "endpoint_id", "default", fmt.Sprintf(`apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: %s
  namespace: default
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: demo-role
subjects:
  - namespace: default
    kind: ServiceAccount
    name: demo-user`, name), "/apis/rbac.authorization.k8s.io/v1/namespaces/default/rolebindings/"+name)
}

// TestAccKubernetesSecret_manifest: e2e-tests/kubernetes_secret.
func TestAccKubernetesSecret_manifest(t *testing.T) {
	name := accName("secret")
	accK8sManifestCase(t, "portainer_kubernetes_secret", "endpoint_id", "default", fmt.Sprintf(`apiVersion: v1
kind: Secret
metadata:
  name: %s
data:
  .secret-file: dmFsdWUtMg0KDQo=`, name), "/api/v1/namespaces/default/secrets/"+name)
}

// TestAccKubernetesService_manifest: e2e-tests/kubernetes_service.
func TestAccKubernetesService_manifest(t *testing.T) {
	name := accName("svc")
	accK8sManifestCase(t, "portainer_kubernetes_service", "endpoint_id", "default", fmt.Sprintf(`apiVersion: v1
kind: Service
metadata:
  name: %s
spec:
  type: ClusterIP
  selector:
    app: nginx
  ports:
    - port: 8080
      targetPort: 80`, name), "/api/v1/namespaces/default/services/"+name)
}

// TestAccKubernetesServiceAccount_manifest: e2e-tests/kubernetes_serviceaccounts.
func TestAccKubernetesServiceAccount_manifest(t *testing.T) {
	name := accName("sa")
	accK8sManifestCase(t, "portainer_kubernetes_serviceaccounts", "endpoint_id", "default", fmt.Sprintf(`apiVersion: v1
kind: ServiceAccount
metadata:
  name: %s
  namespace: default`, name), "/api/v1/namespaces/default/serviceaccounts/"+name)
}

// TestAccKubernetesStorage_manifest: e2e-tests/kubernetes_storage.
func TestAccKubernetesStorage_manifest(t *testing.T) {
	name := accName("sc")
	accK8sManifestCase(t, "portainer_kubernetes_storage", "endpoint_id", "", fmt.Sprintf(`allowVolumeExpansion: true
apiVersion: storage.k8s.io/v1
kind: StorageClass
metadata:
  name: %s
provisioner: dobs.csi.digitalocean.com
reclaimPolicy: Retain
volumeBindingMode: Immediate`, name), "/apis/storage.k8s.io/v1/storageclasses/"+name)
}

// TestAccKubernetesVolume_pvc: e2e-tests/kubernetes_volume, a claim (it stays
// Pending: no provisioner serves its class).
func TestAccKubernetesVolume_pvc(t *testing.T) {
	env := accK8sEnvID(t)
	name := accName("pvc")
	path := "/api/v1/namespaces/default/persistentvolumeclaims/" + name
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{{
			Config: accConfig(`
resource "portainer_kubernetes_volume" "v" {
  endpoint_id = %s
  namespace   = "default"
  type        = "persistent-volume-claim"
  manifest    = <<-YAML
    apiVersion: v1
    kind: PersistentVolumeClaim
    metadata:
      name: %s
    spec:
      storageClassName: my-own-sc
      accessModes:
        - ReadWriteOnce
      resources:
        requests:
          storage: 1Gi
      volumeMode: Filesystem
  YAML
}`, env, name),
			Check: func(*terraform.State) error { accAPI(t, http.MethodGet, accK8sPath(env, path), nil); return nil },
		}},
		CheckDestroy: accK8sGone(t, env, path),
	})
}

// TestAccKubernetesDeleteObject_role: e2e-tests/kubernetes_delete_object. A
// role created outside Terraform is deleted by the resource.
func TestAccKubernetesDeleteObject_role(t *testing.T) {
	env := accK8sEnvID(t)
	name := accName("doomed")
	path := "/apis/rbac.authorization.k8s.io/v1/namespaces/default/roles"
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{{
			PreConfig: func() {
				accAPI(t, http.MethodPost, accK8sPath(env, path), map[string]interface{}{
					"apiVersion": "rbac.authorization.k8s.io/v1", "kind": "Role",
					"metadata": map[string]string{"name": name, "namespace": "default"},
					"rules":    []interface{}{},
				})
			},
			Config: accConfig(`
resource "portainer_kubernetes_delete_object" "d" {
  environment_id = %s
  resource_type  = "roles"
  namespace      = "default"
  names          = [%q]
}`, env, name),
			Check: accK8sGone(t, env, path+"/"+name),
		}},
	})
}

// TestAccKubernetesDeploymentScale_cycle: e2e-tests/kubernetes_deployment_scale.
func TestAccKubernetesDeploymentScale_cycle(t *testing.T) {
	env := accK8sEnvID(t)
	accRequireVersion(t, "2.45.0", "the deployment read and scale API")
	name := accName("scale")
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{{
			Config: accConfig(`
resource "portainer_kubernetes_application" "a" {
  endpoint_id = %[1]s
  namespace   = "default"
  manifest    = <<-YAML
    apiVersion: apps/v1
    kind: Deployment
    metadata:
      name: %[2]s
    spec:
      selector:
        matchLabels:
          app: %[2]s
      replicas: 1
      template:
        metadata:
          labels:
            app: %[2]s
        spec:
          containers:
            - name: nginx
              image: nginx:1.14.2
              ports:
                - containerPort: 80
  YAML
}

resource "portainer_kubernetes_deployment_scale" "s" {
  environment_id  = %[1]s
  namespace       = "default"
  deployment_name = %[2]q
  replicas        = 2
  depends_on      = [portainer_kubernetes_application.a]
}`, env, name),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr("portainer_kubernetes_deployment_scale.s", "replicas", "2"),
				func(*terraform.State) error {
					d := accAPI(t, http.MethodGet, accK8sPath(env, "/apis/apps/v1/namespaces/default/deployments/"+name), nil)
					if got := accJSONString(accJSON(d, "spec", "replicas")); got != "2" {
						return fmt.Errorf("the deployment has %s replicas, want 2", got)
					}
					return nil
				},
			),
		}},
	})
}

// TestAccKubernetesEnvironmentConfig_driftImport:
// e2e-tests/kubernetes_environment_config. Portainer replaces the whole
// Kubernetes object of the environment on update, so the resource has to keep
// what it does not manage (the detected cluster flags), show a change made in
// the UI and import cleanly.
func TestAccKubernetesEnvironmentConfig_driftImport(t *testing.T) {
	env := accK8sEnvID(t)
	config := accConfig(`
resource "portainer_kubernetes_environment_config" "e2e" {
  endpoint_id = %s

  use_load_balancer               = true
  use_server_metrics              = false
  enable_resource_over_commit     = false
  resource_over_commit_percentage = 80
  restrict_default_namespace      = false

  storage_class {
    name                   = "local-path"
    provisioner            = "rancher.io/local-path"
    access_modes           = ["RWO"]
    allow_volume_expansion = false
  }
}`, env)
	const addr = "portainer_kubernetes_environment_config.e2e"
	kube := func(keys ...interface{}) string {
		return accJSONString(accJSON(accAPI(t, http.MethodGet, "/endpoints/"+env, nil), append([]interface{}{"Kubernetes"}, keys...)...))
	}
	var flags string
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{
			{
				PreConfig: func() { flags = kube("Flags") },
				Config:    config,
				Check: func(*terraform.State) error {
					if got := kube("Configuration", "UseLoadBalancer"); got != "true" {
						return fmt.Errorf("UseLoadBalancer was not stored (%s)", got)
					}
					if got := kube("Configuration", "StorageClasses", 0, "Name"); got != "local-path" {
						return fmt.Errorf("the storage class was not stored (%s)", got)
					}
					if got := kube("Flags"); got != flags {
						return fmt.Errorf("the detected cluster flags changed: %s -> %s", flags, got)
					}
					return nil
				},
			},
			{
				PreConfig: func() {
					k, _ := accJSON(accAPI(t, http.MethodGet, "/endpoints/"+env, nil), "Kubernetes").(map[string]interface{})
					c, _ := k["Configuration"].(map[string]interface{})
					c["RestrictDefaultNamespace"] = true
					accAPI(t, http.MethodPut, "/endpoints/"+env, map[string]interface{}{"Kubernetes": k})
				},
				Config: config,
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					accUpdate(addr),
					accBeforeEquals(addr, "restrict_default_namespace", "true"),
				}},
			},
			{Config: config, ResourceName: addr, ImportState: true, ImportStateVerify: true, ImportStateId: env},
		},
	})
}

// TestAccKubernetesHelm_release: e2e-tests/kubernetes_helm.
func TestAccKubernetesHelm_release(t *testing.T) {
	env := accK8sEnvID(t)
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{{
			Config: accConfig(`
resource "portainer_kubernetes_helm" "h" {
  environment_id = %s
  chart          = "nginx"
  name           = %q
  namespace      = "default"
  repo           = "https://charts.bitnami.com/bitnami"
  values         = ""
}`, env, accName("helm")),
			Check: resource.TestCheckResourceAttrSet("portainer_kubernetes_helm.h", "id"),
		}},
	})
}

// TestAccKubernetesIngress_basic: e2e-tests/kubernetes_ingress.
func TestAccKubernetesIngress_basic(t *testing.T) {
	env := accK8sEnvID(t)
	name := accName("ing")
	path := "/apis/networking.k8s.io/v1/namespaces/default/ingresses/" + name
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{{
			Config: accConfig(`
resource "portainer_kubernetes_ingresses" "i" {
  environment_id = %s
  namespace      = "default"
  name           = %q
  class_name     = "nginx"
  annotations    = { "kubernetes.io/ingress.class" = "nginx" }
  labels         = { app = "nginx" }
  hosts          = ["example.com"]

  tls {
    hosts       = ["example.com"]
    secret_name = "example-tls"
  }

  paths {
    host         = "example.com"
    path         = "/"
    path_type    = "Prefix"
    port         = 80
    service_name = "nginx-service"
  }
}`, env, name),
			Check: func(*terraform.State) error { accAPI(t, http.MethodGet, accK8sPath(env, path), nil); return nil },
		}},
		CheckDestroy: accK8sGone(t, env, path),
	})
}

// accTraefik is the ingress controller k3d ships.
const accTraefik = `
    name         = "traefik"
    class_name   = "traefik"
    type         = "traefik"
    availability = true
    used         = false
    new          = false`

// TestAccKubernetesIngressControllers_traefik:
// e2e-tests/kubernetes_ingresscontrollers and
// e2e-tests/kubernetes_namespace_ingresscontrollers.
func TestAccKubernetesIngressControllers_traefik(t *testing.T) {
	env := accK8sEnvID(t)
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{
			{Config: accConfig(`
resource "portainer_kubernetes_ingresscontrollers" "c" {
  environment_id = %s
  controllers {%s
  }
}`, env, accTraefik)},
			{Config: accConfig(`
resource "portainer_kubernetes_namespace_ingresscontrollers" "c" {
  environment_id = %s
  namespace      = "default"
  controllers {%s
  }
}`, env, accTraefik)},
		},
	})
}

// TestAccKubernetesManifest_drift: e2e-tests/kubernetes_manifest_drift.
// Manifest resources compare the fields their manifest sets with the live
// object: a change made outside Terraform shows up in the plan and apply puts
// it back, while what Kubernetes adds itself (defaults, canonical quantities)
// and the replica count are no drift. A changed manifest updates the object
// in place.
func TestAccKubernetesManifest_drift(t *testing.T) {
	env := accK8sEnvID(t)
	cm, app := accName("drift-config"), accName("drift-app")
	cmPath := accK8sPath(env, "/api/v1/namespaces/default/configmaps/"+cm)
	appPath := accK8sPath(env, "/apis/apps/v1/namespaces/default/deployments/"+app)
	config := func(image string, feature bool) string {
		extra := ""
		if feature {
			extra = "\n      feature: \"on\""
		}
		return accConfig(`
resource "portainer_kubernetes_configmaps" "drift" {
  endpoint_id = %[1]s
  namespace   = "default"
  manifest    = <<-YAML
    apiVersion: v1
    kind: ConfigMap
    metadata:
      name: %[2]s
    data:
      log_level: info%[5]s
  YAML
}

# The limits use the forms the API server rewrites (0.5 -> 500m).
resource "portainer_kubernetes_application" "drift" {
  endpoint_id = %[1]s
  namespace   = "default"
  manifest    = <<-YAML
    apiVersion: apps/v1
    kind: Deployment
    metadata:
      name: %[3]s
      labels:
        app: %[3]s
    spec:
      replicas: 1
      selector:
        matchLabels:
          app: %[3]s
      template:
        metadata:
          labels:
            app: %[3]s
        spec:
          containers:
            - name: web
              image: %[4]s
              resources:
                limits:
                  cpu: 0.5
                  memory: 64Mi
  YAML
}`, env, cm, app, image, extra)
	}
	// A strategic merge patch, like kubectl: it changes one container in place.
	patch := func(path, body string) {
		accAPI(t, http.MethodPatch, path, body, "Content-Type", "application/strategic-merge-patch+json")
	}
	get := func(path string, keys ...interface{}) string {
		return accJSONString(accJSON(accAPI(t, http.MethodGet, path, nil), keys...))
	}
	const cmAddr, appAddr = "portainer_kubernetes_configmaps.drift", "portainer_kubernetes_application.drift"
	var appUID, cmUID string
	expect := func(want, path string, keys ...interface{}) resource.TestCheckFunc {
		return func(*terraform.State) error {
			if got := get(path, keys...); got != want {
				return fmt.Errorf("%s %v is %s, want %s", path, keys, got, want)
			}
			return nil
		}
	}
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{
			// What Kubernetes adds itself is not drift (the plan after apply).
			{Config: config("nginx:1.29-alpine", false)},
			{
				PreConfig: func() { patch(cmPath, `{"data":{"log_level":"debug"}}`) },
				Config:    config("nginx:1.29-alpine", false),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					accUpdate(cmAddr), accBeforeContains(cmAddr, "manifest", "log_level: debug"),
				}},
				Check: expect("info", cmPath, "data", "log_level"),
			},
			{
				// Replicas belong to HPAs and portainer_kubernetes_deployment_scale.
				PreConfig: func() { patch(appPath, `{"spec":{"replicas":2}}`) },
				Config:    config("nginx:1.29-alpine", false),
				PlanOnly:  true,
			},
			{
				PreConfig: func() {
					patch(appPath, `{"spec":{"template":{"spec":{"containers":[{"name":"web","image":"nginx:1.28-alpine"}]}}}}`)
				},
				Config: config("nginx:1.29-alpine", false),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					accUpdate(appAddr), accBeforeContains(appAddr, "manifest", "image: nginx:1.28-alpine"),
				}},
				Check: func(*terraform.State) error {
					appUID, cmUID = get(appPath, "metadata", "uid"), get(cmPath, "metadata", "uid")
					return nil
				},
			},
			{
				Config: config("nginx:1.30-alpine", false),
				Check: resource.ComposeTestCheckFunc(
					func(*terraform.State) error {
						return accSame("the Deployment", appUID, get(appPath, "metadata", "uid"))
					},
					expect("nginx:1.30-alpine", appPath, "spec", "template", "spec", "containers", 0, "image"),
					expect("2", appPath, "spec", "replicas"),
				),
			},
			{
				Config: config("nginx:1.30-alpine", true),
				Check:  expect("on", cmPath, "data", "feature"),
			},
			{
				Config: config("nginx:1.30-alpine", false),
				Check: resource.ComposeTestCheckFunc(
					expect("null", cmPath, "data", "feature"),
					func(*terraform.State) error { return accSame("the ConfigMap", cmUID, get(cmPath, "metadata", "uid")) },
				),
			},
		},
	})
}

// accSame fails when an object was recreated (its UID changed).
func accSame(what, before, after string) error {
	if before != after {
		return fmt.Errorf("%s was recreated instead of updated (uid %s -> %s)", what, before, after)
	}
	return nil
}

// TestAccKubernetesManifestDryRun: e2e-tests/kubernetes_manifest_dry_run. A
// valid manifest passes the server-side dry run, an invalid one is reported as
// failing; nothing is created.
func TestAccKubernetesManifestDryRun(t *testing.T) {
	env := accK8sEnvID(t)
	accRequireVersion(t, "2.45.0", "the Kubernetes manifest dry run")
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{{
			Config: accConfig(`
data "portainer_kubernetes_manifest_dry_run" "valid" {
  environment_id  = %[1]s
  namespace       = "default"
  fail_on_invalid = true
  manifests = [<<-YAML
    apiVersion: v1
    kind: ConfigMap
    metadata:
      name: dry-run-config
    data:
      LOG_LEVEL: info
  YAML
  ]
}

data "portainer_kubernetes_manifest_dry_run" "invalid" {
  environment_id = %[1]s
  namespace      = "default"
  manifests = [<<-YAML
    apiVersion: v1
    kind: ConfigMap
    metadata:
      name: "Invalid_Name_With_Underscores"
    data:
      LOG_LEVEL: info
  YAML
  ]
}`, env),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr("data.portainer_kubernetes_manifest_dry_run.valid", "passed", "true"),
				accPositive("data.portainer_kubernetes_manifest_dry_run.invalid", "failed_count"),
			),
		}},
	})
}

// TestAccKubernetesCRDDataSource: e2e-tests/data_kubernetes_crd. Listing CRDs
// is a Business Edition API; Community Edition has no such route.
func TestAccKubernetesCRDDataSource(t *testing.T) {
	env := accK8sEnvID(t)
	accRequireBE(t, "listing custom resource definitions")
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{{
			Config: accConfig(`
data "portainer_kubernetes_crd" "all" {
  environment_id = %[1]s
}`, env),
			Check: resource.TestCheckResourceAttrSet("data.portainer_kubernetes_crd.all", "crds.#"),
		}},
	})
}

// TestAccKubernetesReadOnlyDataSources: e2e-tests/data_kubernetes_cluster_readonly
// and e2e-tests/data_kubernetes_workloads.
func TestAccKubernetesReadOnlyDataSources(t *testing.T) {
	env := accK8sEnvID(t)
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{{
			Config: accConfig(`
data "portainer_kubernetes_cluster" "c" {
  environment_id = %[1]s
}

data "portainer_kubernetes_nodes" "c" {
  environment_id = %[1]s
}

data "portainer_kubernetes_events" "c" {
  environment_id = %[1]s
}

data "portainer_kubernetes_persistent_volumes" "c" {
  environment_id = %[1]s
}

data "portainer_kubernetes_config" "c" {
  environment_ids = [%[1]s]
}

data "portainer_kubernetes_describe" "first_node" {
  environment_id = %[1]s
  kind           = "node"
  name           = data.portainer_kubernetes_nodes.c.nodes[0].name
}

data "portainer_kubernetes_ingress_classes" "all" {
  environment_id = %[1]s
}

data "portainer_kubernetes_resource_quotas" "ns" {
  environment_id = %[1]s
  namespace      = "default"
}

data "portainer_kubernetes_pods" "c" {
  environment_id = %[1]s
}

data "portainer_kubernetes_deployments" "c" {
  environment_id = %[1]s
}

data "portainer_kubernetes_replicasets" "ns" {
  environment_id = %[1]s
  namespace      = "default"
}`, env),
			Check: resource.ComposeTestCheckFunc(
				accNonEmpty("data.portainer_kubernetes_cluster.c", "version"),
				resource.TestCheckResourceAttrSet("data.portainer_kubernetes_cluster.c", "namespaces_count"),
				accPositive("data.portainer_kubernetes_nodes.c", "nodes.#"),
				resource.TestCheckResourceAttrSet("data.portainer_kubernetes_nodes.c", "nodes.0.ready"),
				accNonEmpty("data.portainer_kubernetes_config.c", "kubeconfig"),
				accNonEmpty("data.portainer_kubernetes_describe.first_node", "describe"),
				// k3d always runs system pods: an empty list means the
				// cluster-wide route did not work.
				accPositive("data.portainer_kubernetes_pods.c", "pods.#"),
				resource.TestCheckResourceAttrSet("data.portainer_kubernetes_deployments.c", "deployments.#"),
				resource.TestCheckResourceAttrSet("data.portainer_kubernetes_ingress_classes.all", "ingress_classes.#"),
				resource.TestCheckResourceAttrSet("data.portainer_kubernetes_resource_quotas.ns", "resource_quotas.#"),
				resource.TestCheckResourceAttrSet("data.portainer_kubernetes_replicasets.ns", "replicasets.#"),
			),
		}},
	})
}

// TestAccEnvironment_kubernetesAgent: e2e-tests/environment, which created
// the Kubernetes environment of the k3d agent (acc-env.sh now creates the one
// the other tests use). This one connects a second environment to the same
// agent, ACC_K8S_AGENT_ADDRESS (tcp://<k3d server>:9001).
func TestAccEnvironment_kubernetesAgent(t *testing.T) {
	address := accEnv(t, "ACC_K8S_AGENT_ADDRESS", "the Portainer agent in k3d (tcp://host:9001)")
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testProtoV5Factories,
		Steps: []resource.TestStep{{
			Config: accConfig(`
resource "portainer_environment" "agent" {
  name                = %q
  environment_address = %q
  type                = 2
  public_ip           = "test.domain.com"
}`, accName("k8s-agent"), address),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr("portainer_environment.agent", "public_ip", "test.domain.com"),
				func(s *terraform.State) error {
					id, err := accAttr(s, "portainer_environment.agent", "id")
					if err != nil {
						return err
					}
					typ := accJSONString(accJSON(accAPI(t, http.MethodGet, "/endpoints/"+id, nil), "Type"))
					if typ != "2" && typ != "6" {
						return fmt.Errorf("environment type %s, want an agent environment", typ)
					}
					return nil
				},
			),
		}},
		CheckDestroy: accGone(t, "portainer_environment", func(id string, _ map[string]string) string { return "/endpoints/" + id }),
	})
}
