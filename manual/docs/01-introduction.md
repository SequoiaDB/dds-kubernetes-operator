# 产品概述

 SequoaiDB(DDS) Kubernetes operator 用于在 Kubernetes 上部署和管理 SequoaiDB(DDS) 。

 **说明：**后续文档将使用 operator 作为 SequoaiDB(DDS) Kubernetes operator 的简称

# 整体架构

 operator 扩展了  Kubernetes API (CRD)，实现了 SequoiaDBDDSServer 对象。每个 SequoiaDBDDSServer  对象对应一个  SequoaiDB(DDS) 集群。operator 通过 Kubernetes  API 监听与处理 SequoiaDBDDSServer 对象的创建/更改/删除等事件，将  SequoaiDB(DDS) 集群不断调整为用户想要的状态。

![架构图][operator]

 一个 DB pod 中一般只运行一个 SequoiaDB(DDS) 容器。如有备份恢复、监控需求的话，DB pod 还可额外运行备份恢复 Agent 与监控 Agent 容器。

![单pod图][pod]

 operator 支持管理 SequoiaDB(DDS) 副本集与分片集群。

- **副本集集群：**

  由一个主 server 和多备个 server 组成，应用程序通过 driver 访问服务器

![replaset图][replaset]

- **分片集群：**

  对于分片集群来说，每个分片都是一个副本集，而 router 作为应用程序的入口点

![shards图][shards]


[^_^]:本文使用的链接
[operator]:images/operator.png
[pod]:images/pod.png
[replaset]:images/replset.png
[shards]:images/shards.png
