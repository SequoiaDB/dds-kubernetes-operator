# 初步故障排除

SequoiaDB(DDS) operator 使用自定义资源来管理群集各个组件的选项。

- `sequoiadbddsservers.dds.sequoiadb.com` 自定义资源包含适用于 SequoiaDB(DDS) 的选项（简称 dds）

首先可以使用 `kubectl get` 命令查询自定义资源：

```Bash
kubectl get dds -n <namespace>

# 示例输出：
# NAME              ENDPOINT                                           STATUS   AGE
# my-cluster-name   my-cluster-name-mongos.default.svc.cluster.local   ready    5m26s
```

自定义资源应处于 `ready` 状态。

> **Note**
>
> 您可以检查哪些 SequoiaDB(DDS) 自定义资源存在，并获取有关它们的一些信息，如下所示：
> `kubectl api-resources | grep -i sequoiadb`

## 检查 Pod 的状态

如果自定义资源不是 `ready` 状态，则有必要检查单个 Pod。具体方法如下：

```Bash
kubectl get pods -n <namespace>

# 示例输出：
# NAME                         READY    STATUS      RESTARTS     AGE 
# my-cluster-name-db-cfg-0          1/1      running     0            8m23s
# my-cluster-name-db-cfg-1          1/1      running     0            8m7s
# my-cluster-name-db-cfg-2          1/1      running     0            7m52s
# my-cluster-name-mongos-0          1/1      running     0            5m48s
# my-cluster-name-mongos-1          1/1      running     0            5m33s
# my-cluster-name-mongos-2          1/1      running     0            5m20s
# my-cluster-name-rs0-0             2/2      running     0            8m23s
# my-cluster-name-rs0-1             2/2      running     0            8m7s
# my-cluster-name-rs0-2             2/2      running     0            7m52s
```

上述命令提供了以下信息：

- `READY` 表示 Pod 中有多少容器已准备就绪。在上面的示例中，`my-dds-dds-rs0-0` Pod 的两个容器已全部就绪（2/2）。要使应用程序正常运行，Pod 的所有容器都应准备就绪。
- `STATUS` 表示 Pod 的当前状态。Pod 应处于 `runing` 状态，以确保应用程序按预期运行。你可以在 [Kubernetes 官方文档](https://kubernetes.io/zh-cn/docs/concepts/workloads/pods/pod-lifecycle/#pod-phase)中找到其他可能的状态。
- `RESTARTS` 表示 Pod 的容器重启了多少次。这受到[容器重启策略](https://kubernetes.io/zh-cn/docs/concepts/workloads/pods/pod-lifecycle/#restart-policy)的影响。在理想情况下，重启次数为零，意味着从一开始就没有问题。如果重启次数超过零，就有必要检查一下发生这种情况的原因。
- `AGE`：表示 Pod 运行了多长时间。需要检查该值的是否存在异常。

您可以使用 `kubectl describe pods <pod-name>` 命令查找特定 Pod 的更多详细信息。

```Bash
kubectl describe pods my-cluster-name-rs0-0

# 示例输出：
# ...
# Name:         my-cluster-name-rs0-0
# Namespace:    default
# ...
# Controlled By:  StatefulSet/my-cluster-name-rs0
# ...
#    Restart Count:  0
#    Limits:
#      cpu:     300m
#      memory:  500M
#    Requests:
#      cpu:      300m
#      memory:   500M
#    Liveness:   exec [/opt/dds/dds-healthcheck k8s liveness --ssl --sslInsecure --sslCAFile /etc/dds-ssl/ca.crt --sslPEMKeyFile /tmp/tls.pem --startupDelaySeconds 7200] delay=60s timeout=10s period=30s #success=1 #failure=4
#    Readiness:  tcp-socket :27017 delay=10s timeout=2s period=3s #success=1 #failure=8
#    Environment Variables from:
#      internal-my-cluster-name-users  Secret  Optional: false
#    Environment:
# ...
#    Mounts:
# ...
# Volumes:
# ...
# Events:                      <none>
```

它提供了大量有关容器、资源、容器状态和事件的信息。因此，应检查 `describe` 命令的输出查看是否存在异常。

# 在容器里执行命令

如果想使用远程访问 "就地" 检查容器的内容，可以使用 `kubectl exec` 命令。它允许你在容器中运行任何命令或打开一个交互式 shell 会话。当然，只有当容器支持 shell 访问并处于 "Running" 状态时，你才能对容器进行 shell 访问。

在下面的示例中，我们将访问 `my-cluster-name-rs0-0` Pod 的 `mongod` 容器，运行 `date`命令：

```Bash
kubectl exec -it my-cluster-name-rs0-0 -c mongod -- date

# 示例输出：
# Thu Nov 24 10:01:17 UTC 2022
```

如果执行容器不存在的命令则会显示错误。例如，通过执行 `kubectl exec -it my-cluster-name-rs0-0 -c mongod -- time` 试图运行容器中不存在的 `time` 命令，会显示以下结果：

```Bash
OCI runtime exec failed: exec failed: unable to start container process: exec: "time": executable file not found in $PATH: unknown command terminated with exit code 126
```

打开交互式终端、在容器中执行一对命令并退出：

```Bash
kubectl exec -it my-cluster-name-rs0-0 -c mongod -- bash
[sdbadmin@my-cluster-name-rs0-0 db]$ cat /etc/hostname
my-cluster-name-rs0-0
[sdbadmin@my-cluster-name-rs0-0 db]$ exit
exit
$
```

# 检查日志

日志提供有价值的信息。检查数据库 Pod 和 operator Pod 的日志很有意义。以下 `kubectl logs` 命令行参数有助于检查日志：

|   |   |
|---|---|
|参数|描述|
|`--container=<container-name>`|如果 Pod 中有多个容器，则打印特定容器的日志|
|`--follow`|跟踪实时输出的日志|
|`--since=<time>`|打印指定时间之后的日志，例如：--since="10s"|
|`--timestamps`|在日志中打印时间戳（时区取自容器）|
|`--previous`|打印容器的上一次实例化。这在容器重启时非常有用，因为在这种情况下，需要检查容器重启的日志。并非在所有情况下都有以前实例化的日志。|

在如下的示例中，我们将访问 `my-cluster-name-rs0-0` Pod 的容器。

- 检查 `mongod` 容器的日志：

    ```Bash
    kubectl logs my-cluster-name-rs0-0 -c mongod
    ```

- 过滤 `mongod` 容器中不超过 600 秒的日志：

    ```Bash
    kubectl logs my-cluster-name-rs0-0 -c mongod --since=600s
    ```

- 检查 `mongod` 容器先前实例的日志（如果有）：

    ```Bash
    kubectl logs my-cluster-name-rs0-0 -c mongod -previous
    ```

- 检查 `mongod` 容器的日志，使用 jq JSON 处理器解析输出：

    ```Bash
    kubectl logs my-cluster-name-rs0-0 -c mongod -f | jq -R 'fromjson?
    ```

## 更改日志的显示方式

你还可以更改日志的显示方式：使用结构化表示法（生成便于解析的 JSON），或使用具有特定级别的传统控制台日志。可通过编辑 `deploy/``operator``.yml` 文件来更改日志的显示方式：

```YAML
env:
    ...
    name: LOG_STRUCTURED
    value: 'false'
    name: LOG_LEVEL
    value: INFO
    ...
```
