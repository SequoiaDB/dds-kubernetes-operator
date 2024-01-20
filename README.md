# sequoiadb-dds-kubernetes-operator

## 概述

用以支持 SequoiaDB-DDS 在 kubernetes 上部署及运维的 operator

## 工程介绍

```
├── build                  # 存放构建镜像的相关脚本
├── clientcmd              # 在 pod 中执行 cmd 的接口
├── cmd                    # 代码入口
│   ├── dds-healthcheck       # dds 节点 healthcheck 工具代码入口
│   └── manager               # dds operator 代码入口
├── config                 # crd 相关配置文件
├── deploy                 # 用于部署、使用的相关配置示例文件
├── e2e-tests              # 功能测试用例
│   ├── run                   # 用例执行总入口
│   └── ...
├── healthcheck            # healthcheck 工具代码实现
├── manual                 # 使用手册
│   ├── docs                  # 文档，包含 md 文件、图片
│   ├── mkdocs.yaml           # 生成文档的配置文件
│   └── ...
├── Makefile               # 编译脚本
├── pkg                    # dds operator 代码实现
│   ├── apis                  # api 资源实现
│   ├── controller            # controller 实现
│   └── ...
├── version                # 版本信息
└── ...
```

## 构建环境

* docker 24.0.7
* make 4.1
* go 1.20.5

## 构建镜像

从内网仓库获取基础镜像
```
docker image pull <仓库地址>/docker.io/library/ubuntu:jammy
docker image tag <仓库地址>/docker.io/library/ubuntu:jammy ubuntu:jammy
```

本地构建
```bash
make build
```

发布镜像至内网镜像仓库

1.在镜像仓库中创建个人项目，如已有则无需创建

2.使用个人的账号登录 docker

```bash
docker login <仓库地址> -u <用户名> -p <密码>
```

3.设置项目名、镜像版本、镜像仓库

```bash
export IMAGE_TAG_OWNER="<个人项目>"  # 默认为 sequoiadb
export VERSION="<镜像版本>"          # 默认为代码分支名称
export DOCKER_REGISTRY="<仓库地址>"  # 没有默认值，需要自行填写
export DOCKER_PUSH=1                # 取值 0： 不发布；1：发布。默认为 0
```

4.构建镜像并发布

```bash
make build
```

说明：

- 更多构建选项参考 make help
- 使用手册（.pdf） 生成方式参考 manual/README.md

## 测试执行

### 单元测试用例

单元测试与代码存放在一起，通过 vscode 直接运行即可。示例

```
./pkg/apis/dds/v1/
├── dds_defaults.go
├── dds_defaults_test.go   # 单元测试用例
├── dds_types.go
├── ...
```

### 功能测试用例

功能测试用例位于 ./e2e-tests 目录。运行的环境准备、用例的执行方式参考 ./e2e-tests/README.md

## 使用

### 通过 kubectl 快速部署

**Note:** 需要检查 bundle.yaml、cr-minimal 中的 dds 镜像、dds operator 镜像是否符合需要

1.通过 `deploy/bundle.yaml` 部署 sequoiadb-dds-kubernetes-operator

```sh
kubectl apply --server-side -f http://gitlab.sequoiadb.com/sequoiadb/sequoiadb-dds-kubernetes-operator/raw/main/deploy/bundle.yaml
```

2.以 `deploy/cr-minimal` 为例，部署一个简单的 sequoiadb-dds 集群

```sh
kubectl apply -f http://gitlab.sequoiadb.com/sequoiadb/sequoiadb-dds-kubernetes-operator/raw/main/deploy/cr-minimal.yaml
```

**Note:** 如果 k8s 集群没有 pv，则可将 `cr-minimal` 中的 persistentVolumeClaim 改为 emptyDir，示例如下：

```sh
      volumeSpec:
        emptyDir: {}
      #   persistentVolumeClaim:
      #     resources:
      #       requests:
      #         storage: 3Gi
```

3.查看 dds 节点与 dds operator pod

```
kubectl get pods
```
