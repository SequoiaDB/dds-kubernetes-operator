# DDS 分片

 分片可为数据库提供水平扩展能力，将数据分布到多个 SequoiaDB(DDS) Pod 上。它对大型数据集非常有用，特别是在单台机器的整体处理速度或存储容量不够时。分片允许在多台计算机上分割数据，并将每个请求单独路由到所需的数据子集（即所谓的分片）。

 SequoiaDB(DDS) 分片涉及以下组件：

- `shard` - 包含存储在数据库中的数据子集的副本集
- `mongos` - 查询路由器，它是客户端应用程序的入口
- `config servers` - 用于存储分片数据库集群的元数据和配置设置的副本集

## 开启和关闭分片

 分片由 `deploy/cr.yaml` 配置文件的`sharding` 部分控制，默认情况下开启。

 要启用分片，请将 `sharding.enabled` 关键字设置为 `true`（这将把现有的 SequoiaDB(DDS) 复制集节点改造为分片节点）。要禁用分片，请将 `sharding.enabled` 关键字设置为 `false`。

 开启分片后，operator 会使用配置服务器和 mongos 实例运行副本集。它们的数量分别由 `configsvrReplSet.size` 和 `mongos.size`配置控制。

 配置服务器默认带有 `cfg` 复制集名称，operator 会在 StatefulSet 和 Service 中使用该名称。如果需要自定义该名称（例如，在将 SequoiaDB(DDS) 集群从裸机安装迁移到 Kubernetes 时），你可以在 `deploy/cr.yaml`配置文件中设置 `replsets.configuration` 的值以覆盖默认的 `cfg` 名称，具体如下：

```YAML
...
configuration: |
  replication:
    replSetName: customCfgRS
    ...
```

 默认情况下，`deploy/cr.yaml` 配置文件的 `replsets` 部分只包含一个副本集，即 `rs0`。你可以用类似的方法在 `replsets` 部分添加不同的副本集。请注意，只有在分片功能开启的情况下，才有可能拥有多个副本集。

只有当分区不包含应用程序（非 system 集合）集合时，operator 才能删除该分区。

## 检查分片集群和非分片集群的连接性

 打开分片后，就可以将 `mongos` 服务作为访问数据库的入口。如果不使用分片，则必须访问副本集的 `mongod` 进程。

 1. 你需要管理员用户的用户名和密码才能访问群集。使用 `kubectl get secrets` 命令查看 Secrets 对象列表（默认情况下，其 Secrets 对象名称为 `my-cluster-name-secrets`）。然后，使用 `kubectl get secret my-cluster-name-secrets -o yaml` 命令返回生成的 Secrets 的 YAML 文件，其中包括 `SEQUOIADB_DDS_DATABASE_ADMIN_USER` 和 `SEQUOIADB_DDS_DATABASE_ADMIN_PASSWORD` 字符串，其输出示例内容如下：

    ```YAML
    ...
    data:
      ...
      SEQUOIADB_DDS_DATABASE_ADMIN_PASSWORD: aDAzQ0pCY3NSWEZ2ZUIzS1I=
      SEQUOIADB_DDS_DATABASE_ADMIN_USER: ZGF0YWJhc2VBZG1pbg==
    ```

    这里的实际用户名和密码是经过 base64 编码的。使用 `echo 'aDAzQ0pCY3NSWEZ2ZUIzS1I=' | base64 --decode` 命令可将其还原为原本的值。

2. 运行一个 SequoiaDB(DDS) 临时容器（退出后自动删除），并将其控制台输出连接到终端：

    ```Bash
    kubectl run -i --rm --tty dds-client --image=sequoiadb/sequoiadb-dds:latest --restart=Never -- bash -il
    ```

    执行此命令可能需要一些时间来部署相应的 Pod。

3. 通过在临时容器中执行 `mongosh` 命令连接到 SequoiaDB(DDS) 集群，根据 SequoiaDB(DDS) 是否为分片集群选择使用不同的连接 URI，连接 URI 中的 `databaseAdmin`为上一步输出的`SEQUOIADB_DDS_DATABASE_ADMIN_USER`，`databaseAdminPassword` 为 `SEQUOIADB_DDS_DATABASE_ADMIN_PASSWORD`，将其替换为你自己的值（如果你在部署时没有修改则这就是默认值）。`<namespace name>`替换为当前的 namespace

    * 分片集群

      ```Bash
      mongosh "mongodb://databaseAdmin:databaseAdminPassword@my-cluster-name-mongos.<namespace name>.svc.cluster.local/admin?ssl=false"
      ```

    * 非分片集群

      ```Bash
      mongosh "mongodb+srv://databaseAdmin:databaseAdminPassword@my-cluster-name-rs0.<namespace name>.svc.cluster.local/admin?replicaSet=rs0&ssl=false"
      ```