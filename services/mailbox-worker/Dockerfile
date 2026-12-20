# syntax=docker/dockerfile:1
FROM python:3.13-slim
ARG VERSION=dev
LABEL org.opencontainers.image.title="carteiro-mailbox-worker" \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.source="https://github.com/GFaria0101/carteiro"
ENV PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1 APP_VERSION=${VERSION}
WORKDIR /app
COPY requirements.lock .
RUN pip install --no-cache-dir -r requirements.lock
COPY pyproject.toml .
COPY src src
RUN pip install --no-cache-dir --no-deps . && useradd --system --uid 10001 app
USER 10001
EXPOSE 9103
HEALTHCHECK --interval=15s --timeout=3s --start-period=10s --retries=4 \
  CMD python -c "import urllib.request; urllib.request.urlopen('http://127.0.0.1:9103/metrics', timeout=2)"
ENTRYPOINT ["python", "-m", "mailbox_worker"]
CMD ["run"]
