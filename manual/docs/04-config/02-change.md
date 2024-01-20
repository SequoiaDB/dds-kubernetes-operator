# 更改 dds 配置

 SequoiaDB(DDS) 自身有非常多的配置参数，可通过如下方式，将指定或更改 SequoiaDB(DDS) 的相关配置：

- 编辑`deploy/cr.yaml`文件
- 使用 ConfigMap 对象
- 使用 Secret 对象

对于 TLS/SSL 的更改将会忽略，因为这会破坏 operator 的行为

##  编辑`deploy/cr.yaml`文件

 将 SequoiaDB(DDS) 的配置添加到 `deploy/cr.yaml`，示例如下：

```YAML
spec:
  ...
  replsets:
    - name: rs0
      size: 3
      configuration: |
        operationProfiling:
          mode: slowOp
        systemLog:
          verbosity: 1
      ...
```

 应用 cr.yaml，使配置生效

```Bash
kubectl apply -f cr.yaml -n <namespace>
```

## 使用 ConfigMap

 通过 ConfigMap 可向容器化应用程序内传递或更新配置数据。您可以使用 [ConfigMap](https://kubernetes.io/docs/tasks/configure-pod-container/configure-pod-configmap/) 和集群重新启动来重置配置选项。ConfigMap 的名称应由集群名称和特定后缀组成：

- `my-cluster-name-rs0-mongod`对于副本集 (mongod) Pod，
- `my-cluster-name-cfg-mongod`对于配置服务器 Pod，
- `my-cluster-name-mongos`对于 mongos Pod，

 示例如下：

1. 创建一个`mongod.conf`配置文件，并写入一些所需的配置：

    ```YAML
    operatiooperationProfiling:
      mode: slowOp
    systemLog:
      verbosity: 1
    ```

2. 创建 ConfigMap

    ```Bash
    kubectl create configmap my-cluster-name-rs0-mongod --from-file=mongod.conf=mongod.conf
    ```

3. 查看创建的 ConfigMap，请使用以下命令

    ```Bash
    kubectl describe configmaps my-cluster-name-rs0-mongod
    ```

## 使用 secrets

operator 还可以将 SequoiaDB(DDS) 的配置存储在 secrets 中，这可对一些敏感的数据进行额外保护。secrets  名称应由集群名称和特定后缀组成：

- `my-cluster-name-rs0-mongod`对于副本集 Pod，
- `my-cluster-name-cfg-mongod`对于配置服务器 Pod，
- `my-cluster-name-mongos`对于 mongos Pod，

另外不同节点的配置选项应该放在不同的的键下：

- `data.mongod`副本集 (mongod) 和配置服务器 Pod 的配置
- `data.mongos`mongos 的配置

示例如下：

1. 创建一个`mongod.conf`配置文件，并写入一些所需的配置：

    ```YAML
    operatiooperationProfiling:
      mode: slowOp
    systemLog:
      verbosity: 1
    ```

2. 进行 Base64 编码，如下所示：

    ```Bash
    cat mongod.conf | base64 --wrap=0
    ```

3. 查看 Base64 编码的字符串中的内容

    ```Bash
    echo "ICAgICAgb3BlcmF0aW9uUHJvZmlsaW5nOgogICAgICAgIG1vZGU6IHNsb3dPc\AogICAgICBzeXN0ZW1Mb2c6CiAgICAgICAgdmVyYm9zaXR5OiAxCg==" | base64 --decode
    ```

4. 准备 secrets 的 yaml 文件：`deploy/my-mongod-secret.yaml`

    ```YAML
    apiVersion: v1
    kind: Secret
    metadata:
      name: my-cluster-name-rs0-mongod
    data:
      mongod.conf: "ICAgICAgb3BlcmF0aW9uUHJvZmlsaW5nOgogICAgICAgIG1vZGU6IHNsb3dPc\
      AogICAgICBzeXN0ZW1Mb2c6CiAgICAgICAgdmVyYm9zaXR5OiAxCg=="
    ```

5. 创建 secrets

    ```Bash
    kubectl create -f deploy/my-mongod-secret.yaml
    ```
