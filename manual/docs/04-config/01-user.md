# 用户配置

 集群内的 SequoaiDB(DDS) 用户分为两类：

- ***普通用户***：非特权用户帐户，用于业务系统
- ***系统用户***：自动化部署、管理 SequoiaDB(DDS) 集群所需的帐户，例如 SequoiaDB(DDS) 集群运行状况检查

## 普通用户

部署 SequoiaDB(DDS) 集群时，默认不创建普通用户。用户可自行创建普通用户，创建命令示例如下：

```Bash
$ kubectl run -i --rm --tty percona-client --image=sequoiadb/sequoiadb-dds:latest --restart=Never -- bash -il

sdbadmin@dds-client:/$ mongo "mongodb+srv://userAdmin:userAdmin123456@my-cluster-name-rs0.dds.svc.cluster.local/admin?replicaSet=rs0&ssl=false"
rs0:PRIMARY> db.createUser({
    user: "myApp",
    pwd: "myAppPassword",
    roles: [
      { db: "myApp", role: "readWrite" }
    ],
    mechanisms: [
       "SCRAM-SHA-1"
    ]
})
```

检查新创建的普通用户：

```Bash
kubectl run -i --rm --tty dds-client --image=sequoiadb/sequoiadb-dds:latest --restart=Never -- bash -il

sdbadmin@dds-client:/$ mongo "mongodb+srv://myApp:myAppPassword@my-cluster-name-rs0.dds.svc.cluster.local/admin?replicaSet=rs0&ssl=false"

rs0:PRIMARY> use myApp
rs0:PRIMARY> db.test.insert({ x: 1 })
rs0:PRIMARY> db.test.findOne()
```

## 系统用户

 用于自动化部署、管理 SequoiaDB(DDS) 集群的这些系统用户存储在 Secrects 对象中，用户可以在部署  SequoiaDB(DDS) 集群前，自行创建该 Secrects 对象并在 `deploy/cr.yaml` 的 `spec.secrets.users` 中指定它，如果 Secrects 不存在，operator 默认会自动创建一个，其中的密码将是随机的，Secret 默认的名称为` <cluster-name>-secrets`

这些系统用户不应该被业务系统使用

| **用户作用** | **用户名 key**                     | **密码 key**                              |
| ------------ | ---------------------------------- | ----------------------------------------- |
| 备份/恢复    | SEQUOIADB_DDS_BACKUP_USER          | SEQUOIADB_DDS_BACKUP_PASSWORD             |
| 集群管理员   | SEQUOIADB_DDS_CLUSTER_ADMIN_USER   | SEQUOIADB_DDS_B_DDSCLUSTER_ADMIN_PASSWORD |
| 集群监控     | SEQUOIADB_DDS_CLUSTER_MONITOR_USER | SEQUOIADB_DDS_CLUSTER_MONITOR_PASSWORD    |
| 数据库管理员 | SEQUOIADB_DDS_DATABASE_ADMIN_USER  | SEQUOIADB_DDS_DATABASE_ADMIN_PASSWORD     |
| 用户管理     | SEQUOIADB_DDS_USER_ADMIN_USER      | SEQUOIADB_DDS_USER_ADMIN_PASSWORD         |

如果您更改 `SEQUOIADB_DDS_CLUSTER_MONITOR` 用户，集群将 Pod 将进入重启周期

## Secrets 内容

用户自定义 Secrets 对象时，应符合如下格式：

```YAML
apiVersion: v1
kind: Secret
metadata:
  name: my-cluster-name-secrets  # 可自定义
type: Opaque
stringData:
  SEQUOIADB_DDS_BACKUP_USER: backup
  SEQUOIADB_DDS_BACKUP_PASSWORD: backup123456
  SEQUOIADB_DDS_DATABASE_ADMIN_USER: databaseAdmin
  SEQUOIADB_DDS_DATABASE_ADMIN_PASSWORD: databaseAdmin123456
  SEQUOIADB_DDS_CLUSTER_ADMIN_USER: clusterAdmin
  SEQUOIADB_DDS_CLUSTER_ADMIN_PASSWORD: clusterAdmin123456
  SEQUOIADB_DDS_CLUSTER_MONITOR_USER: clusterMonitor
  SEQUOIADB_DDS_CLUSTER_MONITOR_PASSWORD: clusterMonitor123456
  SEQUOIADB_DDS_USER_ADMIN_USER: userAdmin
  SEQUOIADB_DDS_USER_ADMIN_PASSWORD: userAdmin123456
```

上述默认密码供开发测试使用，生产环境应采用自定义的密码

 更新 secrets 中的密码，以 `SEQUOIADB_DDS_DATABASE_ADMIN_PASSWORD `为例：

```Bash
kubectl patch secret/my-cluster-name-secrets -p '{"data":{"SEQUOIADB_DDS_DATABASE_ADMIN_PASSWORD": "'$(echo -n <new_password> | base64 --wrap=0)'"}}'
```

基于 `<cluster-name>-secrets` 这个 secret，operator 还会创建一个名为 `internal-<cluster-name>-users` 的 secrets，该 secrets 仅给 operator 自身使用，用户不应手动修改其中的用户、密码。当用户更新 `<cluster-name>-users` 时，operator 会自动将修改传播至 `internal-<cluster-name>-users`

## 密码轮换

 当用户的 secrets 发生变化时，operator 会自动创建相关事务来更改密码（延迟可能长达几秒钟）。

请修改 secrets 内部的用户、密码，而不是修改 cr.yaml 中的 `secrets.users`

## 模板

 供开发、测试使用的模板 secrets 文件：`deploy/secrets.yaml`

## 内部身份验证密钥（可选）

- ***默认 secerts 名称****：*`<cluster-name>-dds-key`
- ***cr.yaml 中的字段****：* `spec.secrets.key`

 默认情况下，operator 将为 SequoiaDB(DDS) 内部身份验证创建一个随机的 1024 字节密钥。如果想使用自定义的密钥，请在部署前，自行创建密钥与 `<cluster-name>-dds-key`
