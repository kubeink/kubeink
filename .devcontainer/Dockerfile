# Development image for kubeink, used by devcontainer.json. Every image and
# tool is pinned, and Renovate keeps them up to date.
FROM ghcr.io/astral-sh/uv:0.14.0@sha256:63f073253f2826c7776cfd6072c08003422c4ada0ed87c7edc734ad2358f2c7f AS uv
FROM registry.k8s.io/kubectl:v1.37.4@sha256:ffa73f706fa1bd37dee6b5300670334b0275a8754ac263f7623b1ff51e219c21 AS kubectl

FROM golang:1.27.5@sha256:3e9fdd830830e9c6005d172aefd8a14aa1fd193c9975c6cb244b7810173f6d1a

# renovate: datasource=go depName=sigs.k8s.io/kind
ARG KIND_VERSION=v0.33.0
# renovate: datasource=go depName=sigs.k8s.io/kubebuilder/v4
ARG KUBEBUILDER_VERSION=v4.16.0
# renovate: datasource=pypi depName=pre-commit
ARG PRE_COMMIT_VERSION=4.7.0

COPY --from=uv /uv /uvx /usr/local/bin/
COPY --from=kubectl /bin/kubectl /usr/local/bin/kubectl

# go install checks every module against the Go checksum database. The caches
# are removed so the image keeps no root-owned files under /go.
RUN GOBIN=/usr/local/bin go install "sigs.k8s.io/kind@${KIND_VERSION}" \
    && GOBIN=/usr/local/bin go install "sigs.k8s.io/kubebuilder/v4@${KUBEBUILDER_VERSION}" \
    && go clean -cache -modcache

# pre-commit and the Python it runs on live in /opt, so every user can run
# them. uv verifies the Python download against the hashes it ships with.
RUN UV_NO_CACHE=1 \
    UV_PYTHON_INSTALL_DIR=/opt/uv/python \
    UV_TOOL_DIR=/opt/uv/tools \
    UV_TOOL_BIN_DIR=/usr/local/bin \
    uv tool install "pre-commit==${PRE_COMMIT_VERSION}"

# Shell completion for the tools above. The common-utils feature installs the
# bash-completion package that loads them.
RUN mkdir -p /usr/share/bash-completion/completions \
    && kind completion bash > /usr/share/bash-completion/completions/kind \
    && kubebuilder completion bash > /usr/share/bash-completion/completions/kubebuilder \
    && kubectl completion bash > /usr/share/bash-completion/completions/kubectl
