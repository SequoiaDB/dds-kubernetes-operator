# 测试 dds operator

## 环境需求

需要安装如下软件用以支持 dds operator 的测试：

* [kubectl](https://kubernetes.io/docs/tasks/tools/) - Kubernetes command-line tool
* [sed](https://www.gnu.org/software/sed/manual/sed.html) - CLI stream editor
* [helm](https://helm.sh/) - the package manager for Kubernetes
* [jq](https://stedolan.github.io/jq/) - command-line JSON processor
* [yq](https://github.com/mikefarah/yq) - command-line YAML processor

非必要：
* [gcloud](https://cloud.google.com/sdk/gcloud) - Google Cloud command-line tool
如需要在 Openshift 上测试 dds，则安装
* [oc](https://docs.openshift.com/container-platform/4.7/cli_reference/openshift_cli/getting-started-cli.html) - Openshift command-line tool


## 测试

指定仓库。以便用例中依赖的各种镜像能够被正确获取

```
export REGISTRY=<仓库地址>
```

```
export HELM_REPO_CA_FILE=<本机路径>/ca.crt
```

**Note:** k8s 集群的每台机器都需要为镜像仓库配置 https，以便正常获取各种所需镜像


指定用于测试的 dds operator 镜像。默认为 REGISTRY/sequoiadb/sequoiadb-dds-kubernetes-operator:${GIT_BRANCH}

```
export IMAGE=<仓库地址>/<项目名称>/sequoaidb-dds-kubernetes-operator:0.1.0
```

指定用于测试的 dds 镜像。默认为 REGISTRY/sequoiadb/sequoiadb-dds:latest

```
export IMAGE_DDS=<仓库地址>/<项目名称>/sequoaidb-dds:latest
```

运行全部功能用例:

```
./e2e-tests/run
```

运行指定功能用例:

```
./e2e-tests/init-deploy/run
./e2e-tests/arbiter/run
./e2e-tests/limits/run
./e2e-tests/scaling/run
....
```

保存测试执行的输出:
```
./e2e-tests/run >> /tmp/tests-run.out 2>&1
```

一般情况下，每个用例都有自身的 namespace，用例执行失败后残留的对象不会被清理。设置如下环境变量自动清理:

```
export CLEAN_NAMESPACE=1
```

**Note:** 会清理除默认与系统外的 **所有 namespaces**！


开启 debug 测试模式，除了测试结果外，还会将执行的命令作为结果的一部分输出

```
export DEBUG_TESTS=1
```
