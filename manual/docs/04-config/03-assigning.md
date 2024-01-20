# Pod 调度

 一般而言，operator 会自动将新 pod 分配给节点，实现整个集群的均衡分布。但在一些特殊情况下，可以通过节点选择来确保 pod 落在特定节点，例如确保 pod 落在配备 SSD 的节点上。

 cr.yaml 文件中的 `replsets`、`replsets.arbiter`等部分支持 pod 的节点选择配置

## nodeSelector

 `nodeSelector` 包含一个或多个键值对。如果该节点没有匹配 `nodeSelector` 中的键值，则 pod 将不会落在该节点，如下示例，pod 将落在带有 `disktype: ssd`标签的节点

```YAML
nodeSelector:
  disktype: ssd
```

## 亲和性

 通过亲和性/反亲和性设置，可以实现 pod 在不同节点的调度，operator 提供了两种方法来执行此操作：

- 为 Pod 设置反亲和性
- 使用 Kubernetes 亲和性配置

### Pod 设置反亲和性

 operator 提供了一个`antiAffinityTopologyKey`选项，取值如下：

- `kubernetes.io/hostname`Pod 将避免驻留在同一主机内，
- `failure-domain.beta.kubernetes.io/zone`Pod 将避免驻留在同一区域内，
- `failure-domain.beta.kubernetes.io/region`Pod 将避免驻留在同一区域内，
- `none`不施加任何限制。

以下示例强制 SeqipoaDB(DDS) Pod 避免占用同一节点：

```YAML
affinity:
  antiAffinityTopologyKey: "kubernetes.io/hostname"
```

### 使用 Kubernetes 亲和性配置

 在某些需要更复杂的调整的情况下，可使用该方式。配置详情请参阅 [Kubernetes pod 分配 node](https://kubernetes.io/docs/concepts/configuration/assign-pod-node/#inter-pod-affinity-and-anti-affinity-beta-feature)。示例如下：

```YAML
affinity:
   advanced:
     podAffinity:
       requiredDuringSchedulingIgnoredDuringExecution:
       - labelSelector:
           matchExpressions:
           - key: security
             operator: In
             values:
             - S1
         topologyKey: failure-domain.beta.kubernetes.io/zone
     podAntiAffinity:
       preferredDuringSchedulingIgnoredDuringExecution:
       - weight: 100
         podAffinityTerm:
           labelSelector:
             matchExpressions:
             - key: security
               operator: In
               values:
               - S2
           topologyKey: kubernetes.io/hostname
     nodeAffinity:
       requiredDuringSchedulingIgnoredDuringExecution:
         nodeSelectorTerms:
         - matchExpressions:
           - key: kubernetes.io/e2e-az-name
             operator: In
             values:
             - e2e-az1
             - e2e-az2
       preferredDuringSchedulingIgnoredDuringExecution:
       - weight: 1
         preference:
           matchExpressions:
           - key: another-node-label-key
             operator: In
             values:
             - another-node-label-value
```

## 拓扑分布约束

 [拓扑分布约束](https://kubernetes.io/docs/concepts/scheduling-eviction/topology-spread-constraints/)允许用户根据区域、专区、节点和其他拓扑细节来控制 Pod 在集群中的分布方式。这对于高可用性和资源效率都很有用。

 Pod 拓扑分布约束由 `topologySpreadConstraints` 控制，可以将其放入` cr.yaml `的`replsets`、 `sharding.configsvrReplSet`和`sharding.mongos`部分中，如下所示：

```YAML
topologySpreadConstraints:
  - labelSelector:
      matchLabels:
        app.kubernetes.io/name: sequoiadb-dds
    maxSkew: 1
    topologyKey: kubernetes.io/hostname
    whenUnsatisfiable: DoNotSchedule
```

## Taints 与 Tolerations

 Toleration（容忍度）允许 Pod 能够降落到具有匹配 Taints (污点) 的节点上，详情请参阅 [Kubernetes Taints and Toleratins](https://kubernetes.io/docs/concepts/configuration/taint-and-toleration/)。示例如下：

```YAML
tolerations:
- key: "node.alpha.kubernetes.io/unreachable"
  operator: "Exists"
  effect: "NoExecute"
  tolerationSeconds: 6000
```

## 优先级

 优先级可以用来区分 pod 的等级，如在部分场景下，通过驱逐低优先级 pod，以便调度高等级 pod。详情请参阅 [Kubernetes Pods 优先级和抢占文档](https://kubernetes.io/docs/concepts/configuration/pod-priority-preemption)。可以通过在 Kubernetes 集群中添加一个或多个 PriorityClass 并在 crd.yaml 文件中指定 `PriorityClassName` 来实现此功能，示例如下：

```YAML
priorityClassName: high-priority
```

## 干扰预算

 [干扰预算](https://kubernetes.io/zh-cn/docs/concepts/workloads/pods/disruptions/)是 Kubernetes 的功能，可用于限制应用程序的 Pod 数量。分配预算允许大型应用程序在维护或其他管理活动期间保持其高可用性， 可以使用在 crd.yaml 文件中的 `maxUnavailable` 与 `minAvailable` 选项来实现这些配置，示例如下：

```Plaintext
podDisruptionBudget:
   maxUnavailable: 1
```
