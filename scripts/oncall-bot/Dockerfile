FROM python:3.14-slim

# hadolint ignore=DL3008
RUN apt-get update \
    && apt-get upgrade -y \
    && rm -rf /var/lib/apt/lists/* \
    && groupadd -r -g 1000 appgroup \
    && useradd -r -u 1000 -g appgroup -d /app -s /sbin/nologin appuser

WORKDIR /app
COPY main.py .
COPY requirements.txt .
RUN pip install --no-cache-dir --only-binary :all: \
    anyio==4.16.0 \
    certifi==2026.10.23 \
    fastapi==0.163.1 \
    idna==3.20 \
    python-telegram-bot==22.8 \
    pyyaml==6.0.3 \
    requests==2.34.2 \
    starlette==1.10.0 \
    uvicorn==0.54.0 \
    && python -c "from telegram.ext import Application; Application.builder().token('123456:BUILD_TEST').build()" \
    && chown -R appuser:appgroup /app
USER 1000

EXPOSE 8000
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
  CMD ["python3", "-c", "import urllib.request; urllib.request.urlopen('http://localhost:8000/health')"]
CMD ["uvicorn", "main:app", "--host", "0.0.0.0", "--port", "8000"]
