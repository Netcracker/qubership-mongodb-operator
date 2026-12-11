# AGENTS.md

Guidance for AI coding assistants working in the `qubership-mongodb-operator` repository, a
monorepo that deploys MongoDB on Kubernetes/OpenShift. Repository source and Helm templates
are the source of truth.

## Repository Layout

- `operator/`: main Go operator (`api/v1alpha1/` CRD types, `controllers/`, `pkg/mongodb/`,
  `pkg/dr/`, `pkg/fiber/` HTTP server) and Helm chart `charts/helm/mongodb-operator/`.
- `services/service/`: supplementary operator (backup, DBaaS, exporter, robot-tests) and
  Helm chart `charts/helm/mongodb-services/`.
- `services/dbaas-adapter/`, `services/backup-daemon/`, `services/prometheus-exporter/`:
  adapter and Docker-built services.
- `services/tests/robot/`: Robot Framework integration suites.
- `mongo/`: custom MongoDB 7/8 image.
- `docs/public/`: installation, configuration, operations, DR, backup, and troubleshooting docs.
- `agent-packages/troubleshoot-mongodb/`: APM troubleshooting skill.
- `.github/build-config.cfg` lists image components; `.github/workflows/` is CI.

## Operators

The repository holds two operators with separate CRDs, controllers, and Helm charts:

- `operator/`: reconciles `MongodbDeployment` (`operator/api/v1alpha1/`, chart
  `operator/charts/helm/mongodb-operator/`). Covers the MongoDB cluster and DR (`pkg/dr/`).
- `services/service/`: reconciles `MongodbSupplService` (`services/service/api/v1alpha1/`,
  chart `services/service/charts/helm/mongodb-services/`). Covers backup, DBaaS adapter,
  exporter, and robot-tests.

Check the CRD, controller, and Helm template of the right operator before changing behavior.
Make targets and generated files are per module: run them from the module you changed.

## Backward Compatibility

- Every change must preserve backward compatibility. Do not propose or implement a breaking
  change; stop and get explicit human approval first, with a migration plan.
- CRD changes must be additive: new optional (`omitempty`) fields only. Do not remove,
  rename, retype, or change the meaning of fields in `operator/api/v1alpha1/` or
  `services/service/api/`.
- Do not remove or rename Helm values. New values need defaults that preserve existing
  deployments and a matching `values.schema.json` entry.
- Do not change routes or request/response bodies in `operator/pkg/fiber/handlers.go`
  (consumed by DBaaS and other services).
- Backup format, data layout, and `pkg/dr/` steps must stay readable and restorable from
  previous releases.
- Preserve upgrade and rollback compatibility. Never assume a new image or chart version is
  safe without checking the upgrade path.

## Safe Operations

- Do not run `docker-push`, `docker-buildx`, `deploy`, `install`, `undeploy`,
  `build-installer`, `bundle-push`, or `catalog-push` make targets unless explicitly asked.
  `docker-build` in `operator/` runs `test` first, which regenerates files.
- Do not delete PVCs, remove data directories, or run `rs.reconfig` on MongoDB without
  approval.
- Never run integration tests against production clusters.
- Credentials come only from Kubernetes Secrets. Never log or print them, and do not loosen
  `securityContext` or TLS settings.
- Do not edit generated files by hand: `zz_generated.deepcopy.go`,
  `charts/helm/*/crds/crd.yaml`, `operator/pkg/fiber/docs/`.
- Do not edit `.github/workflows/*` unless the task is about CI.
- Documentation-only changes must not alter commands, YAML values, or procedures unless a
  technical fix is requested.

## Verification

There is no root `Makefile`. Run checks per module. Required tools: the Go toolchain version
in the module's `go.mod`, `helm` with the `helm-unittest` plugin, and `docker` for image
builds. `controller-gen` and `envtest` are downloaded by the module `Makefile`.

- After Go changes in `operator/` or `services/service/`, run this in each touched module.
  Pass: exit code `0`.

  ```bash
  go build ./... && go vet ./...
  ```

- After Go changes in `services/service/`, also run `make lint`. Pass: exit code `0`.
- After changes in `services/dbaas-adapter`, run `go build ./...` there. Pass: exit code `0`.
- Run `go test ./...` on CI or a kind cluster, since tests need a cluster/envtest. Note that
  `make test` runs `manifests generate fmt vet` first and can modify tracked files; review
  `git status` afterwards.
- After Dockerfile or `mongo/` changes, build the touched component image.
- Do not bump dependencies without reading the upstream changelog and running tests. Never
  hand-edit `go.sum`.
- If a tool or cluster is unavailable, report the check as blocked; never claim it passed.

## API and Helm Changes

- After API type changes, regenerate in the touched module and review the diff. Commit only
  hunks caused by your change. Pass: both commands succeed and the diff is expected.

  ```bash
  make generate && make manifests
  git diff -- api/ charts/helm/
  ```

- After Helm chart edits, render and unit-test the touched chart, and keep
  `values.schema.json` in sync. Pass: both commands exit `0`. Inspect rendered resource
  names, defaults, and backward compatibility. Do not deploy as a lint check.

  ```bash
  helm template test operator/charts/helm/mongodb-operator
  helm unittest operator/charts/helm/mongodb-operator
  helm template test services/service/charts/helm/mongodb-services
  helm unittest services/service/charts/helm/mongodb-services
  ```

## Robot Integration Tests

- Suites are in `services/tests/robot/tests/` (`backup`, `crud`, `dbaas`, `dr`, `ha`,
  `image_tests`). They run through `.github/workflows/run_tests.yaml`, which delegates to the
  `qubership-test-pipelines` MongoDB pipeline, or on an isolated test cluster you own. Never
  run them on production.
- If no cluster is available, report the suite as blocked; never claim it passed.

## Documentation

- Update `docs/public/` in the same change as any user-facing change: Helm parameters in
  `installation_guide.md`, ports and cluster settings in `configuration.md`, procedures in
  `operations_guide.md`.
- Edit `docs/public/troubleshooting.md`, not its generated copy in
  `agent-packages/troubleshoot-mongodb/.apm/skills/troubleshoot-mongodb/references/`
  (`.github/workflows/sync-troubleshooting-skill.yml` overwrites that copy).
- Key guides in `docs/public/`: [installation_guide.md](docs/public/installation_guide.md),
  [configuration.md](docs/public/configuration.md),
  [operations_guide.md](docs/public/operations_guide.md),
  [dr_operations.md](docs/public/dr_operations.md),
  [backup-daemon.md](docs/public/backup-daemon.md),
  [architecture.md](docs/public/architecture.md),
  [troubleshooting.md](docs/public/troubleshooting.md).
- Keep relative links current when docs move or are renamed. Pass: every local link resolves
  to an existing file. Do not invent links to documents that do not exist.

## Commits

- Use conventional commit prefixes (`fix:`, `feat:`, `docs:`) and target `main`.
- Never create a commit until the user provides a ticket number.
- Use `<type>: [<ticket-number>] <meaningful message>`.
  Example: `fix: [CPCAP-1234] correct backup retention check`.
- Fill in `.github/pull_request_template.md` for every PR.
- Check `git status` first so secrets, kubeconfigs, `cover.out`, `bin/manager`,
  `apm_modules/`, and built binaries are not committed.
- Summarize changed files, check results, and blocked checks before committing.
- Do not push, force-push, merge, or tag a release without an explicit request.
