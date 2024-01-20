# 自定义资源选项

cr.yaml 文件的配置介绍

## metadata 部分

- `name` : SequoiaDB(DDS) 集群名称，默认为 `my-cluster-name`。格式：应仅包含[URL 兼容的字符](https://datatracker.ietf.org/doc/html/rfc3986#section-2.3)，不超过 22 个字符，以字母字符开头，以字母数字字符结尾
- `finalizers`：终结器，定义集群发生删除事情时的行为。取值如下：
    - `delete-dds-pods-in-order`：当集群发生删除事件时按正确顺序删除 Pod，默认开启
    - `delete-dds-pvc`：在集群删除事件后删除适当的 pvc，默认关闭

## spec 部分

|   |   |   |   |
|---|---|---|---|
|**Key**|**值类型**|**默认**|**描述**|
|platform|string|kubernetes|平台类型，取值：kubernetes 或 openshift|
|pause|boolean|false|是否暂停集群，取值：<br><br>- true：正常停止集群<br>    <br>- false：正常启动集群|
|crVersion|string|0.1.0|自定义资源（CRD）版本|
|image|string|sequoiadb/sequoiadb-dds-:latest|要部署的 SequoiaDB(DDS) 镜像|
|imagePullPolicy|string|Always|[镜像更新策略](https://kubernetes.io/docs/concepts/containers/images/#updating-images)|
|tls.certValidityDuration|string|2160h|证书管理器的外部证书的有效期（默认为 90 天）。该值仅在集群创建时使用。无法对现有集群进行更改|
|imagePullSecrets.name|string|private-registry-credentials|用于从私有仓库拉取容器镜像的 secret，参考 [kubernetes ImagePullSecret](https://kubernetes.io/docs/concepts/configuration/secret/#using-imagepullsecrets)|
|initImage|string|sequoiadb/sequoiadb-dds-kubernetes-operator:latest|用于初始安装的 operator 替代映像|
|initContainerSecurityContext|subdoc|{}|initImage 的容器的 [Kubernetes 安全上下文](https://kubernetes.io/docs/tasks/configure-pod-container/security-context/)|
|ClusterServiceDNSSuffix|string|svc.cluster.local|集群的服务名称后缀（非标准）|
|clusterServiceDNSMode|string|Internal|取值如下：<br><br>- internal：即使 replset 公开，本地完全限定域名也将在 replset 配置中使用。为默认值<br>    <br>- external:公开的 SequoiaDB(DDS) 实例将使用 ClusterIP 地址<br>    <br>- ServiceMesh：为 exposed service 使用|
|allowUnsafeConfigurations|boolean|false|防止用户使用不安全的参数配置集群，比如这些配置场景：<br><br>- 使用少于 3 个副本集实例启动集群<br>    <br>- 使用偶数个副本集实例且没有额外的 arbiter<br>    <br>- 没有 TLS/SSL 证书，<br>    <br>- 运行少于 3 个配置服务器的分片集群Pod<br>    <br>- 少于 2 个 mongos Pod<br>    <br><br>如果false，operator 会自动将不安全参数更改为安全默认值。切换为 true 后，将不能修改回 false（operator 会忽略这种修改）|
|ignoreAnnotations|subdoc||operator 需要忽略的注释列表|
|ignoreLabels|subdoc|rack|operator 需要忽略的标签列表|
|secrets|subdoc||部署 dds 所需的 secret|
|replsets|subdoc||SequoiaDB(DDS) 副本集配置|
|sharding|subdoc||SequoiaDB(DDS) 分片配置|

## Secrets 部分

|   |   |
|---|---|
|**Key**|secrets.key|
|**类型**|string|
|**示例**|my-cluster-name-dds-key|
|**描述**|存储 SequoiaDB(DDS) 内部的身份验证 key 的 secret。如果不存在，operator 会自行创建|
|||
|**Key**|secrets.users|
|**类型**|string|
|**示例**|my-cluster-name-dds-users|
|**描述**|存储 operator 所需的用户凭证信息的 secret。如果不存在，operator 会自行创建|
|||
|**Key**|secrets.ssl|
|**类型**|string|
|**示例**|my-custom-ssl|
|**描述**|存储用于外部通信的 TLS 证书信息的 secret|
|||
|**Key**|secrets.sslInternal|
|**类型**|string|
|**示例**|my-custom-ssl-internal|
|**描述**|存储用于外部通信的 TLS 证书信息的 secret|
|||
|**Key**|secrets.encryptionKey|
|**类型**|string|
|**示例**|my-cluster-name-dds-encryption-key|
|**描述**|存储用于静态数据加密密钥的 secret|

## Replsets **部分**

|   |   |
|---|---|
|**Key**|replsets.name|
|**类型**|string|
|**示例**|`rs 0`|
|**描述**|复制集名称|
|||
|**Key**|replsets.size|
|**类型**|int|
|**示例**|3|
|**描述**|SequoiaDB(DDS) 复制集的大小，对于高可用性，必须大于等于 3|
|||
|**Key**|replsets.terminationGracePeriodSeconds|
|**类型**|int|
|**示例**|300|
|**描述**|Kubernetes 等待清理复制集 Pods 终止的秒数|
|||
|**Key**|replsets.topologySpreadConstraints.labelSelector.matchLabels|
|**类型**|label|
|**示例**|`app.kubernetes.io/name: sequoiadb-dds`|
|**描述**|[Kubernetes Pod 拓扑分布约束](https://kubernetes.io/zh-cn/docs/concepts/scheduling-eviction/topology-spread-constraints/)的标签选择器|
|||
|**Key**|replsets.topologySpreadConstraints.maxSkew|
|**类型**|int|
|**示例**|1|
|**描述**|在 [Kubernetes Pod 拓扑扩展约束](https://kubernetes.io/zh-cn/docs/concepts/scheduling-eviction/topology-spread-constraints/)下 Pod 分布不均的程度|
|||
|**Key**|replsets.topologySpreadConstraints.topologyKey|
|**类型**|string|
|**示例**|`kubernetes.io/hostname`|
|**描述**|[Kubernetes Pod 拓扑扩展约束](https://kubernetes.io/zh-cn/docs/concepts/scheduling-eviction/topology-spread-constraints/)的节点标签|
|||
|**Key**|replsets.topologySpreadConstraints.whenUnsatisfiable|
|**类型**|string|
|**示例**|`DoNotSchedule`|
|**描述**|如果 Pod 不符合 [Kubernetes Pod 拓扑扩展约束](https://kubernetes.io/zh-cn/docs/concepts/scheduling-eviction/topology-spread-constraints/)，该如何处理|
|||
|**Key**|replsets.configuration|
|**类型**|string|
|**示例**|```YAML<br>\|<br>net:<br>  tls:<br>    mode: preferTLS<br>operationProfiling:<br>  mode: slowOp<br>systemLog:<br>  verbosity: 1<br>storage:<br>  engine: wiredTiger<br>  wiredTiger:<br>    engineConfig:<br>      directoryForIndexes: false<br>      journalCompressor: snappy<br>    collectionConfig:<br>      blockCompressor: snappy<br>    indexConfig:<br>      prefixCompression: true<br>```|
|**描述**|mongod 的自定义配置选项|
|||
|**Key**|replsets.affinity.antiAffinityTopologyKey|
|**类型**|string|
|**示例**|`kubernetes.io/hostname`|
|**描述**|复制集的 [Kubernetes topologyKey](https://kubernetes.io/zh-cn/docs/concepts/scheduling-eviction/assign-pod-node/) 节点亲和性约束|
|||
|**Key**|replsets.affinity.advanced|
|**类型**|subdoc|
|**示例**||
|**描述**|在 pod 需要复杂调整的情况下，高级选项会关闭 `topologykey` 效果。此设置允许使用任何复杂程度的标准 Kubernetes 亲缘约束|
|||
|**Key**|replsets.tolerations.key|
|**类型**|string|
|**示例**|`node.alpha.kubernetes.io/unreachable`|
|**描述**|复制集节点的 [Kubernetes Pod 容忍度](https://kubernetes.io/zh-cn/docs/concepts/scheduling-eviction/taint-and-toleration/#concepts)的 key|
|||
|**Key**|replsets.tolerations.operator|
|**类型**|string|
|**示例**|`Exists`|
|**描述**|复制集节点的 [Kubernetes Pod 容忍度](https://kubernetes.io/zh-cn/docs/concepts/scheduling-eviction/taint-and-toleration/#concepts)的 operator|
|||
|**Key**|replsets.tolerations.effect|
|**类型**|string|
|**示例**|`NoExecute`|
|**描述**|复制集节点的 [Kubernetes Pod 容忍度](https://kubernetes.io/zh-cn/docs/concepts/scheduling-eviction/taint-and-toleration/#concepts)的 effect|
|||
|**Key**|replsets.tolerations.tolerationSeconds|
|**类型**|int|
|**示例**|`6000`|
|**描述**|复制集节点的 [Kubernetes Pod 容忍度](https://kubernetes.io/zh-cn/docs/concepts/scheduling-eviction/taint-and-toleration/#concepts)的 tolerationSeconds|
|||
|**Key**|replsets.priorityClassName|
|**类型**|string|
|**示例**|`high priority`|
|**描述**|复制集节点的 [Kuberentes Pod PriorityClass](https://kubernetes.io/docs/concepts/scheduling-eviction/pod-priority-preemption/#priorityclass)|
|||
|**Key**|replsets.annotations|
|**类型**|string|
|**示例**|`iam.amazonaws.com/role: role-arn`|
|**描述**|复制集节点的 Kubernetes 注解(annotations)元数据|
|||
|**Key**|replsets.labels|
|**类型**|label|
|**示例**|`rack: rack-22`|
|**描述**|复制集节点的 [Kubernetes 亲缘性](https://kubernetes.io/docs/concepts/scheduling-eviction/assign-pod-node/)标签(label)|
|||
|**Key**|replsets.nodeSelector|
|**类型**|label|
|**示例**|`disktype: ssd`|
|**描述**|复制集节点的 [Kubernetes 节点选择器](https://kubernetes.io/docs/concepts/configuration/assign-pod-node/#nodeselector)亲和性约束|
|||
|**Key**|replsets.storage.engine|
|**类型**|string|
|**示例**|`wiredTiger`|
|**描述**|为复制集集节点设置存储引擎选项|
|||
|**Key**|replsets.storage.wiredTiger.engineConfig.cacheSizeRatio|
|**类型**|float|
|**示例**|`0.5`|
|**描述**|用于计算复制集节点的 storage.wiredTiger.engineConfig.cacheSizeGB 选项的比率|
|||
|**Key**|replsets.storage.wiredTiger.engineConfig.directoryForIndexes|
|**类型**|bool|
|**示例**|`false`|
|**描述**|为复制集节点设置 storage.wiredTiger.engineConfig.directoryForIndexes 选项|
|||
|**Key**|replsets.storage.wiredTiger.engineConfig.journalCompressor|
|**类型**|string|
|**示例**|`snappy`|
|**描述**|为复制集节点设置 storage.wiredTiger.engineConfig.journalCompressor 选项|
|||
|**Key**|replsets.storage.wiredTiger.collectionConfig.blockCompressor|
|**类型**|string|
|**示例**|`snappy`|
|**描述**|为复制集节点设置 storage.wiredTiger.collectionConfig.blockCompressor 选项|
|||
|**Key**|replsets.storage.wiredTiger.indexConfig.prefixCompression|
|**类型**|bool|
|**示例**|`true`|
|**描述**|为复制集节点设置 storage.wiredTiger.indexConfig.prefixCompression 选项|
|||
|**Key**|replsets.storage.inMemory.engineConfig.inMemorySizeRatio|
|**类型**|float|
|**示例**|`0.9`|
|**描述**|用于计算复制集节点的 storage.engine.inMemory.inMemorySizeGb 选项的比率|
|||
|**Key**|replsets.livenessProbe.failureThreshold|
|**类型**|int|
|**示例**|`4`|
|**描述**|在放弃前连续尝试[有效性探针](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/#configure-probes)失败的次数|
|||
|**Key**|replsets.livenessProbe.initialDelaySeconds|
|**类型**|int|
|**示例**|`60`|
|**描述**|容器启动后等待的秒数，然后再启动[有效性探针](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/#configure-probes)。|
|||
|**Key**|replsets.livenessProbe.periodSeconds|
|**类型**|int|
|**示例**|`30`|
|**描述**|每隔多长时间执行一次[有效性探针](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/#configure-probes)（以秒为单位）|
|||
|**Key**|replsets.livenessProbe.timeoutSeconds|
|**类型**|int|
|**示例**|`10`|
|**描述**|[有效性探针](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/#configure-probes)超时的秒数|
|||
|**Key**|replsets.livenessProbe.startupDelaySeconds|
|**类型**|int|
|**示例**|`7200`|
|**描述**|如果 SequoiaDB(DDS) 实例尚未完成完全启动，则[有效性探针](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/#configure-probes)失败的时间|
|||
|**Key**|replsets.readinessProbe.failureThreshold|
|**类型**|int|
|**示例**|`8`|
|**描述**|在放弃前连续尝试[就绪探针](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/#configure-probes)失败的次数|
|||
|**Key**|replsets.readinessProbe.initialDelaySeconds|
|**类型**|int|
|**示例**|`10`|
|**描述**|容器启动后等待的秒数，然后再启动[就绪探针](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/#configure-probes)|
|||
|**Key**|replsets.readinessProbe.periodSeconds|
|**类型**|int|
|**示例**|`3`|
|**描述**|每隔多长时间执行一次[就绪探针](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/#configure-probes)（以秒为单位）|
|||
|**Key**|replsets.readinessProbe.successThreshold|
|**类型**|int|
|**示例**|`1`|
|**描述**|[就绪探针](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/#configure-probes)失败后至少要连续成功多少次才能被视为成功|
|||
|**Key**|replsets.readinessProbe.timeoutSeconds|
|**类型**|int|
|**示例**|`2`|
|**描述**|[就绪探针](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/#configure-probes)超时的秒数|
|||
|**Key**|replsets.runtimeClassName|
|**类型**|string|
|**示例**|`image-rc`|
|**描述**|复制集Pod 的 Kubernetes [运行时类](https://kubernetes.io/zh-cn/docs/concepts/containers/runtime-class/)名称|
|||
|**Key**|replsets.sidecars.image|
|**类型**|string|
|**示例**|`busybox`|
|**描述**|复制集Pod 的自定义 sidecar 容器镜像|
|||
|**Key**|replsets.sidecars.command|
|**类型**|array|
|**示例**|`["/bin/sh"]`|
|**描述**|复制集 Pod 的自定义 sidecar 容器命令|
|||
|**Key**|replsets.sidecars.args|
|**类型**|array|
|**示例**|`["-c", "while true; do echo echo $(date -u) 'test' >> /dev/null; sleep 5;done"]`|
|**描述**|复制集 Pod 自定义 sidecar 容器的命令参数|
|||
|**Key**|replsets.sidecars.name|
|**类型**|string|
|**示例**|`rs-sidecar-1`|
|**描述**|复制集 Pod 的自定义 sidecar 容器名称|
|||
|**Key**|replsets.sidecars.volumeMounts.mountPath|
|**类型**|string|
|**示例**|`/volume1`|
|**描述**|复制集 Pod 的自定义 sidecar 容器卷的映射路径|
|||
|**Key**|replsets.sidecars.volumeMounts.name|
|**类型**|string|
|**示例**|`sidecar-volume-claim`|
|**描述**|复制集 Pod 的自定义 sidecar 容器卷名称|
|||
|**Key**|replsets.sidecarVolumes.name|
|**类型**|string|
|**示例**|`sidecar-config`|
|**描述**|复制集 Pod 的自定义 sidecar 容器卷名称|
|||
|**Key**|replsets.sidecarVolumes.configMap.name|
|**类型**|string|
|**示例**|`myconfigmap`|
|**描述**|用于复制集 Pod 的自定义 sidecar 容器卷的 ConfigMap 名称|
|||
|**Key**|replsets.sidecarVolumes.secret.secretName|
|**类型**|string|
|**示例**|`sidecar-secret`|
|**描述**|用于复制集 Pod 的自定义 sidecar 容器卷的 secret 名称|
|||
|**Key**|replsets.sidecarPVCs|
|**类型**|subdoc|
|**示例**||
|**描述**|用于复制集 Pod 的自定义 sidecar 容器卷的持久卷|
|||
|**Key**|replsets.podDisruptionBudget.maxUnavailable|
|**类型**|int|
|**示例**|`1`|
|**描述**|[Kubernetes Pod 分配预算](https://kubernetes.io/zh-cn/docs/concepts/workloads/pods/disruptions/)限制，指定可用 Pod 的最大值|
|||
|**Key**|replsets.podDisruptionBudget.minAvailable|
|**类型**|int|
|**示例**|`1`|
|**描述**|[Kubernetes Pod 分配预算](https://kubernetes.io/zh-cn/docs/concepts/workloads/pods/disruptions/)限制，指定可用 Pod 的最小值|
|||
|**Key**|replsets.splitHorizons.<replicaset-pod-name>.external|
|**类型**|string|
|**示例**|`rs0-0.mycluster.xyz`|
|**描述**|暴露群集的复制集 Pod 的 split-horizon 外部 URI|
|||
|**Key**|replsets.splitHorizons.<replicaset-pod-name>.external-2|
|**类型**|string|
|**示例**|`rs0-0.mycluster2.xyz`|
|**描述**|暴露群集的复制集 Pod 的 split-horizon 外部 URI|
|||
|**Key**|replsets.expose.enabled|
|**类型**|boolean|
|**示例**|`false`|
|**描述**|启用或禁用使用专用 IP 地址公开 SequoiaDB(DDS) 复制集节点|
|||
|**Key**|replsets.expose.exposeType|
|**类型**|string|
|**示例**|`ClusterIP`|
|**描述**|要公开的 IP 地址类型|
|||
|**Key**|replsets.expose.loadBalancerSourceRanges|
|**类型**|string|
|**示例**|`10.0.0.0/8`|
|**描述**|负载均衡器可以访问的 client IP 地址范围（如果未设置，则没有限制）|
|||
|**Key**|replsets.expose.serviceAnnotations|
|**类型**|string|
|**示例**|`service.beta.kubernetes.io/aws-load-balancer-backend-protocol: http`|
|**描述**|mongod 守护进程的 Kubernetes 注释元数据|
|||
|**Key**|replsets.expose.serviceLabels|
|**类型**|string|
|**示例**|`rack: rack-22`|
|**描述**|SequoiaDB(DDS) 复制集服务的 Kubernetes 标签|
|||
|**Key**|replsets.nonvoting.enabled|
|**类型**|boolean|
|**示例**|`false`|
|**描述**|启用或禁用在群集中创建复制集无表决权实例|
|||
|**Key**|replsets.nonvoting.size|
|**类型**|int|
|**示例**|`1`|
|**描述**|群集中无表决权的复制集实例数量|
|||
|**Key**|replsets.nonvoting.afinity.antiAffinityTopologyKey|
|**类型**|string|
|**示例**|`kubernetes.io/hostname`|
|**描述**|无表决权节点的 [Kubernetes topologykey](https://kubernetes.io/zh-cn/docs/concepts/scheduling-eviction/assign-pod-node/#affinity-and-anti-affinity) 节点亲和性约束|
|||
|**Key**|replsets.nonvoting.affinity.advanced|
|**类型**|subdoc|
|**示例**||
|**描述**|在 pod 需要复杂调整的情况下，高级选项会关闭 topologykey 效果。此设置允许使用任何复杂程度的标准 Kubernetes 亲和性约束|
|||
|**Key**|replsets.nonvoting.tolerations.key|
|**类型**|string|
|**示例**|`node.alpha.kubernetes.io/unreachable`|
|**描述**|无表决权节点的 [Kubernetes Pod 容忍度](https://kubernetes.io/zh-cn/docs/concepts/scheduling-eviction/taint-and-toleration/)的 key|
|||
|**Key**|replsets.nonvoting.tolerations.operator|
|**类型**|string|
|**示例**|`Exists`|
|**描述**|无表决权节点的 [Kubernetes Pod 容忍度](https://kubernetes.io/zh-cn/docs/concepts/scheduling-eviction/taint-and-toleration/)的 operator|
|||
|**Key**|replsets.nonvoting.tolerations.effect|
|**类型**|string|
|**示例**|`NoExecute`|
|**描述**|无表决权节点的 [Kubernetes Pod 容忍度](https://kubernetes.io/zh-cn/docs/concepts/scheduling-eviction/taint-and-toleration/)的 effect|
|||
|**Key**|replsets.nonvoting.tolerations.tolerationSeconds|
|**类型**|int|
|**示例**|`6000`|
|**描述**|无表决权节点的 [Kubernetes Pod 容忍度](https://kubernetes.io/zh-cn/docs/concepts/scheduling-eviction/taint-and-toleration/)的 tolerationSeconds|
|||
|**Key**|replsets.nonvoting.priorityClassName|
|**类型**|string|
|**示例**|`high priority`|
|**描述**|无表决权节点的 Kuberentes Pod 的优先级类名称|
|||
|**Key**|replsets.nonvoting.annotations|
|**类型**|string|
|**示例**|`iam.amazonaws.com/role:` `role-arn`|
|**描述**|无表决权节点的 Kubernetes 注释元数据|
|||
|**Key**|replsets.nonvoting.labels|
|**类型**|label|
|**示例**|`rack: rack-22`|
|**描述**|无表决权节点的 Kubernetes 标签|
|||
|**Key**|replsets.nonvoting.nodeSelector|
|**类型**|label|
|**示例**|`disktype: ssd`|
|**描述**|针对无表决权节点的 [Kubernetes nodeSelector](https://kubernetes.io/zh-cn/docs/concepts/scheduling-eviction/assign-pod-node/#nodeselector) 亲和性约束|
|||
|**Key**|replsets.nonvoting.podDisruptionBudget.maxUnavailable|
|**类型**|int|
|**示例**|`1`|
|**描述**|[Kubernetes Pod 分配预算](https://kubernetes.io/zh-cn/docs/concepts/workloads/pods/disruptions/)限制，指定无表决权节点中不可用 Pod 的最大值|
|||
|**Key**|replsets.nonvoting.podDisruptionBudget.minAvailable|
|**类型**|int|
|**示例**|`1`|
|**描述**|[Kubernetes Pod 分配预算](https://kubernetes.io/zh-cn/docs/concepts/workloads/pods/disruptions/)限制，指定无表决权节点中可用 Pod 的最小值|
|||
|**Key**|replsets.nonvoting.resources.limits.cpu|
|**类型**|string|
|**示例**|`300m`|
|**描述**|对 SequoiaDB(DDS) 容器的 [Kubernetes CPU 限制](https://kubernetes.io/zh-cn/docs/concepts/configuration/manage-resources-containers/#resource-requests-and-limits-of-pod-and-container)|
|||
|**Key**|replsets.nonvoting.resources.limits.memory|
|**类型**|string|
|**示例**|`0.5G`|
|**描述**|对 SequoiaDB(DDS) 容器的 [Kubernetes 内存限制](https://kubernetes.io/zh-cn/docs/concepts/configuration/manage-resources-containers/#resource-requests-and-limits-of-pod-and-container)|
|||
|**Key**|replsets.nonvoting.resources.requests.cpu|
|**类型**|string|
|**示例**|`300m`|
|**描述**|对 SequoiaDB(DDS) 容器的 [Kubernetes cpu 资源请求](https://kubernetes.io/zh-cn/docs/concepts/configuration/manage-resources-containers/#resource-requests-and-limits-of-pod-and-container)|
|||
|**Key**|replsets.nonvoting.resources.requests.memory|
|**类型**|string|
|**示例**|`0.5G`|
|**描述**|对 SequoiaDB(DDS) 容器的 [Kubernetes 内存资源请求](https://kubernetes.io/zh-cn/docs/concepts/configuration/manage-resources-containers/#resource-requests-and-limits-of-pod-and-container)|
|||
|**Key**|replsets.nonvoting.volumeSpec.emptyDir|
|**类型**|string|
|**示例**|`{}`|
|**描述**|[Kubernetes emptyDir 卷](https://kubernetes.io/zh-cn/docs/concepts/storage/volumes/#emptydir)，即将在节点上创建并可供 SequoiaDB(DDS) Pod 容器访问的目录|
|||
|**Key**|replsets.nonvoting.volumeSpec.hostPath.path|
|**类型**|string|
|**示例**|`/data`|
|**描述**|[Kubernetes hostPath 卷](https://kubernetes.io/zh-cn/docs/concepts/storage/volumes/#hostpath)，即 SequoiaDB(DDS) Pod 容器可访问的节点文件或目录|
|||
|**Key**|replsets.nonvoting.volumeSpec.hostPath.type|
|**类型**|string|
|**示例**|`Directory`|
|**描述**|[Kubernetes hostPath 卷](https://kubernetes.io/zh-cn/docs/concepts/storage/volumes/#hostpath)类型|
|||
|**Key**|replsets.nonvoting.volumeSpec.persistentVolumeClaim.annotations|
|**类型**|string|
|**示例**|`service.beta.kubernetes.io/aws-load-balancer-backend-protocol: http`|
|**描述**|[持久卷申领](https://kubernetes.io/zh-cn/docs/concepts/storage/persistent-volumes/#persistentvolumeclaims)(pvc)的 [Kubernetes 注释](https://kubernetes.io/zh-cn/docs/concepts/overview/working-with-objects/annotations/)元数据|
|||
|**Key**|replsets.nonvoting.volumeSpec.persistentVolumeClaim.labels|
|**类型**|string|
|**示例**|`rack: rack-22`|
|**描述**|[持久卷申领](https://kubernetes.io/zh-cn/docs/concepts/storage/persistent-volumes/#persistentvolumeclaims)(pvc)的 [Kubernetes 标签](https://kubernetes.io/zh-cn/docs/concepts/overview/working-with-objects/labels/)元数据|
|||
|**Key**|replsets.nonvoting.volumeSpec.persistentVolumeClaim.storageClassName|
|**类型**|string|
|**示例**|`standard`|
|**描述**|用于无表决权节点的 SequoiaDB(DDS) 容器持久卷索赔的 Kubernetes 存储类。尽可能使用带有 XFS 作为默认文件系统的存储类以提高数据库性能|
|||
|**Key**|replsets.nonvoting.volumeSpec.persistentVolumeClaim.accessModes|
|**类型**|array|
|**示例**|`[ "ReadWriteOnce" ]`|
|**描述**|无表决权节点的 SequoiaDB(DDS) 容器的 [Kubernetes 持久卷](https://kubernetes.io/zh-cn/docs/concepts/storage/persistent-volumes/#persistent-volumes)(pv)访问模式|
|||
|**Key**|replsets.nonvoting.volumeSpec.persistentVolumeClaim.resources.requests.storage|
|**类型**|string|
|**示例**|`3Gi`|
|**描述**|无表决权节点的 SequoiaDB(DDS) 容器的 [Kubernetes 持久卷](https://kubernetes.io/zh-cn/docs/concepts/storage/persistent-volumes/#persistent-volumes)(pv)大小|
|||
|**Key**|replsets.arbiter.enabled|
|**类型**|boolean|
|**示例**|`false`|
|**描述**|启用或禁用在群集中创建复制集仲裁器节点|
|||
|**Key**|replsets.arbiter.size|
|**类型**|int|
|**示例**|`1`|
|**描述**|群集中复制集仲裁器实例的数量|
|||
|**Key**|replsets.arbiter.afinity.antiAffinityTopologyKey|
|**类型**|string|
|**示例**|`kubernetes.io/hostname`|
|**描述**|仲裁器的 [Kubernetes topologyKey](https://kubernetes.io/zh-cn/docs/concepts/scheduling-eviction/assign-pod-node/#inter-pod-affinity-and-anti-affinity) 节点亲和性约束|
|||
|**Key**|replsets.arbiter.affinity.advanced|
|**类型**|subdoc|
|**示例**||
|**描述**|在 pod 需要复杂调整的情况下，高级选项会关闭`topologykey`效果。此设置允许使用任何复杂程度的标准 Kubernetes 和性约束|
|||
|**Key**|replsets.arbiter.tolerations.key|
|**类型**|string|
|**示例**|`node.alpha.kubernetes.io/unreachable`|
|**描述**|仲裁节点的 [Kubernetes Pod 容忍度](https://kubernetes.io/zh-cn/docs/concepts/scheduling-eviction/taint-and-toleration/#concepts)的 key|
|||
|**Key**|replsets.arbiter.tolerations.operator|
|**类型**|string|
|**示例**|`Exists`|
|**描述**|仲裁节点的 [Kubernetes Pod 容忍度](https://kubernetes.io/zh-cn/docs/concepts/scheduling-eviction/taint-and-toleration/#concepts)的 operator|
|||
|**Key**|replsets.arbiter.tolerations.effect|
|**类型**|string|
|**示例**|`NoExecute`|
|**描述**|仲裁节点的 [Kubernetes Pod 容忍度](https://kubernetes.io/zh-cn/docs/concepts/scheduling-eviction/taint-and-toleration/#concepts)的 effect|
|||
|**Key**|replsets.arbiter.tolerations.tolerationSeconds|
|**类型**|int|
|**示例**|`6000`|
|**描述**|仲裁节点的 [Kubernetes Pod 容忍度](https://kubernetes.io/zh-cn/docs/concepts/scheduling-eviction/taint-and-toleration/#concepts)的 tolerationSeconds|
|||
|**Key**|replsets.arbiter.priorityClassName|
|**类型**|string|
|**示例**|`high priority`|
|**描述**|仲裁节点的 [Kubernetes Pod 容忍度](https://kubernetes.io/zh-cn/docs/concepts/scheduling-eviction/taint-and-toleration/#concepts)的优先级类名称|
|||
|**Key**|replsets.arbiter.annotations|
|**类型**|string|
|**示例**|`iam.amazonaws.com/role:` `role-arn`|
|**描述**|仲裁节点的 [Kubernetes 注释](https://kubernetes.io/zh-cn/docs/concepts/overview/working-with-objects/annotations/)元数据|
|||
|**Key**|[replsets.arbiter.labels](https://docs.percona.com/percona-operator-for-mongodb/operator.html#replsets-arbiter-labels)|
|**类型**|label|
|**示例**|`rack: rack-22`|
|**描述**|仲裁节点的 [Kubernetes 标签](https://kubernetes.io/zh-cn/docs/concepts/overview/working-with-objects/labels/)元数据|
|||
|**Key**|replsets.arbiter.nodeSelector|
|**类型**|label|
|**示例**|`disktype: ssd`|
|**描述**|针对仲裁节点的 [Kubernetes nodeSelector](https://kubernetes.io/zh-cn/docs/concepts/scheduling-eviction/assign-pod-node/#nodeselector) 亲和性约束|
|||
|**Key**|[replsets.resources.limits.cpu](https://docs.percona.com/percona-operator-for-mongodb/operator.html#replsets-resources-limits-cpu)|
|**类型**|string|
|**示例**|`300m`|
|**描述**|对 SequoiaDB(DDS) 容器的 [Kubernetes CPU 限制](https://kubernetes.io/zh-cn/docs/concepts/configuration/manage-resources-containers/#resource-requests-and-limits-of-pod-and-container)|
|||
|**Key**|replsets.resources.limits.memory|
|**类型**|string|
|**示例**|`0.5G`|
|**描述**|对 SequoiaDB(DDS) 容器的 [Kubernetes 内存限制](https://kubernetes.io/zh-cn/docs/concepts/configuration/manage-resources-containers/#resource-requests-and-limits-of-pod-and-container)|
|||
|**Key**|replsets.resources.requests.cpu|
|**类型**|string|
|**示例**|`300m`|
|**描述**|对 SequoiaDB(DDS) 容器的 [Kubernetes cpu 资源请求](https://kubernetes.io/zh-cn/docs/concepts/configuration/manage-resources-containers/#resource-requests-and-limits-of-pod-and-container)|
|||
|**Key**|replsets.resources.requests.memory|
|**类型**|string|
|**示例**|`0.5G`|
|**描述**|对 SequoiaDB(DDS) 容器的 [Kubernetes 内存资源请求](https://kubernetes.io/zh-cn/docs/concepts/configuration/manage-resources-containers/#resource-requests-and-limits-of-pod-and-container)|
|||
|**Key**|replsets.volumeSpec.emptyDir|
|**类型**|string|
|**示例**|`{}`|
|**描述**|[Kubernetes emptyDir 卷](https://kubernetes.io/zh-cn/docs/concepts/storage/volumes/#emptydir)，即将在节点上创建并可供 SequoiaDB(DDS) Pod 容器访问的目录|
|||
|**Key**|replsets.volumeSpec.hostPath.path|
|**类型**|string|
|**示例**|`/data`|
|**描述**|[Kubernetes hostPath 卷](https://kubernetes.io/zh-cn/docs/concepts/storage/volumes/#hostpath)，即 SequoiaDB(DDS) Pod 容器可访问的节点文件或目录|
|||
|**Key**|replsets.volumeSpec.hostPath.type|
|**类型**|string|
|**示例**|`Directory`|
|**描述**|[Kubernetes hostPath 卷](https://kubernetes.io/zh-cn/docs/concepts/storage/volumes/#hostpath)类型|
|||
|**Key**|replsets.volumeSpec.persistentVolumeClaim.annotations|
|**类型**|string|
|**示例**|`service.beta.kubernetes.io/aws-load-balancer-backend-protocol: http`|
|**描述**|[持久卷申领](https://kubernetes.io/zh-cn/docs/concepts/storage/persistent-volumes/#persistentvolumeclaims)(pvc)的 [Kubernetes 注释](https://kubernetes.io/zh-cn/docs/concepts/overview/working-with-objects/annotations/)元数据|
|||
|**Key**|replsets.volumeSpec.persistentVolumeClaim.labels|
|**类型**|string|
|**示例**|`rack: rack-22`|
|**描述**|[持久卷申领](https://kubernetes.io/zh-cn/docs/concepts/storage/persistent-volumes/#persistentvolumeclaims)(pvc)的 [Kubernetes 标签](https://kubernetes.io/zh-cn/docs/concepts/overview/working-with-objects/labels/)元数据|
|||
|**Key**|replsets.volumeSpec.persistentVolumeClaim.storageClassName|
|**类型**|string|
|**示例**|`standard`|
|**描述**|与 SequoiaDB(DDS) 容器持久卷索赔一起使用的 Kubernetes 存储类。尽可能使用带有 XFS 作为默认文件系统的存储类以提高数据库性能|
|||
|**Key**|replsets.volumeSpec.persistentVolumeClaim.accessModes|
|**类型**|array|
|**示例**|`[ "ReadWriteOnce" ]`|
|**描述**|SequoiaDB(DDS) 容器的 [Kubernetes 持久卷](https://kubernetes.io/zh-cn/docs/concepts/storage/persistent-volumes/#persistent-volumes)(pv)访问模式|
|||
|**Key**|replsets.volumeSpec.persistentVolumeClaim.resources.requests.storage|
|**类型**|string|
|**示例**|`3Gi`|
|**描述**|SequoiaDB(DDS) 容器的 [Kubernetes 持久卷](https://kubernetes.io/zh-cn/docs/concepts/storage/persistent-volumes/#persistent-volumes)(pv)大小|
|||
|**Key**|replsets.hostAliases.ip|
|**类型**|string|
|**示例**|`"10.10.0.2"`|
|**描述**|用于复制集 Pod 的 [Kubernetes 主机别名](https://kubernetes.io/zh-cn/docs/tasks/network/customize-hosts-file-for-pods/)的 IP 地址|
|||
|**Key**|replsets.hostAliases.hostnames|
|**类型**|subdoc|
|**示例**||
|**描述**|用于复制集 Pod 的 [Kubernetes 主机别名](https://kubernetes.io/zh-cn/docs/tasks/network/customize-hosts-file-for-pods/)中的主机名|

## Sharding **部分**

|   |   |
|---|---|
|**Key**|sharding.enabled|
|**类型**|boolean|
|**示例**|true|
|**描述**|是否启用分配集群，true：启用；false：禁用|
|||
|**Key**|sharding.configsvrReplSet.size|
|**类型**|int|
|**示例**|3|
|**描述**|config server 的数量|
|||
|**Key**|sharding.configsvrReplSet.terminationGracePeriodSeconds|
|**类型**|int|
|**示例**|300|
|**描述**|Kubernetes 等待 config server pod 终止的秒数|
|||
|**Key**|sharding.configsvrReplSet.topologySpreadConstraints.labelSelector.matchLabels|
|**类型**|label|
|**示例**|app.kubernetes.io/name: sequoiadb-dds|
|**描述**|[Kubernetes Pod 拓扑分布约束](https://kubernetes.io/docs/concepts/scheduling-eviction/topology-spread-constraints/)的标签选择器|
|||
|**Key**|sharding.configsvrReplSet.topologySpreadConstraints.maxSkew|
|**类型**|int|
|**示例**|1|
|**描述**|[Kubernetes Pod 拓扑分布约束](https://kubernetes.io/docs/concepts/scheduling-eviction/topology-spread-constraints/)下 Pod 可能分布不均匀的程度|
|||
|**Key**|sharding.configsvrReplSet.topologySpreadConstraints.topologyKey|
|**类型**|string|
|**示例**|kubernetes.io/hostname|
|**描述**|[Kubernetes Pod 拓扑分布约束](https://kubernetes.io/docs/concepts/scheduling-eviction/topology-spread-constraints/)中节点标签的 key|
|||
|**Key**|sharding.configsvrReplSet.topologySpreadConstraints.whenUnsatisfiable|
|**类型**|string|
|**示例**|DoNotSchedule|
|**描述**|当 pod 不满足 [Kubernetes Pod 拓扑分布约束](https://kubernetes.io/docs/concepts/scheduling-eviction/topology-spread-constraints/)的处理行为|
|||
|**Key**|sharding.configsvrReplSet.configuration|
|**类型**|string|
|**示例**|\| operationProfiling: mode: slowOp systemLog: verbosity: 1|
|**描述**|config server 的自定义配置|
|||
|**Key**|sharding.configsvrReplSet.livenessProbe.failureThreshold|
|**类型**|int|
|**示例**|4|
|**描述**|在放弃容器前 [liveness 探针](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/#configure-probes)被允许检测失败的次数|
|||
|**Key**|[sharding.configsvrReplSet.livenessProbe.initialDelaySeconds](https://docs.percona.com/percona-operator-for-mongodb/operator.html#sharding-configsvrreplset-livenessprobe-initialdelayseconds)|
|**类型**|int|
|**示例**|60|
|**描述**|在容器启动后，启动 [liveness 探针](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/#configure-probes)前需要等待的秒数|
|||
|**Key**|sharding.configsvrReplSet.livenessProbe.periodSeconds|
|**类型**|int|
|**示例**|30|
|**描述**|[liveness 探针](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/#configure-probes)的执行周期，单位：秒|
|||
|**Key**|sharding.configsvrReplSet.livenessProbe.timeoutSeconds|
|**类型**|int|
|**示例**|10|
|**描述**|[liveness 探针](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/#configure-probes)探测时的超时时间，单位：秒|
|||
|**Key**|sharding.configsvrReplSet.livenessProbe.startupDelaySeconds|
|**类型**|int|
|**示例**|7200|
|**描述**|在 SequoiaDB(DDS) 尚未完全启动时，允许 [liveness 探针](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/#configure-probes)探测失败的总时长，单位：秒|
|||
|**Key**|sharding.configsvrReplSet.readinessProbe.failureThreshold|
|**类型**|int|
|**示例**|3|
|**描述**|在放弃容器之前， [readiness 探针](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/#configure-probes)被允许探测失败的次数|
|||
|**Key**|sharding.configsvrReplSet.readinessProbe.initialDelaySeconds|
|**类型**|int|
|**示例**|10|
|**描述**|在容器启动后，启动 [readiness 探针](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/#configure-probes)前需要等待的秒数|
|||
|**Key**|sharding.configsvrReplSet.readinessProbe.periodSeconds|
|**类型**|int|
|**示例**|3|
|**描述**|[readiness 探针](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/#configure-probes)的执行周期|
|||
|**Key**|sharding.configsvrReplSet.readinessProbe.successThreshold|
|**类型**|int|
|**示例**|1|
|**描述**|用于判定容器是否正常的最小探测成功次数|
|||
|**Key**|sharding.configsvrReplSet.readinessProbe.timeoutSeconds|
|**类型**|int|
|**示例**|2|
|**描述**|[readiness 探针](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/#configure-probes)探测的超时时间|
|||
|**Key**|sharding.configsvrReplSet.runtimeClassName|
|**类型**|string|
|**示例**|image-rc|
|**描述**|运行 Config Server Pod 的 [Kubernetes 运行时类](https://kubernetes.io/docs/concepts/containers/runtime-class/)的名称|
|||
|**Key**|sharding.configsvrReplSet.sidecars.image|
|**类型**|string|
|**示例**|busybox|
|**描述**|Config Server 的 sidecar 容器镜像|
|||
|**Key**|sharding.configsvrReplSet.sidecars.command|
|**类型**|array|
|**示例**|["/bin/sh"]|
|**描述**|Config Server 的 sidecar 容器镜像的执行命令|
|||
|**Key**|sharding.configsvrReplSet.sidecars.args|
|**类型**|array|
|**示例**|["-c", "while true; do echo echo $(date -u) 'test' >> /dev/null; sleep 5;done"]|
|**描述**|Config Server 的 sidecar 容器镜像的执行命令的参数|
|||
|**Key**|sharding.configsvrReplSet.sidecars.name|
|**类型**|string|
|**示例**|rs-sidecar-1|
|**描述**|Config Server 的 sidecar 容器镜像的名称|
|||
|**Key**|[sharding.configsvrReplSet.limits.cpu](https://docs.percona.com/percona-operator-for-mongodb/operator.html#sharding-configsvrreplset-limits-cpu)|
|**类型**|string|
|**示例**|300m|
|**描述**|Config Server 容器的[Kubernetes CPU 限制](https://kubernetes.io/docs/concepts/configuration/manage-compute-resources-container/#resource-requests-and-limits-of-pod-and-container)|
|||
|**Key**|sharding.configsvrReplSet.limits.memory|
|**类型**|string|
|**示例**|0.5G|
|**描述**|Config Server 容器的[Kubernetes 内存限制](https://kubernetes.io/docs/concepts/configuration/manage-compute-resources-container/#resource-requests-and-limits-of-pod-and-container)|
|||
|**Key**|sharding.configsvrReplSet.resources.requests.cpu|
|**类型**|string|
|**示例**|300m|
|**描述**|Config Server 容器对 [Kubernetes CPU 需求](https://kubernetes.io/docs/concepts/configuration/manage-compute-resources-container/#resource-requests-and-limits-of-pod-and-container)|
|||
|**Key**|sharding.configsvrReplSet.requests.memory|
|**类型**|string|
|**示例**|0.5G|
|**描述**|Config Server 容器对 [Kubernetes Memory 需求](https://kubernetes.io/docs/concepts/configuration/manage-compute-resources-container/#resource-requests-and-limits-of-pod-and-container)|
|||
|**Key**|sharding.configsvrReplSet.expose.enabled|
|**类型**|boolean|
|**示例**|false|
|**描述**|Config Server 是否对外公开访问|
|||
|**Key**|sharding.configsvrReplSet.expose.exposeType|
|**类型**|string|
|**示例**|ClusterIP|
|**描述**|Config Server 对外公开的类型|
|||
|**Key**|sharding.configsvrReplSet.expose.loadBalancerSourceRanges|
|**类型**|string|
|**示例**|10.0.0.0/8|
|**描述**|可访问 load balancer 的客户端 IP 地址范围（如果未设置，则没有限制）|
|||
|**Key**|sharding.configsvrReplSet.expose.serviceAnnotations|
|**类型**|string|
|**示例**|service.beta.kubernetes.io/aws-load-balancer-backend-protocol: http|
|**描述**|Config Server 的 service 的[注释元数据](https://kubernetes.io/docs/concepts/overview/working-with-objects/annotations/)|
|||
|**Key**|sharding.configsvrReplSet.expose.serviceLabels|
|**类型**|string|
|**示例**|rack: rack-22|
|**描述**|Config Server 的 service 标签|
|||
|**Key**|sharding.configsvrReplSet.volumeSpec.emptyDir|
|**类型**|string|
|**示例**|{}|
|**描述**|Kubernetes [emptyDir 卷](https://kubernetes.io/docs/concepts/storage/volumes/#emptydir)，即将在节点上创建的目录，并且可供 Config Server Pod 容器访问|
|||
|**Key**|sharding.configsvrReplSet.volumeSpec.hostPath.path|
|**类型**|string|
|**示例**|/data|
|**描述**|[Kubernetes hostPath 卷](https://kubernetes.io/docs/concepts/storage/volumes/#hostpath)，即 Config Server Pod 可访问的节点文件或目录|
|||
|**Key**|sharding.configsvrReplSet.volumeSpec.hostPath.type|
|**类型**|string|
|**示例**|Directory|
|**描述**|Kubernetes [hostPath 卷类型](https://kubernetes.io/docs/concepts/storage/volumes/#hostpath)|
|||
|**Key**|sharding.configsvrReplSet.volumeSpec.persistentVolumeClaim.annotations|
|**类型**|string|
|**示例**|service.beta.kubernetes.io/aws-load-balancer-backend-protocol: http|
|**描述**|pvc 的[注释元数据](https://kubernetes.io/docs/concepts/overview/working-with-objects/annotations/)|
|||
|**Key**|sharding.configsvrReplSet.volumeSpec.persistentVolumeClaim.labels|
|**类型**|string|
|**示例**|rack: rack-22|
|**描述**|pvc 的[标签元数据](https://kubernetes.io/docs/concepts/overview/working-with-objects/labels/)|
|||
|**Key**|sharding.configsvrReplSet.volumeSpec.persistentVolumeClaim.storageClassName|
|**类型**|string|
|**示例**|standard|
|**描述**|与 Config Server 的 pvc 一起使用的 [Kubernetes Storage Class](https://kubernetes.io/docs/concepts/storage/storage-classes/)|
|||
|**Key**|sharding.configsvrReplSet.volumeSpec.persistentVolumeClaim.accessModes|
|**类型**|array|
|**示例**|[ "ReadWriteOnce" ]|
|**描述**|Config Server 对 pv 的访问模式|
|||
|**Key**|sharding.configsvrReplSet.volumeSpec.persistentVolumeClaim.resources.requests.storage|
|**类型**|string|
|**示例**|3Gi|
|**描述**|Config Server 对 pv 的容量需求|
|||
|**Key**|sharding.configsvrReplSet.hostAliases.ip|
|**类型**|string|
|**示例**|"10.10.0.2"|
|**描述**|Config server 副本集的 [Kubernetes 主机别名](https://kubernetes.io/docs/tasks/network/customize-hosts-file-for-pods/)的 IP 地址|
|||
|**Key**|sharding.configsvrReplSet.hostAliases.hostnames|
|**类型**|subdoc|
|**示例**||
|**描述**|Config server 副本集的 [Kubernetes 主机别名](https://kubernetes.io/docs/tasks/network/customize-hosts-file-for-pods/)的的主机名|
|||
|**Key**|sharding.mongos.size|
|**类型**|int|
|**示例**|3|
|**描述**|集群内 mongos 实例的数量|
|||
|**Key**|sharding.mongos.terminationGracePeriodSeconds|
|**类型**|int|
|**示例**|300|
|**描述**|Kubernetes 等待 mongos Pods 终止的时间，单位：秒|
|||
|**Key**|sharding.mongos.topologySpreadConstraints.labelSelector.matchLabels|
|**类型**|label|
|**示例**|app.kubernetes.io/name: sequoiadb-dds|
|**描述**|[Kubernetes Pod 拓扑分布约束](https://kubernetes.io/docs/concepts/scheduling-eviction/topology-spread-constraints/)的标签选择器|
|||
|**Key**|sharding.mongos.topologySpreadConstraints.maxSkew|
|**类型**|int|
|**示例**|1|
|**描述**|[Kubernetes Pod 拓扑分布约束](https://kubernetes.io/docs/concepts/scheduling-eviction/topology-spread-constraints/)下 Pod 可能分布不均匀的程度|
|||
|**Key**|sharding.mongos.topologySpreadConstraints.topologyKey|
|**类型**|string|
|**示例**|kubernetes.io/hostname|
|**描述**|[Kubernetes Pod 拓扑分布约束](https://kubernetes.io/docs/concepts/scheduling-eviction/topology-spread-constraints/)中节点标签的 key|
|||
|**Key**|[sharding.mongos.topologySpreadConstraints.whenUnsatisfiable](https://docs.percona.com/percona-operator-for-mongodb/operator.html#sharding-mongos-topologyspreadconstraints-whenunsatisfiable)|
|**类型**|string|
|**示例**|DoNotSchedule|
|**描述**|当 pod 不满足 [Kubernetes Pod 拓扑分布约束](https://kubernetes.io/docs/concepts/scheduling-eviction/topology-spread-constraints/)的处理行为|
|||
|**Key**|sharding.mongos.configuration|
|**类型**|string|
|**示例**|\| systemLog: verbosity: 1|
|**描述**|mongos 的自定义配置|
|||
|**Key**|sharding.mongos.afinity.antiAffinityTopologyKey|
|**类型**|string|
|**示例**|kubernetes.io/hostname|
|**描述**|mongos 的[拓扑关键](https://kubernetes.io/docs/concepts/configuration/assign-pod-node/#inter-pod-affinity-and-anti-affinity-beta-feature)节点亲和性约束|
|||
|**Key**|sharding.mongos.affinity.advanced|
|**类型**|subdoc|
|**示例**||
|**描述**|当 pod 需要复杂的调整时，可通过该配置设置任何复杂性的 Kubernetes 亲和性约束，topologykey 配置将不生效|
|||
|**Key**|sharding.mongos.tolerations.key|
|**类型**|string|
|**示例**|node.alpha.kubernetes.io/unreachable|
|**描述**|对于 mongos，[Kubernetes Pod tolerations](https://kubernetes.io/docs/concepts/configuration/taint-and-toleration/#concepts) 的污点类型设置|
|||
|**Key**|sharding.mongos.tolerations.operator|
|**类型**|string|
|**示例**|Exists|
|**描述**|对于 mongos，[Kubernetes Pod tolerations](https://kubernetes.io/docs/concepts/configuration/taint-and-toleration/#concepts) 的 operator 设置|
|||
|**Key**|sharding.mongos.tolerations.effect|
|**类型**|string|
|**示例**|NoExecute|
|**描述**|对于 mongos，[Kubernetes Pod tolerations](https://kubernetes.io/docs/concepts/configuration/taint-and-toleration/#concepts) 的 effect 设置|
|||
|**Key**|sharding.mongos.tolerations.tolerationSeconds|
|**类型**|int|
|**示例**|6000|
|**描述**|对于 mongos，[Kubernetes Pod tolerations](https://kubernetes.io/docs/concepts/configuration/taint-and-toleration/#concepts) 的时间限制|
|||
|**Key**|sharding.mongos.priorityClassName|
|**类型**|string|
|**示例**|high priority|
|**描述**|mongos 的 [pod 优先级](https://kubernetes.io/docs/concepts/configuration/pod-priority-preemption/#priorityclass)设置|
|||
|**Key**|sharding.mongos.annotations|
|**类型**|string|
|**示例**|iam.amazonaws.com/role: role-arn|
|**描述**|mongos 的注释元数据|
|||
|**Key**|sharding.mongos.labels|
|**类型**|label|
|**示例**|rack: rack-22|
|**描述**|mongos 的标签元数据|
|||
|**Key**|sharding.mongos.nodeSelector|
|**类型**|label|
|**示例**|disktype: ssd|
|**描述**|mongos 的 [Kubernetes nodeSelector](https://kubernetes.io/docs/concepts/configuration/assign-pod-node/#nodeselector)|
|||
|**Key**|sharding.mongos.livenessProbe.failureThreshold|
|**类型**|int|
|**示例**|4|
|**描述**|在放弃容器前 [liveness 探针](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/#configure-probes)被允许检测失败的次数|
|||
|**Key**|sharding.mongos.livenessProbe.initialDelaySeconds|
|**类型**|int|
|**示例**|60|
|**描述**|在容器启动后，启动 [liveness 探针](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/#configure-probes)前需要等待的秒数|
|||
|**Key**|sharding.mongos.livenessProbe.periodSeconds|
|**类型**|int|
|**示例**|30|
|**描述**|[liveness 探针](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/#configure-probes)的执行周期，单位：秒|
|||
|**Key**|sharding.mongos.livenessProbe.timeoutSeconds|
|**类型**|int|
|**示例**|10|
|**描述**|[liveness 探针](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/#configure-probes)探测时的超时时间，单位：秒|
|||
|**Key**|sharding.mongos.livenessProbe.startupDelaySeconds|
|**类型**|int|
|**示例**|7200|
|**描述**|在 SequoiaDB(DDS) 尚未完全启动时，允许 [liveness 探针](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/#configure-probes)探测失败的总时长，单位：秒|
|||
|**Key**|sharding.mongos.readinessProbe.failureThreshold|
|**类型**|int|
|**示例**|3|
|**描述**|在放弃容器之前， [readiness 探针](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/#configure-probes)被允许探测失败的次数|
|||
|**Key**|sharding.mongos.readinessProbe.initialDelaySeconds|
|**类型**|int|
|**示例**|10|
|**描述**|在容器启动后，启动 [readiness 探针](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/#configure-probes)前需要等待的秒数|
|||
|**Key**|sharding.mongos.readinessProbe.periodSeconds|
|**类型**|int|
|**示例**|3|
|**描述**|[readiness 探针](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/#configure-probes)的执行周期|
|||
|**Key**|sharding.mongos.readinessProbe.successThreshold|
|**类型**|int|
|**示例**|1|
|**描述**|用于判定容器是否正常的最小探测成功次数|
|||
|**Key**|sharding.mongos.readinessProbe.timeoutSeconds|
|**类型**|int|
|**示例**|2|
|**描述**|[readiness 探针](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/#configure-probes)探测的超时时间|
|||
|**Key**|sharding.mongos.runtimeClassName|
|**类型**|string|
|**示例**|image-rc|
|**描述**|运行 mongos Pod 的 [Kubernetes 运行时类](https://kubernetes.io/docs/concepts/containers/runtime-class/)的名称|
|||
|**Key**|sharding.mongos.sidecars.image|
|**类型**|string|
|**示例**|busybox|
|**描述**|mongos 的 sidecar 容器镜像|
|||
|**Key**|sharding.mongos.sidecars.command|
|**类型**|array|
|**示例**|["/bin/sh"]|
|**描述**|mongos 的 sidecar 容器镜像的执行命令|
|||
|**Key**|sharding.mongos.sidecars.args|
|**类型**|array|
|**示例**|["-c", "while true; do echo echo $(date -u) 'test' >> /dev/null; sleep 5;done"]|
|**描述**|mongos 的 sidecar 容器镜像的执行命令的参数|
|||
|**Key**|sharding.mongos.sidecars.name|
|**类型**|string|
|**示例**|rs-sidecar-1|
|**描述**|mongos 的 sidecar 容器镜像的名称|
|||
|**Key**|sharding.mongos.limits.cpu|
|**类型**|string|
|**示例**|300m|
|**描述**|mongos 容器的[Kubernetes CPU 限制](https://kubernetes.io/docs/concepts/configuration/manage-compute-resources-container/#resource-requests-and-limits-of-pod-and-container)|
|||
|**Key**|sharding.mongos.limits.memory|
|**类型**|string|
|**示例**|0.5G|
|**描述**|mongos 容器的[Kubernetes 内存限制](https://kubernetes.io/docs/concepts/configuration/manage-compute-resources-container/#resource-requests-and-limits-of-pod-and-container)|
|||
|**Key**|sharding.mongos.resources.requests.cpu|
|**类型**|string|
|**示例**|300m|
|**描述**|mongos 容器对 [Kubernetes CPU 需求](https://kubernetes.io/docs/concepts/configuration/manage-compute-resources-container/#resource-requests-and-limits-of-pod-and-container)|
|||
|**Key**|sharding.mongos.requests.memory|
|**类型**|string|
|**示例**|0.5G|
|**描述**|mongos 容器对 [Kubernetes Memory 需求](https://kubernetes.io/docs/concepts/configuration/manage-compute-resources-container/#resource-requests-and-limits-of-pod-and-container)|
|||
|**Key**|sharding.mongos.expose.exposeType|
|**类型**|string|
|**示例**|ClusterIP|
|**描述**|mongos 对外公开的类型|
|||
|**Key**|sharding.mongos.expose.servicePerPod|
|**类型**|boolean|
|**示例**|true|
|**描述**|如果设置为`true`，将为每个 mongos 实例创建一个单独的 ClusterIP 服务|
|||
|**Key**|sharding.mongos.expose.loadBalancerSourceRanges|
|**类型**|string|
|**示例**|10.0.0.0/8|
|**描述**|可访问 load balancer 的客户端 IP 地址范围（如果未设置，则没有限制）|
|||
|**Key**|sharding.mongos.expose.serviceAnnotations|
|**类型**|string|
|**示例**|service.beta.kubernetes.io/aws-load-balancer-backend-protocol: http|
|**描述**|mongos 的 service 的[注释元数据](https://kubernetes.io/docs/concepts/overview/working-with-objects/annotations/)|
|||
|**Key**|sharding.mongos.expose.serviceLabels|
|**类型**|string|
|**示例**|rack: rack-22|
|**描述**|mongos 的 service 标签|
|||
|**Key**|sharding.mongos.hostAliases.ip|
|**类型**|string|
|**示例**|"10.10.0.2"|
|**描述**|mongos 的 [Kubernetes 主机别名](https://kubernetes.io/docs/tasks/network/customize-hosts-file-for-pods/)的 IP 地址|
|||
|**Key**|sharding.mongos.hostAliases.hostnames|
|**类型**|subdoc|
|**示例**||
|**描述**|mongos 的 [Kubernetes 主机别名](https://kubernetes.io/docs/tasks/network/customize-hosts-file-for-pods/)的的主机名|
