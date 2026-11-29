#!/bin/bash
python3 << 'PYEOF'
import json, os

needs = json.loads(os.environ['JOBS'])
repo = os.environ['REPO']
ref = os.environ['REF']
sha = os.environ['SHA']
run_id = os.environ['RUN_ID']


def emoji(r):
    return {'success': '✅', 'failure': '❌'}.get(r, '⏭️')


def section(title, items):
    lines = [f'<b>{title}</b>']
    for key, name in items:
        r = needs.get(key, {}).get('result', 'skipped')
        lines.append(f'{emoji(r)} {name}')
    return '\n'.join(lines)


checks = [
    ('validate-workflow', 'Validate Workflow'),
    ('dockerfile-lint', 'Dockerfile Lint'),
    ('super-linter', 'Super Linter'),
    ('frontend', 'Frontend'),
    ('go-check', 'Make Check'),
    ('conventional-commits', 'Conventional Commits'),
]
security = [
    ('codeql', 'CodeQL'),
    ('kubescape', 'Kubescape'),
    ('scan-gosec', 'Gosec'),
    ('scan-trivy-fs', 'Trivy FS'),
    ('scan-secrets', 'Secrets'),
    ('security-gate', 'Security Gate'),
    ('sonarcloud', 'SonarCloud'),
    ('kube-bench', 'Kube-Bench'),
    ('kube-hunter', 'Kube-Hunter'),
    ('checkov', 'Checkov'),
    ('cosign-verify', 'Cosign Verify'),
    ('prepare-image-scan', 'Prepare Image Scan'),
    ('scan-images', 'Trivy Images'),
]
deploy = [
    ('binary_build', 'Build Binaries'),
    ('docker', 'Docker Build & Push'),
    ('provision-k8s-vps', 'Provision K8s on VPS'),
    ('deploy-vps', 'Deploy Full Stack to VPS'),
    ('test-e2e', 'Test E2E API'),
    ('playwright-e2e', 'Playwright E2E'),
    ('ml-e2e', 'ML E2E'),
    ('health-check', 'Health Check'),
    ('csp-headers-check', 'CSP Headers Check'),
    ('smoke-test', 'Smoke Test'),
]

any_fail = any(v.get('result') == 'failure' for v in needs.values())
status = '❌ CI/CD ОШИБКА' if any_fail else '✅ CI/CD УСПЕШНО'
msg = (
    f'<b>{status}</b>\n'
    f'<code>{repo}</code> @ <code>{ref}</code>\n'
    f'Commit: <a href="https://github.com/{repo}/commit/{sha}">{sha}</a>\n'
    f'<a href="https://github.com/{repo}/actions/runs/{run_id}">Открыть запуск</a>\n'
    f'{section("Проверки:", checks)}\n'
    f'{section("Безопасность:", security)}\n'
    f'{section("Деплой и тесты:", deploy)}\n'
    '🌐 Сайт: https://fitpulse.tail6f5dca.ts.net\n'
)
with open(os.environ['GITHUB_OUTPUT'], 'a', encoding='utf-8') as f:
    f.write(f'status={status}\n')
    f.write('message<<EOF\n')
    f.write(msg)
    f.write('EOF\n')
PYEOF
