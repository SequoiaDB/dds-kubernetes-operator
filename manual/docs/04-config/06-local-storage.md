# 本地存储支持

 在 Kubernetes 支持的多种卷类型中，有两种卷类型允许 Pod 容器访问节点上的部分本地文件系统：**emptyDir**和 **hostPath**。

## emptyDir

 当 Pod 分配给节点时，会创建Pod [emptyDir 卷。](https://kubernetes.io/docs/concepts/storage/volumes/#emptydir)该卷最初是空的，当 Pod 从节点中删除时，该卷将被删除。Pod 中的容器可以读写 `emptyDir`卷中的文件。在 `cr.yaml`中设置 `emptyDir`示例如下

```YAML
volumeSpec:
  emptyDir：{}
```

## hostPath

 [hostPath 卷](https://kubernetes.io/docs/concepts/storage/volumes/#hostpath)将主机节点文件系统中的现有文件或目录挂载到 Pod 中。如果 pod 被删除，数据将保留在主机节点的文件系统中。在 `cr.yaml`中设置`hostPath`示例如下

```YAML
volumeSpec:
  hostPath:
    path: /data
    type: Directory
```

 请注意，您必须手动创建 hostPath 并且应具有以下属性：

- 访问权限
- 所有权
- SELinux 安全上下文