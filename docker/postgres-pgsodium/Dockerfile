# syntax=docker/dockerfile:1
FROM postgres@sha256:ff64c9e3bdf8e2120107d3559de8db314e8305f7e38c5105903c6295876738ff

LABEL maintainer="FitPulse <dev@fitpulse.app>"
LABEL description="PostgreSQL with pgsodium extension for FitPulse"

WORKDIR /tmp

# hadolint ignore=DL3003,DL3018
RUN apk upgrade --no-cache \
    && apk add --no-cache --virtual .build-deps \
    build-base \
    clang \
    git \
    libsodium-dev \
    postgresql-dev \
    && git clone https://github.com/michelp/pgsodium.git pgsodium \
    && cd pgsodium \
    && ln -sf "$(which clang)" /usr/bin/clang-21 \
    && mkdir -p /usr/lib/llvm21/bin \
    && echo '#!/bin/sh' > /usr/lib/llvm21/bin/llvm-lto \
    && echo 'exit 0' >> /usr/lib/llvm21/bin/llvm-lto \
    && chmod +x /usr/lib/llvm21/bin/llvm-lto \
    && make -f Makefile \
    && make install \
    && cd /tmp \
    && rm -rf pgsodium \
    && apk del .build-deps \
    && apk add --no-cache libsodium \
    && apk info -L libsodium > /tmp/libsodium-files \
    && grep -q 'libsodium\.so' /tmp/libsodium-files \
    && rm -f /tmp/libsodium-files

COPY docker/postgres-pgsodium/pgsodium_getkey /usr/local/share/postgresql/extension/pgsodium_getkey
RUN chmod 0755 /usr/local/share/postgresql/extension/pgsodium_getkey

HEALTHCHECK CMD ["pg_isready", "-U", "postgres"]

USER 999

EXPOSE 5432
