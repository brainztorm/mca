[Français](README.fr.md)

# MCA — Automated Continuous Maintenance

Hand over your application once. MCA monitors its dependencies, tests updates and repairs regressions with local AI.
It deploys validated updates through GitOps on your Apple Silicon Mac.
MCA is a proof of concept for containerized Node.js applications using npm.

## The problem

New vulnerabilities keep appearing as dependencies age. Each update can break tests, and each deployment can fail to start. Following advisories, preparing fixes and checking deployments becomes a recurring job for every application.

## What you gain

- MCA prioritizes security fixes, so they can reach production as soon as the required checks pass.
- Local AI attempts to repair regressions and reruns the checks. After three unsuccessful repair attempts, a human takes over.
- MCA checks startup in staging and production. A startup failure in production triggers an automatic rollback.
- Pull request comments, labels and a security debt issue record decisions and outstanding problems.
- Application code and AI inference stay on the Mac. Local inference needs no subscription.

## Your application's lifecycle

```mermaid
flowchart LR
    A["You hand over your application"] --> B["MCA monitors vulnerabilities and dependencies"]
    B --> C["Renovate proposes an update"]
    C --> D{"Tests pass?"}
    D -- "No" --> E["Local AI attempts a repair"]
    E -- "Patch submitted" --> D
    E -- "Attempts exhausted" --> H["Human review"]
    D -- "Yes" --> F["Validate in temporary staging"]
    F --> G["Promote the same image to production"]
    G --> B
```

## What MCA handles and what you own

| MCA handles | You own |
|---|---|
| OSV monitoring, daily dependency maintenance and dedicated security PRs | Application code, tests and the project contract |
| Regression tests, local AI repairs, the SonarQube quality gate where enabled, and temporary staging | Escalated fixes and the decision to resume promotions after a rollback |
| Production monitoring every six hours and a record of security debt | Reviewing the PR and debt issue for updates |
| npm dependency scanning for Node.js | Container base image security |

This proof of concept has no external notifications or base image scanning.

## Why this stack

| Choice | What it gives you |
|---|---|
| Apple Silicon and unified memory | Local AI inference without a subscription |
| Apple `container` | Each cluster node runs in a hardware-isolated microVM without Docker Desktop |
| kiac and K3s | A lightweight Kubernetes cluster on one machine using standard Kubernetes manifests |
| Go | Compiled tools for repeatable installation and offline checks |
| Forgejo, Woodpecker, Argo CD, Renovate and SonarQube | Self-hosted source control, continuous integration, deployment, dependency updates and quality checks |
| oMLX | The repair model processes application code on your Mac |

## Architecture layers

```mermaid
flowchart TB
    MAC["Apple Silicon Mac"] --> VM["Apple container microVMs"]
    MAC --> AI["oMLX on the host"]
    VM --> K3S["K3s managed by kiac"]
    K3S --> SERVICES["Platform services: Forgejo, Woodpecker, Argo CD, Renovate, SonarQube and MCA"]
    SERVICES --> APPS["Your applications: staging and production"]
    SERVICES -->|"Local AI inference"| AI
```

## Quick start

Check the [installation prerequisites](docs/manuals/administrator/installation.md), then run these commands from the root of the cloned repository. Setup leaves the platform paused. Production mode enables automation, and the final command opens a controlled regression PR for the demo application.

```bash
go -C code run ./cmd/mca-build
export PATH="$PWD/.local/bin/mca/darwin-arm64:$PATH"
mca-platform setup --check
mca-platform setup
mca-platform platform production
mca-platform projects test-pr demo-app
```

- [Forgejo](http://forgejo.mca.local) (`ci-admin`). See the open PR, AI repair commit, controller comments, fast-forward merge and security debt issue.
- [Woodpecker CI](http://woodpecker.mca.local). Follow the central pipeline through OSV, tests, SonarQube, Kaniko, staging and evidence.
- [SonarQube](http://sonarqube.mca.local) (`admin`). Inspect the `MCA` quality gate.
- [Argo CD](http://argocd.mca.local) (`admin`). See the temporary staging deployment and the same image digest promoted to `demo-app-prod`.

## Hand over your application

Follow the [project enrollment guide](docs/manuals/administrator/projects.md) to prepare your Node.js project.

```mermaid
flowchart LR
    A["Declare the project contract by PR in infra-gitops"] --> B["Let Argo CD sync the contract"]
    B --> C["Create the Forgejo code repository and the apps-gitops base and production configuration"]
    C --> D["Run mca-platform day0 --add-project NAME"]
    D --> E["Pass initial validation and deploy the first production version"]
    E --> F["MCA monitors dependencies and validates updates"]
```

## A vulnerability from detection to deployment

```mermaid
sequenceDiagram
    participant OSV
    participant R as Renovate
    participant CI as Woodpecker CI
    participant AI as Local AI
    participant C as MCA controller
    participant CD as Argo CD
    OSV-->>R: Advisory for a direct dependency
    R->>CI: Open a dedicated security PR
    CI->>C: Report failing unit tests
    C->>AI: Request a repair
    AI->>CI: Submit a checked patch and rerun CI
    CI->>C: Report successful checks and image digest
    C->>CD: Deploy the image to staging through GitOps
    CD-->>C: Staging starts with the expected digest
    C->>C: Merge the validated PR
    C->>CD: Promote the same digest through GitOps
```

For an indirect dependency, MCA requests a dedicated Renovate run when regenerating the lockfile can apply the fix. For a known vulnerability in a direct dependency, Renovate opens a dedicated PR on its next run, scheduled every 15 minutes.

## Guarantees

- Security PRs go first within each project. MCA records remaining issues when the security policy allows a degraded release.
- Unit and regression tests must pass before deployment, including for urgent security fixes.
- MCA checks that the application starts in staging and production. A startup failure in production restores the previous digest and pauses further promotions for the project until an administrator resumes them.
- The project contract controls optional browser tests and local AI inspection.
- Only the MCA controller merges validated PRs. GitOps promotes the exact image digest validated in staging.

## Status, limits and next steps

MCA is a single-machine proof of concept. It supports Node.js with npm. Browser checks and AI visual inspection are optional, with real-world qualification still in progress. External notifications and support for other languages are future work. The current dependency scan excludes the container base image.

## Documentation by role

| Role | Start here |
|---|---|
| User | [Demo walkthrough](docs/quickstart/mca-quick-start.md), [what MCA does](docs/manuals/developer/what-mca-does.md) |
| Administrator | [Installation](docs/manuals/administrator/installation.md), [daily operations](docs/manuals/administrator/daily-operations.md), [project enrollment](docs/manuals/administrator/projects.md), [business rules](docs/manuals/administrator/business-rules.md) |
| Developer | [Developer quick start](docs/manuals/developer/quick-start.md), [PR lifecycle](docs/manuals/developer/pull-request-lifecycle.md), [AI repair](docs/manuals/developer/ai-repair.md) |
| Contributor | [Architecture](docs/architecture/overview.md), [repository rules](PROJECT_RULES.md), [agent instructions](AGENTS.md), [testing strategy](docs/testing/strategy.md) |

## Author and license

**Author** — Brainztorm

**License** — not specified yet
