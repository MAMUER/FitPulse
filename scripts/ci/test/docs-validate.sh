#!/bin/bash
run: |
  readonly YAML_GLOB="*.yaml" JSON_GLOB="*.json" DOCKERFILE="Dockerfile" DATASETS="datasets"
  echo "-> Checking PostgreSQL version references..."
  PG_REFS=$(grep -rn "postgres:1[[0-7]]\|pg1[[0-7]]\|PostgreSQL 1[[0-7]]\|version: \"1[[0-7]]\"\|version: '1[[0-7]]'" . --include="$YAML_GLOB" --include="$YAML_GLOB" --include="*.md" --include="*.go" --include="$DOCKERFILE" --include="*.jsx" --include="*.js" --include="$JSON_GLOB" --exclude-dir="$DATASETS" || true)
  if [[ -n "$PG_REFS" ]]; then
    echo "❌ Found outdated PostgreSQL references (current: 18+):"
    echo "$PG_REFS"
    exit 1
  fi
  echo "✅ PostgreSQL version references are consistent (18+)"

  echo "-> Checking Kubernetes version references..."
  K8S_REFS=$(grep -rn "v1\.\(2[[0-9]]\|3[[0-6]]\)\|Kubernetes 1\.\(2[[0-9]]\|3[[0-6]]\)\|Kubernetes-1\.\(2[[0-9]]\|3[[0-6]]\)" . --include="$YAML_GLOB" --include="*.md" --include="*.go" --include="$DOCKERFILE" --exclude-dir="$DATASETS" || true)
  if [[ -n "$K8S_REFS" ]]; then
    echo "❌ Found outdated Kubernetes references (current: 1.37+):"
    echo "$K8S_REFS"
    exit 1
  fi
  echo "✅ Kubernetes version references are consistent (1.37+)"

  echo "-> Checking README badges..."
  README_GO=$(grep -o 'Go-[0-9]\+\.[0-9]\+' README.md | head -1 | sed 's/Go-//')
  README_NODE=$(grep -o 'Node-[0-9]\+' README.md | head -1 | sed 's/Node-//')
  README_K8S=$(grep -o 'Kubernetes-[0-9]\+\.[0-9]\+' README.md | head -1 | sed 's/Kubernetes-//')
  NVM_VER=$(cat .nvmrc 2>/dev/null | tr -d '[:space:]')
  GO_MOD_MINOR=$(grep -E '^go 1\.' go.mod | sed 's/go 1\.//' | cut -d. -f1)
  if [[ -n "$README_GO" && -n "$GO_MOD_MINOR" ]]; then
    R_MAJOR=$(echo "$README_GO" | cut -d. -f1); R_MINOR=$(echo "$README_GO" | cut -d. -f2)
    if [[ "$R_MAJOR" -lt 1 ]] || { [[ "$R_MAJOR" -eq 1 ]] && [[ "$R_MINOR" -lt "$GO_MOD_MINOR" ]]; }; then
      echo "❌ README Go badge ($README_GO) is older than go.mod (1.$GO_MOD_MINOR)"; exit 1
    fi
  fi
  if [[ -n "$README_NODE" && -n "$NVM_VER" && "$README_NODE" -lt "${NVM_VER%%.*}" ]]; then
    echo "❌ README Node badge ($README_NODE) is older than .nvmrc ($NVM_VER)"
    exit 1
  fi
  if [[ -n "$README_K8S" ]]; then
    R_MAJOR=$(echo "$README_K8S" | cut -d. -f1); R_MINOR=$(echo "$README_K8S" | cut -d. -f2)
    if [[ "$R_MAJOR" -lt 1 ]] || { [[ "$R_MAJOR" -eq 1 ]] && [[ "$R_MINOR" -lt 37 ]]; }; then
      echo "❌ README Kubernetes badge ($README_K8S) is older than 1.37"; exit 1
    fi
  fi
  echo "✅ README badges are consistent"

  echo "-> Checking Debian version references..."
  DEBIAN_REFS=$(grep -rn "debian:1[[0-2]]\|Debian 1[[0-2]]\|debian 1[[0-2]]\|bookworm" . --include="$YAML_GLOB" --include="$YAML_GLOB" --include="*.md" --include="*.go" --include="$DOCKERFILE" --exclude-dir=".github" --exclude-dir="$DATASETS" || true)
  if [[ -n "$DEBIAN_REFS" ]]; then
    echo "❌ Found outdated Debian references (current: 13+):"
    echo "$DEBIAN_REFS"
    exit 1
  fi
  echo "✅ Debian version references are consistent (13+)"

  echo "-> Checking Alpine version references..."
  ALPINE_REFS=$(grep -rn "alpine:3\.[[0-9]]\+\b" . --include="$YAML_GLOB" --include="$YAML_GLOB" --include="*.md" --include="*.go" --include="$DOCKERFILE" --exclude-dir="$DATASETS" | grep -v "^\s*#" | grep -v "3\.2[[4-9]]\|3\.3[[0-9]]" || true)
  if [[ -n "$ALPINE_REFS" ]]; then
    echo "❌ Found outdated Alpine references (current: 3.24+):"
    echo "$ALPINE_REFS"
    exit 1
  fi
  echo "✅ Alpine version references are consistent (3.24+)"

  echo "-> Checking Go version references..."
   GO_REFS=$(grep -rn "golang:1\.[[0-9]]\+\b" . --include="$YAML_GLOB" --include="$YAML_GLOB" --include="*.md" --include="*.go" --include="$DOCKERFILE" --exclude-dir="$DATASETS" | grep -v "^\s*#" | grep -v "1\.2[[7-9]]\|1\.[[3-9]][[0-9]]" || true)
   if [[ -n "$GO_REFS" ]]; then
     echo "❌ Found outdated Go references (current: 1.27+):"
     echo "$GO_REFS"
     exit 1
   fi
   echo "✅ Go version references are consistent (1.27+)"

  echo "-> Checking GO_VERSION in Makefile..."
  MAKE_GO_VERSION=$(grep -E '^GO_VERSION[[[:space:]]]*:=' Makefile | head -1 | sed -E 's/.*([[0-9]]+\.[[0-9]]+\.[[0-9]]+).*/\1/' || true)
  if [[ -n "$MAKE_GO_VERSION" ]]; then
    MAJOR=$(echo "$MAKE_GO_VERSION" | cut -d. -f1)
    MINOR=$(echo "$MAKE_GO_VERSION" | cut -d. -f2)
     if [[ "$MAJOR" -lt 1 ]] || { [[ "$MAJOR" -eq 1 ]] && [[ "$MINOR" -lt 27 ]]; }; then
       echo "❌ Found outdated GO_VERSION in Makefile: $MAKE_GO_VERSION (current: 1.27+)"
      exit 1
    fi
    echo "✅ GO_VERSION in Makefile is consistent ($MAKE_GO_VERSION)"
  else
     echo "⚠️  GO_VERSION not found in Makefile"
   fi

   echo "-> Checking GO_VERSION in .github/workflows/ci.yml..."
   CI_GO_VERSION=$(grep -E '^[[[:space:]]]*GO_VERSION:' .github/workflows/ci.yml | head -1 | sed -E 's/.*GO_VERSION:[[[:space:]]]*"?([[0-9.]]+)"?.*/\1/' || true)
   if [[ -n "$CI_GO_VERSION" ]]; then
     MAJOR=$(echo "$CI_GO_VERSION" | cut -d. -f1)
     MINOR=$(echo "$CI_GO_VERSION" | cut -d. -f2)
      if [[ "$MAJOR" -lt 1 ]] || { [[ "$MAJOR" -eq 1 ]] && [[ "$MINOR" -lt 27 ]]; }; then
        echo "❌ Found outdated GO_VERSION in .github/workflows/ci.yml: $CI_GO_VERSION (current: 1.27+)"
       exit 1
     fi
     echo "✅ GO_VERSION in .github/workflows/ci.yml is consistent ($CI_GO_VERSION)"
   else
     echo "⚠️  GO_VERSION not found in .github/workflows/ci.yml"
   fi

   echo "-> Checking Go version in go.mod..."
   GO_MOD_VERSION=$(grep -E '^go [[0-9]]+\.[[0-9]]+(\.[[0-9]]+)?' go.mod | sed 's/go //' | tr -d ' ')
   if [[ -n "$GO_MOD_VERSION" ]]; then
     MAJOR=$(echo "$GO_MOD_VERSION" | cut -d. -f1)
     MINOR=$(echo "$GO_MOD_VERSION" | cut -d. -f2)
    if [[ "$MAJOR" -lt 1 ]] || { [[ "$MAJOR" -eq 1 ]] && [[ "$MINOR" -lt 27 ]]; }; then
      echo "❌ Found outdated Go version in go.mod: $GO_MOD_VERSION (current: 1.27+)"
       exit 1
     fi
      echo "✅ Go version in go.mod is consistent ($GO_MOD_VERSION)"
    else
      echo "⚠️  Go version not found in go.mod"
    fi

    echo "-> Checking go-version default in .github/actions/go-setup/action.yml..."
    ACTION_GO_VERSION=$(grep -E 'default:[[[:space:]]]*"?[[0-9]]+\.[[0-9]]+\.[[0-9]]+"?' .github/actions/go-setup/action.yml | head -1 | sed -E 's/.*default:[[[:space:]]]*"?([[0-9]]+\.[[0-9]]+\.[[0-9]]+)"?.*/\1/' || true)
    if [[ -n "$ACTION_GO_VERSION" ]]; then
      MAJOR=$(echo "$ACTION_GO_VERSION" | cut -d. -f1)
      MINOR=$(echo "$ACTION_GO_VERSION" | cut -d. -f2)
      if [[ "$MAJOR" -lt 1 ]] || { [[ "$MAJOR" -eq 1 ]] && [[ "$MINOR" -lt 27 ]]; }; then
        echo "❌ Found outdated go-version default in .github/actions/go-setup/action.yml: $ACTION_GO_VERSION (current: 1.27+)"
        exit 1
      fi
      echo "✅ go-version default in .github/actions/go-setup/action.yml is consistent ($ACTION_GO_VERSION)"
    else
      echo "⚠️  go-version default not found in .github/actions/go-setup/action.yml"
    fi

   echo "-> Checking Python version references..."
  PYTHON_REFS=$(grep -rn "python:3\.[[0-9]]\+\b" . --include="$YAML_GLOB" --include="$YAML_GLOB" --include="*.md" --include="*.go" --include="$DOCKERFILE" --exclude-dir="$DATASETS" | grep -v "^\s*#" | grep -v "3\.1[[4-9]]\|3\.[[2-9]][[0-9]]" || true)
  if [[ -n "$PYTHON_REFS" ]]; then
    echo "❌ Found outdated Python references (current: 3.14+):"
    echo "$PYTHON_REFS"
    exit 1
  fi
  echo "✅ Python version references are consistent (3.14+)"

  echo "-> Checking Valkey version references..."
  VALKEY_REFS=$(grep -rn "valkey/valkey:[[1-8]]\b\|valkey:[[1-8]]\b" . --include="$YAML_GLOB" --include="$YAML_GLOB" --include="*.md" --include="*.go" --include="$DOCKERFILE" --exclude-dir="$DATASETS" || true)
  if [[ -n "$VALKEY_REFS" ]]; then
    echo "❌ Found outdated Valkey references (current: 9+):"
    echo "$VALKEY_REFS"
    exit 1
  fi
  echo "✅ Valkey version references are consistent (9+)"

  echo "-> Checking RabbitMQ version references..."
  RABBITMQ_REFS=$(grep -rn "rabbitmq:[[1-3]]\.[[0-9]]\|rabbitmq:4\.[[0-2]]\b" . --include="$YAML_GLOB" --include="$YAML_GLOB" --include="*.md" --include="*.go" --include="$DOCKERFILE" --exclude-dir="$DATASETS" || true)
  if [[ -n "$RABBITMQ_REFS" ]]; then
    echo "❌ Found outdated RabbitMQ references (current: 4.3+):"
    echo "$RABBITMQ_REFS"
    exit 1
  fi
  echo "✅ RabbitMQ version references are consistent (4.3+)"

  echo "-> Checking Node.js version references..."
   NODE_REFS=$(grep -rn "node:2[[0-3]]\|Node\.js\s\+2[[0-3]]\|node\s\+2[[0-3]]" . --include="$YAML_GLOB" --include="$YAML_GLOB" --include="*.md" --include="*.go" --include="$DOCKERFILE" --include="*.jsx" --include="*.js" --include="$JSON_GLOB" --exclude-dir="$DATASETS" || true)
   if [[ -n "$NODE_REFS" ]]; then
     echo "❌ Found outdated Node.js references (current: 24+):"
     echo "$NODE_REFS"
     exit 1
   fi
    echo "✅ Node.js version references are consistent (24+)"

   echo "-> Checking .nvmrc version..."
   if [[ -f ".nvmrc" ]]; then
      NODE_NVM_VERSION=$(tr -d ' ' < .nvmrc)
      if [[ "$NODE_NVM_VERSION" -lt 26 ]]; then
        echo "❌ Found outdated .nvmrc version: $NODE_NVM_VERSION (current: 26+)"
        exit 1
      fi
      echo "✅ .nvmrc version is consistent ($NODE_NVM_VERSION)"
      CONTRIB_NODE=$(grep -oE 'Node\.js\*\*: версия [0-9]+' CONTRIBUTING.md | grep -oE '[0-9]+' | head -1)
      if [[ -n "$CONTRIB_NODE" && "$CONTRIB_NODE" -lt "$NODE_NVM_VERSION" ]]; then
        echo "❌ CONTRIBUTING.md Node version ($CONTRIB_NODE) is older than .nvmrc ($NODE_NVM_VERSION)"
        exit 1
      fi
   else
     echo "⚠️  .nvmrc not found"
    fi

   echo "-> Checking node-version in .github/workflows/ci.yml..."
    CI_NODE_VERSION=$(grep -E 'node-version:' .github/workflows/ci.yml | head -1 | sed -E "s/.*node-version:[[[:space:]]]*[['\"]]?([[0-9]]+)[['\"]]?.*/\1/" || true)
    if [[ -n "$CI_NODE_VERSION" ]]; then
       if [[ "$CI_NODE_VERSION" -lt 26 ]]; then
         echo "❌ Found outdated node-version in .github/workflows/ci.yml: $CI_NODE_VERSION (current: 26+)"
        exit 1
      fi
      echo "✅ node-version in .github/workflows/ci.yml is consistent ($CI_NODE_VERSION)"
   else
     echo "⚠️  node-version not found in .github/workflows/ci.yml"
   fi

   echo "-> Checking Ubuntu version references..."
  UBUNTU_REFS=$(grep -rn "ubuntu:1[[0-9]]\.[[0-9]]\+\|ubuntu:2[[0-5]]\.[[0-9]]\+\|Ubuntu\s\+1[[0-9]]\b\|Ubuntu\s\+2[[0-5]]\b" . --include="$YAML_GLOB" --include="$YAML_GLOB" --include="*.md" --include="*.go" --include="$DOCKERFILE" --exclude-dir="$DATASETS" || true)
  if [[ -n "$UBUNTU_REFS" ]]; then
    echo "❌ Found outdated Ubuntu references (current: 26.04+):"
    echo "$UBUNTU_REFS"
    exit 1
  fi
  echo "✅ Ubuntu version references are consistent (26.04+)"

  echo "-> Checking React version references..."
  REACT_REFS=$(grep -rn "react:1[[0-8]]\|React\s\+1[[0-8]]\|react\s\+1[[0-8]]" . --include="$YAML_GLOB" --include="$YAML_GLOB" --include="*.md" --include="*.go" --include="$DOCKERFILE" --include="*.jsx" --include="*.js" --include="$JSON_GLOB" --exclude-dir="$DATASETS" || true)
  if [[ -n "$REACT_REFS" ]]; then
    echo "❌ Found outdated React references (current: 19+):"
    echo "$REACT_REFS"
    exit 1
  fi
  echo "✅ React version references are consistent (19+)"

  echo "-> Checking Vite version references..."
  VITE_REFS=$(grep -rn "vite:7\|Vite\s\+7\|vite\s\+7" . --include="$YAML_GLOB" --include="$YAML_GLOB" --include="*.md" --include="*.go" --include="$DOCKERFILE" --include="*.jsx" --include="*.js" --include="$JSON_GLOB" --exclude-dir=".github" --exclude-dir="$DATASETS" || true)
  if [[ -n "$VITE_REFS" ]]; then
    echo "❌ Found outdated Vite references (current: 8+):"
    echo "$VITE_REFS"
    exit 1
  fi
  echo "✅ Vite version references are consistent (8+)"

  echo "-> Checking Chart.js version references..."
  CHART_REFS=$(grep -rn "chart\.js:3\|Chart\.js\s\+3\|chart\.js\s\+3" . --include="$YAML_GLOB" --include="$YAML_GLOB" --include="*.md" --include="*.go" --include="$DOCKERFILE" --include="*.jsx" --include="*.js" --include="$JSON_GLOB" --exclude-dir="$DATASETS" || true)
  if [[ -n "$CHART_REFS" ]]; then
    echo "❌ Found outdated Chart.js references (current: 4+):"
    echo "$CHART_REFS"
    exit 1
  fi
   echo "✅ Chart.js version references are consistent (4+)"

  echo "-> Checking Biome version references..."
   BIOME_REFS=$(grep -rn "@biomejs/biome:[[12]]\.[[0-9]]\+\|Biome\s\+[[12]]\.[[0-9]]\+\|biome\s\+[[12]]\.[[0-9]]\+" . --include="$YAML_GLOB" --include="$YAML_GLOB" --include="*.md" --include="*.go" --include="$DOCKERFILE" --include="*.jsx" --include="*.js" --include="$JSON_GLOB" --exclude-dir="$DATASETS" | grep -vE "2\.[[5-9]](\.[[0-9]]+)?" || true)
  if [[ -n "$BIOME_REFS" ]]; then
    echo "❌ Found outdated Biome references (current: 2.5+):"
    echo "$BIOME_REFS"
    exit 1
  fi
   echo "✅ Biome version references are consistent (2.5+)"

  echo "-> Checking Go tools versions..."
  GO_TOOLS_REFS=$(grep -rn "go install.*@latest" . --include="*.md" --include="*.sh" --include="Makefile" --include="*.ps1" --include="*.bash" --exclude-dir=".github" --exclude-dir="node_modules" --exclude-dir="web/node_modules" --exclude-dir="$DATASETS" || true)
  if [[ -n "$GO_TOOLS_REFS" ]]; then
    echo "❌ Found unpinned Go tool versions (@latest) in local development files:"
    echo "$GO_TOOLS_REFS"
    echo "   Pin versions explicitly, e.g. @v1.36.6 instead of @latest"
    exit 1
  fi
  echo "✅ Go tools versions are pinned"
