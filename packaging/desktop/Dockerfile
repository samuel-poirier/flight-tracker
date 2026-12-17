# Tools for a privileged container that builds the Pi desktop binaries.
# The rootfs itself is created at run time, because that step has to mount /proc.
FROM debian:trixie

ENV DEBIAN_FRONTEND=noninteractive

RUN apt-get update \
    && apt-get install -y --no-install-recommends \
        ca-certificates \
        curl \
        debootstrap \
        qemu-user-static \
        xz-utils \
    && rm -rf /var/lib/apt/lists/*
