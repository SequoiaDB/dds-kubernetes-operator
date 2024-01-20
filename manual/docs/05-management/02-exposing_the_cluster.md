# 水平和垂直扩展

Kubernetes 和 OpenShift 平台所带来的一大优势是能够轻松的扩展现有的应用程序。向上或向下扩展应用程序的部署结构 Kubernetes 会创建新的 Pod 并将其设置到可用的节点上。

扩展可以是纵向和横向的。纵向扩展是为 SequoiaDB-DDS 节点添加更多计算或存储资源；横向扩展是为集群添加更多节点。高可用性在技术上看起来类似，因为它也涉及额外的节点，不同的是高可用性主要是为了在服务器或网络出现故障时保持系统的有效性。

## 垂直扩展

### 扩展计算资源

operator 部署和管理多个组件： SequoiaDB-DDS 复制集实例、路由和配置服务器实例等。要添加或减少 CPU 以及内存，需要编辑自定义资源中的相应部分。其中遵循 Kubernetes 原生的配置方式。

要为 SequoiaDB-DDS 集群添加更多资源，请编辑自定义资源中的以下部分：

```YAML
spec:
  replsets:
    resources:
      requests: 
        memory: 4G
        cpu: 2
      limits:
        memory: 4G
        cpu: 2
```

详细信息请参阅我们的自定义资源选项[参考文档](https://ujyczvcfvj.feishu.cn/docx/STKCdaq9DofrWUxSSYQcAhfTnBh#DFWZd6DV8ooUTExp46ocQlT3npd)。

### 扩展存储

Kubernetes 使用 PersistentVolume(PV) 和 PersistentVolumeClaim(PVC) 管理存储，PV 是管理员提供的存储段，PVC 是用户对存储的请求。在 Kubernetes v1.11 版中，新增允许用户增加现有 PVC 对象大小的功能，但是用户不能缩小现有 PVC 对象的大小。

### 具备扩展能力的卷

某些卷类型支持 PVC 扩展（详细信息请参阅 [Kubernetes 文档](https://kubernetes.io/zh-cn/docs/concepts/storage/persistent-volumes/)）。

您可以运行以下命令来检查您的存储卷是否支持扩展：

```Bash
kubectl get pvc -l app.kubernetes.io/instance=<CLUSTER_NAME>

# 示例输出:
# AllowVolumeExpansion: true
```

1. 获取 SequoiaDB-DDS 集群的卷列表：

    ```Bash
    kubectl get pvc -l app.kubernetes.io/instance=<CLUSTER_NAME>

    # 示例输出:
    # NAME                                STATUS   VOLUME                                     CAPACITY   ACCESS MODES   STORAGECLASS   AGE
    # mongod-data-my-cluster-name-cfg-0   Bound    pvc-a2b37f4d-6f11-443c-8670-de82ce9fc335   3Gi        RWO            standard       13m
    # mongod-data-my-cluster-name-cfg-1   Bound    pvc-ded949e5-0f93-4f57-ab2c-7c5fd9528fa0   3Gi        RWO            standard       12m
    # mongod-data-my-cluster-name-cfg-2   Bound    pvc-f3a441dd-94b6-4dc0-b96c-58b7851dfaa0   3Gi        RWO            standard       12m
    # mongod-data-my-cluster-name-rs0-0   Bound    pvc-b183c40b-c165-445a-aacd-9a34b8fff227   3Gi        RWO            standard       13m
    # mongod-data-my-cluster-name-rs0-1   Bound    pvc-f186426b-cbbe-4c31-860e-97a4dfca3de0   3Gi        RWO            standard       12m
    # mongod-data-my-cluster-name-rs0-2   Bound    pvc-6beb6ccd-8b3a-4580-b3ef-a2345a2c21d6   3Gi        RWO            standard       12m
    ```

2. 修改卷以增加大小

    您可以编辑 pvc 配置或运行如下 patch 命令（`NEW STORAGE SIZE`填写具体大小）：

    ```Bash
    kubectl patch pvc <pvc-name> -p '{ "spec": { "resources": { "requests": { "storage": "NEW STORAGE SIZE" }}}}'

    # 示例输出:
    # persistentvolumeclaim/mongod-data-my-cluster-name-rs0-0 patched
    ```

3. 运行 `describe` 命令检查扩展是否成功：

    ```Bash
    kubectl describe pvc <pvc-name>

    # 示例输出:
    # ...
    # Normal  ExternalExpanding           3m52s              volume_expand                                                                                     CSI migration enabled for kubernetes.io/gce-pd; waiting for external resizer to expand the pvc
    # Normal  Resizing                    3m52s              external-resizer pd.csi.storage.gke.io                                                            External resizer is resizing volume pvc-b183c40b-c165-445a-aacd-9a34b8fff227
    # Normal  FileSystemResizeRequired    3m44s              external-resizer pd.csi.storage.gke.io                                                            Require file system resize of volume on node
    # Normal  FileSystemResizeSuccessful  3m10s              kubelet           
    ```

    对群集的所有卷执行步骤 b 修改其大小

4. 现在我们增加了存储空间，但 StatefulSet 和自定义资源并不会自动同步。编辑自定义资源使用新的存储设置并应用：

    ```YAML
    spec:
      ...
      replsets:
        ...
        volumeSpec:
          persistentVolumeClaim:
            resources:
              requests:
                storage: <NEW STORAGE SIZE>
    ```

    应用自定义资源

    ```Bash
    kubectl apply -f cr.yaml
    ```

5. 删除 StatefulSet，使其与自定义资源同步：

    ```Bash
    kubectl delete sts <statefulset-name> --cascade=orphan
    ```

    Pod 不会宕机，operator 将重新创建 StatefulSet：

    ```Bash
    kubectl get sts <statefulset-name> --ascade=orphan

    # 示例输出:
    # my-cluster-name-rs0       3/3     39s
    ```

### 不具备扩展能力的卷

即使卷没有扩展能力也可以扩展集群的存储。我们需要逐个删除 Pod 及其持久卷，将数据重新同步到新卷。这种方式也可用于缩小存储空间。

1. 编辑自定义资源配置，调整为新的存储大小，如下所示：

    ```YAML
    spec:
      ...
      replsets:
        ...
        volumeSpec:
          persistentVolumeClaim:
            resources:
              requests:
                storage: <NEW STORAGE SIZE>
    ```

    以常规方式应用自定义资源更新：

    ```Bash
    kubectl apply -f deploy/cr.yaml
    ```

2. 使用 `orphan` 选项删除 StatefulSet：

    ```Bash
    kubectl delete sts <statefulset-name> --cascade=orphan
    ```

    Pod 不会停止运行，operator 将重新创建 StatefulSet：

    ```Bash
    kubectl get sts <statefulset-name>

    # 示例输出:
    # my-cluster-name-rs0       3/3     39s
    ```

3. 扩大集群规模（可选）

    要改变存储大小必须终止 Pod，这会降低集群的计算能力，并可能导致性能问题。为了提高运行时的性能，我们将把集群的规模从 3 个节点改为 5 个节点：

    ```YAML
    spec:
      ...
      replsets:
        ...
        size: 5
    ```

    应用配置更变

    ```Bash
    kubectl apply -f deploy/cr.yaml
    ```

    新的 Pod 将使用新的存储空间：

    ```Bash
    kubectl get pvc

    # 示例输出:
    # NAME                                STATUS   VOLUME                                     CAPACITY   ACCESS MODES   STORAGECLASS   AGE
    # mongod-data-my-cluster-name-cfg-0   Bound    pvc-a2b37f4d-6f11-443c-8670-de82ce9fc335   10Gi       RWO            standard       110m
    # mongod-data-my-cluster-name-cfg-1   Bound    pvc-ded949e5-0f93-4f57-ab2c-7c5fd9528fa0   10Gi       RWO            standard       109m
    # mongod-data-my-cluster-name-cfg-2   Bound    pvc-f3a441dd-94b6-4dc0-b96c-58b7851dfaa0   10Gi       RWO            standard       108m
    # mongod-data-my-cluster-name-rs0-0   Bound    pvc-b183c40b-c165-445a-aacd-9a34b8fff227   19Gi       RWO            standard       49m
    # mongod-data-my-cluster-name-rs0-1   Bound    pvc-f186426b-cbbe-4c31-860e-97a4dfca3de0   19Gi       RWO            standard       47m
    # mongod-data-my-cluster-name-rs0-2   Bound    pvc-6beb6ccd-8b3a-4580-b3ef-a2345a2c21d6   19Gi       RWO            standard       45m 
    ```

4. 逐个删除具有旧存储容量的 PVC 和 Pod。等待新的 Pod 起来并且数据同步后再删除另一个 Pod

    ```Bash
    kubectl delete pvc <PVC NAME>
    kubectl delete pod <POD NAME>
    ```

    新的 PVC 将与 Pod 一起创建。

## 水平扩展

群集的实例数量由[自定义资源选项](https://ujyczvcfvj.feishu.cn/docx/STKCdaq9DofrWUxSSYQcAhfTnBh#DFWZd6DV8ooUTExp46ocQlT3npd)配置中的`size`控制。

> **Note**
>
> operator 不允许使用 `kubectl scale statefulset <StatefulSet name>` 命令水平扩展 SequoiaDB-DDS，因为这会导致`size`配置选项不同步。

您可以通过在配置文件的相应位置设置该选项，分别更改群集不同组件实例的数量：

- `replsets.size` 用于设置 SequoiaDB 复制集实例的数量
- `replsets.arbiter.size` 用于设置副本集中仲裁器实例的数量
- `sharding.configsvrReplSet.size` 用于设置配置服务器实例的数量
- `sharding.mongos.size` 用于设置路由服务器实例的数量

例如，`deploy/cr.yaml` 中的以下修改将把 SequoiaDB-DDS 复制集实例的数量设置为 5 个：

```YAML
spec:
  ...
  replsets:
    ...
    size: 5
```

运行 `kubectl apply -f deploy/cr.yaml` 命令，应用配置变更
