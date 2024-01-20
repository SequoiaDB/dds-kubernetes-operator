# 暴露集群

 operator 部署的 SequoiaDB(DDS) 集群通过 [Kubernetes service](https://kubernetes.io/docs/concepts/services-networking/service/) 对外部提供服务

## 访问分片集群

 在 SequoiaDB(DDS) 分片集群中，通过 DB Router 对外提供集群服务

![replaset图][replaset]

 访问分片集群的 URI 如下所示（用户凭证需要从 Secret 中获取）：

```Bash
mongo "mongodb://userAdmin:userAdminPassword@my-cluster-name-mongos.<namespace name>.svc.cluster.local/admin?ssl=false"
```

## 访问副本集

 对于副本集集群，外部应用程序需要访问副本集的所有 pod

![shards图][shards]

 访问副本集集群的 URI 如下所示（用户凭证需要从 Secret 中获取）：

```Bash
mongodb://databaseAdmin:databaseAdminPassword@my-cluster-name-rs0.<namespace name>.svc.cluster.local/admin?replicaSet=rs0&ssl=false"
```

## 访问 Pod

 有时需要直接访问单个 pod，operator 可以为每个 pod 分配一个 [Kubernetes service](https://kubernetes.io/docs/concepts/services-networking/service/)，以满足需要。在 cr.yaml 中的 `replsets`、`sharding` 部分可以配置 `expose` 来为 pod 分配 service。

- `expose.enabled`将选项设置为`true`允许通过 service 公开 Pod，
- 设置`expose.exposeType`选项指定要使用的 IP 地址类型：
  - `ClusterIP`- 使用内部静态 IP 地址公开 Pod 的服务
  - `NodePort`- 在每个 Kubernetes 节点的 IP 地址的静态端口上公开 Pod 的服务。可通过节点地址和端口号从集群外部访问该服务，但该地址将绑定到特定的 Kubernetes 节点。
  - `LoadBalancer`- 使用云提供商的负载均衡器向外部公开 Pod 的服务

 访问 pod 的 URI 示例如下

```Bash
mongodb://databaseAdmin:databaseAdminPassword@<ip1>:<port1>,<ip2>:<port2>,<ip3>:<port3>/admin?replicaSet=rs0&ssl=false
```

## 使用水平分割 DNS 公开副本集

 [水平分割 DNS](https://en.wikipedia.org/wiki/Split-horizon_DNS)为每个副本集 Pod 提供一组 DNS URI 供外部使用。这允许从 Kubernetes 集群内部和 Kubernetes 外部与副本集 Pod 进行通信。`replset.horizons`可以通过“自定义资源”选项中的小节来配置水平分割。在`cr.yaml` 中可通过`replset.horizons`配置，示例如下：

```YAML
    ...
    replsets:
      - name: rs0
        expose:
          enabled: true
          exposeType: LoadBalancer
        horizons:
          cluster1-rs0-0:
            external: rs0-0.mycluster.xyz
            external-2: rs0-0.mycluster2.xyz
          cluster1-rs0-1:
            external: rs0-1.mycluster.xyz
            external-2: rs0-1.mycluster2.xyz
          cluster1-rs0-2:
            external: rs0-2.mycluster.xyz
            external-2: rs0-2.mycluster2.xyz
```

 供外部使用的 URI 被指定为键值对，其中键是任意名称，值是实际的 URI。

 水平分割有以下限制：

- 仅当客户端使用 TLS 证书连接时才支持与 Horizon 域连接，并且这些 TLS 证书需要手动生成
- SequoiaDB(DDS) 不允许在 Horizons 中重复域名
- SequoiaDB(DDS) 不允许在 Horizons 中使用 IP 地址
- 应为副本集的所有 Pod 设置 Horizons ，或者根本不设置
- 应在现有集群上配置 Horizons


[^_^]:本文使用的链接
[replaset]:../images/replset.png
[shards]:../images/shards.png
