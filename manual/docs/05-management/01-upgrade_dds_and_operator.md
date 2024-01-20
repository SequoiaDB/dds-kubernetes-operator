# 升级 DDS 和 operator

operator 支持手动升级到较新的版本，可升级的组件如下：

- SequoaiDB(DDS) Kubernetes operator
- CRD
- SequoaiDB(DDS)

## 升级 operator 与 CRD

### 通过 kubectl 升级

如果是通过 kubectl 安装的 operator 可使用该方式升级 operator 与 CRD

- 获取新版本的 crd.yaml 与 rbac.yaml
- 更新 crd 与 rbac

    ```Bash
    kubectl apply --server-side -f <new crd.yaml>
    kubectl apply -f <new rbac.yaml>
    ```

- 获取新版本 operator 镜像
- 更新 operator

    ```Bash
    kubectl patch deployment sequoiadb-dds-kubernets-operator -p'{"spec":{"template":{"spec":{"containers":[{"name":"sequoiadb-dds-kubernets-operator","image":<新版 operator 镜像>}]}}}}'
    ```

- 查看更新状态信息

    ```Bash
    kubectl rollout status deployments sequoiadb-dds-kubernets-operator
    ```

> **Note**
>
> - operator Pod 上设置的标签在升级期间不会更新
> - operator 升级后，会自动重启 SequoaiDB(DDS) 集群

### 通过 helm 升级

如果通过 Helm 安装 operator，则可使用 `helm upgrade` 升级 operator 与 CRD

- 升级 operator

    ```Bash
    helm upgrade my-operator sequoiadb/sequoiadb-dds-kubernets-operator --version <new version>
    ```

    如果之前安装带有一些自定义参数，那么升级时也应该带上这些自定义参数，示例如下

    ```Bash
    helm my-operator sequoiadb/sequoiadb-dds-kubernets-operator --version <new version> -f my-values.yaml
    ```

- 获取新版本的 crd.yaml 与 rbac.yaml
- 更新 crd 与 rbac

    ```Bash
    kubectl apply --server-side -f <new crd.yaml>
    kubectl apply -f <new rbac.yaml>
    ```

## 升级 DDS

### 通过 kubectl 升级

如果之前是通过 kubectl 部署的 SequoiaDB(DDS)，则可使用如下方式升级

- 获取新版本的 SequoiaDB(DDS) 集群

> **Note**
>
> 升级 dds 前，请先检查新版本 dds 与当前 operator 的版本兼容性

- 升级 dds

    ```Bash
    kubectl patch dds my-cluster-name --type=merge --patch '{
        "spec": {
        "crVersion":"<新版本>",
        "image": "<新版本 dds 镜像>"
        }}'
    ```

- 查看各节点的更新状态信息

    ```Bash
    kubectl rollout status sts my-cluster-name-rs0
    kubectl rollout status sts my-cluster-name-cfg
    kubectl rollout status sts my-cluster-name-mongos
    ```

    查看各节点所属 pod 状态。当所有 pod 重启完成后，更新 dds 成功

    ```Bash
    kubectl get pods
    ```

### 使用 helm 升级 DDS

如果之前是通过 helm 部署的 SequoiaDB(DDS)，则可使用如下方式升级

    ```Bash
    helm upgrade my-operator sequoiadb/sequoiadb-dds --version <new version>
    ```
