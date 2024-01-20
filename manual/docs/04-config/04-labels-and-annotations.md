# 标签与注释

 [标签](https://kubernetes.io/docs/concepts/overview/working-with-objects/labels/) 和[注释](https://kubernetes.io/docs/concepts/overview/working-with-objects/annotations/) 用于将附加元数据信息附加到 Kubernetes 资源。标签和注释非常相似。它们之间的区别在于，Kubernetes 使用标签来识别和选择对象，而注释则为资源分配额外的*非识别*信息。因此，注释的典型作用是促进与一些外部工具的集成。

## 设置标签和注释

- 如下 `deploy/cr.yaml` 示例，为自定义资源元的数据部分将标签、注释

  ```YAML
  apiVersion: dds.sequoiadb.com/v1
  kind: SequoiaDBDDSServer
  metadata:
    name: my-cluster-name
    annotations:
      sequoiadb.com/issue-vault-token: "true"
    labels:
      ...
  ```

- 查看资源的标签，示例如下

  ```Bash
  kubectl get pod my-cluster-name-rs0-0 --show-labels
  ```

- 查看资源的注释，示例如下

  ```Plaintext
  kubectl get pod my-cluster-name-rs0-0 -o jsonpath='{.metadata.annotations}'
  ```

- 保留标签

  在 Service per Pod模式下，operator 会从 operator 为 Pod 创建的服务中删除未知注释和标签，当前也可以通过`spec.ignoreAnnotations`与`spec.ignoreLabels`字段保留它们中，示例如下：

    ```YAML
    spec:
      ignoreAnnotations:
        - some.custom.cloud.annotation/smth
      ignoreLabels:
        - some.custom.cloud.label/smth
    ...
    ```

  应用上述片段后，以下注释和标签将不会被删除

    ```YAML
    kind: Service
    apiVersion: v1
    metadata:
      name: my-cluster-name-cfg
      ...
      labels:
        some.custom.cloud.label/smth: somethinghere
        ...
      annotations:
        some.custom.cloud.annotation/smth: somethinghere
        ...
    ```
