FROM public.ecr.aws/ubuntu/ubuntu:24.04

COPY aumovio_IT_Security.crt /usr/local/share/ca-certificates/aumovio_IT_Security.crt
RUN mkdir -p /etc/ssl/certs \
    && cat /usr/local/share/ca-certificates/aumovio_IT_Security.crt >>/etc/ssl/certs/ca-certificates.crt

RUN apt-get update \
    && apt-get install -y ca-certificates \
    && update-ca-certificates

# Base System
RUN apt-get update \
 && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
        bash-completion \
        curl \
        git \
        less \
        locales \
        locales-all \
        nano \
        ssh-client \
        sudo \
        unzip \
        vim \ 
        wget \
        zip

# Install vECU CLI and vecu-devspace into container
ARG VECU_CLI_VERSION
RUN --mount=type=secret,id=netrc,target=/root/.netrc HTTP_PROXY="" HTTPS_PROXY="" \
        cd /tmp \
        && curl -OL --fail -n https://eu.artifactory.automotive.cloud/artifactory/heat_hpc_refint_generic_l/portable-apps/vecu-tools-${VECU_CLI_VERSION}_linux.zip \
        && unzip vecu-tools-${VECU_CLI_VERSION}_linux.zip \
        && cp vecu-tools/bin/* /usr/local/bin \
        && vecu-tools/bin/vecu completion bash >/etc/bash_completion.d/vecu \
        && rm -r *.zip vecu-tools

USER ubuntu
