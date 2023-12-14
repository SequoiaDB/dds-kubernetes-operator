FROM golang:1.20 AS go_builder
WORKDIR /go/src/sequoiadb-dds-kubernetes-operator

COPY . .

ARG GIT_COMMIT
ARG GIT_BRANCH
ARG GO_LDFLAGS
ARG GOOS=linux
ARG GOARCH
ARG CGO_ENABLED=0

ENV GO111MODULE=on
ENV GOPROXY=https://goproxy.cn

RUN go mod download \
    && mkdir -p build/_output/bin \
    && GOOS=$GOOS GOARCH=$GOARCH CGO_ENABLED=$CGO_ENABLED GO_LDFLAGS=$GO_LDFLAGS \
       go build -ldflags "-w -s -X main.GitCommit=$GIT_COMMIT -X main.GitBranch=$GIT_BRANCH" \
           -o build/_output/bin/sequoiadb-dds-kubernetes-operator \
               cmd/manager/main.go \
    && cp -r build/_output/bin/sequoiadb-dds-kubernetes-operator /usr/local/bin/sequoiadb-dds-kubernetes-operator \
    && GOOS=$GOOS GOARCH=$GOARCH CGO_ENABLED=$CGO_ENABLED GO_LDFLAGS=$GO_LDFLAGS \
       go build -ldflags "-w -s -X main.GitCommit=$GIT_COMMIT -X main.GitBranch=$GIT_BRANCH" \
           -o build/_output/bin/dds-healthcheck \
               cmd/dds-healthcheck/main.go \
    && cp -r build/_output/bin/dds-healthcheck /usr/local/bin/dds-healthcheck \
    && cp -r $GOPATH/pkg/mod/github.com/hashicorp /lib/

# Looking for all possible License/Notice files and copying them to the image
RUN find $GOPATH/pkg/mod -regextype posix-extended -iregex '.*(license|notice)(\.md|\.txt|$)' \
         -exec \
            sh -c 'mkdir -pv /licenses/$(echo "$0" | sed -E "s/\/(license|notice).*$//gi") \
                   && cp -v "$0" /licenses/$(echo "$0" | sed -E "s/\/(license|notice).*$//gi")' {} \;

# use intranet base image
FROM sequoiadb/sequoaidb-dds-kubernetes-operator-base:1.0  AS ubi9

LABEL name="SequoiaDB DDS Kubernetes Operator" \
      vendor="SequoiaDB" \
      summary="SequoiaDB DDS Kubernetes Image" \
      description="SequoiaDB DDS Kubernetes Operator allowing to manage SequoiaDB DDS not leaving Kubernetes cluster" \
      maintainer="SequoiaDB Development <sdb_dev@sequoiadb.com>"

COPY --from=go_builder /usr/local/bin/sequoiadb-dds-kubernetes-operator /usr/local/bin/sequoiadb-dds-kubernetes-operator
COPY --from=go_builder /licenses/* /licenses
COPY LICENSE /licenses/
COPY --from=go_builder /usr/local/bin/dds-healthcheck /dds-healthcheck
# Mozilla licensed source code should be included
COPY  --from=go_builder /lib/hashicorp /lib
COPY build/init-entrypoint.sh /init-entrypoint.sh
COPY build/dds-entrypoint.sh /dds-entrypoint.sh

USER 2
