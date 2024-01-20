# 删除集群

清理 Kubernetes 环境的原因可能各不相同：从试用部署转向生产部署、测试实验性配置等。无论哪种情况，都需要移除部分（或全部）对象：

- 由 operator 管理的 SequoiaDB(DDS) 群集的 Distribution
- 用于 SequoiaDB(DDS) 本身的 operator
- 与 operator 一起部署的自定义资源定义
- PVC 和 secret 等资源

## 删除数据库集群

删除数据库群集意味着删除与其相关的自定义资源。

> **Note**
>
> 自定义资源中定义了两个 [finalizers](https://kubernetes.io/docs/tasks/extend-kubernetes/custom-resources/custom-resource-definitions/#finalizers) ，用于定控制删除资源的行为
> - `finalizers/delete-``dds-pods-in-order`：当集群发生删除事件时按正确顺序删除 Pod，默认开启
> - `finalizers/delete``-dds``-pvc`：在集群删除事件后删除适当的 pvc，默认关闭

步骤如下：

1. 列出自定义资源。替换 `<namespace>` 占位符

    ```Bash
    kubectl get dds -n <namespace>
    ```

2. 删除带有群集名称的自定义资源

    ```Bash
    kubectl delete dds <cluster_name> -n <namespace>
    ```

    停止和删除群集可能需要一段时间。

3. 再次列出自定义资源，检查群集是否已删除：

    ```Bash
    kubectl get dds -n <namespace>

    # 示例输出:
    # No resources found in <namespace> namespace.
    ```

## 删除 operator

可以通过 kubectl 或 helm 删除 operator

### Kubectl

要卸载操作器，请删除与之相关的 [Deployments](https://kubernetes.io/zh-cn/docs/concepts/workloads/controllers/deployment/)。

1. 列出所有 `deployment`

    ```Bash
    kubectl get deploy -n <namespace>

    # 示例输出：
    # NAME                                  READY   UP-TO-DATE   AVAILABLE   AGE
    # sequoiadb-dds-kubernetes-operator     1/1     1            1           67m
    ```

2. 删除命名为 `sequoiadb-dds-*` 的所有 `deployment`

    ```Bash
    kubectl delete deploy sequoiadb-dds-kubernetes-operator -n <namespace>
    ```

3. 通过列出 Pod 检查 operator 是否已删除

    ```Bash
    kubectl get pods -n <namespace>

    # 示例输出:
    # No resources found in <namespace> namespace.
    ```

4. 如果不只是删除特定命名空间中的 operator 和数据库群集，而是要清理整个 Kubernetes 环境，也可以删除 [CustomRecourceDefinitions (CRDs)](https://kubernetes.io/zh-cn/docs/concepts/extend-kubernetes/api-extension/custom-resources/)

    > **Note**
    >
    > Kubernetes 中的 CRD 是作用于所有命名空间的。如果某个命名空间中还存在 operator 和数据库集群，就不能删除 CRD。

    列出所有的 CRD

    ```Bash
    kubectl get crd

    # 示例输出:
    # NAME                                     CREATED AT
    # sequoiadbddsservers.dds.sequoiadb.com    2023-12-20T10:16:09Z
    ```

5. 删除 `sequoiadbddsservers.dds.sequoiadb.com` CRD

    ```Bash
    kubectl delete crd sequoiadbddsservers.dds.sequoiadb.com

    # 示例输出:
    # customresourcedefinition.apiextensions.k8s.io "sequoiadbddsservers.dds.sequoiadb.com" deleted
    ```

### Helm

要删除 operator，请执行以下操作：

1. 列出 Helm charts:

    ```Bash
    helm list -n <namespace>

    # 示例输出:
    # my-dds      <namespace>         1           2023-10-31 10:18:10.763049 +0100 CET    deployed    dds-db-3.4.2         3.4.2
    # my-op       <namespace>         1           2023-10-31 10:15:18.41444 +0100 CET     deployed    dds-operator-0.1.0   0.1.0
    ```

2. 删除 SequoiaDB(DDS) 的 [release 对象](https://helm.sh/zh/docs/intro/using_helm/#%E4%B8%89%E5%A4%A7%E6%A6%82%E5%BF%B5)

    ```Bash
    helm uninstall my-dds --namespace <namespace>
    ```

3. 删除 operator 的 [release 对象](https://helm.sh/zh/docs/intro/using_helm/#%E4%B8%89%E5%A4%A7%E6%A6%82%E5%BF%B5)

    ```Bash
    helm uninstall my-op --namespace <namespace>
    ```

## 清理资源

默认情况下，删除群集后，与 TLS 相关的对象和数据卷会保留在 Kubernetes 环境中，以便在不丢失数据的情况下重新创建群集。如果要删除它们，请执行以下操作：

1. 删除 pvc

    列出所有 pvc

    ```Bash
    kubectl get pvc -n <namespace>
    ```

    删除与群集相关的 PVC：

    ```Bash
    kubectl delete pvc <pvc_name> -n <namespace>
    ```

2. 删除 secrets
    
    列出所有 secrets

    ```Bash
    kubectl get secrets -n <namespace>
    ```

    删除 secrets

    ```Bash
    kubectl delete secret <secret_name> -n <namespace>
    ```
