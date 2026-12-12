# The container image of diskbench, which GoReleaser builds for each
# release. GoReleaser compiles diskbench first and puts the binaries into
# the build context, one directory per platform, so nothing is compiled
# here.
#
# The base image is pinned by the digest of its multi-platform index, and
# the packages by their versions, so a build never picks up other versions
# unnoticed. diskbench needs fio to run its jobs. smartctl is optional
# and reads the health of the drives.
FROM alpine:3.25.0@sha256:69447917796609cfd4bc55d0e4989e311549510ca3c5ee4eb768e25dce5f78bc

RUN apk add --no-cache fio=3.43-r0 smartmontools=7.5-r0

ARG TARGETPLATFORM
COPY $TARGETPLATFORM/diskbench /usr/local/bin/diskbench

# diskbench writes its run directories to the results directory below the
# working directory. docs/container.md mounts a host directory there.
WORKDIR /work

ENTRYPOINT ["/usr/local/bin/diskbench"]
