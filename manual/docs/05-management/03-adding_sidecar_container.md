# sidecar 容器

operator 允许向 Pod 部署额外的 (sidecar) 容器。可以利用这一功能运行调试工具和一些特定的监控解决方案等。

> **Note**
>
> 自定义 sidecar 容器可以[轻松访问群集的其他组件](https://kubernetes.io/docs/concepts/workloads/pods/#resource-sharing-and-communication)。因此，请谨慎使用。

## 添加 sidecar 容器

你可以为 SequoiaDB-DDS 复制集、配置服务器和路由服务器 Pod 添加 sidecar 容器。只需在 `deploy/cr.yaml` 配置文件的 `replsets`、`sharding.configsvrReplSet` 和 `sharding.mongos` 中使用 `sidecars` 配置即可：

```YAML
spec:
  replsets:
    ....
    sidecars:
    - image: busybox
      command: ["/bin/sh"]
      args: ["-c", "while true; do echo echo $(date -u) 'test' >> /dev/null; sleep 5; done"]
      name: rs-sidecar-0
    ....
```

应用配置修改

```Bash
kubectl apply -f deploy/cr.yaml
```

为对应 Pod 执行 `kubectl describe` 命令，可以获得有关新创建容器的信息：

```Bash
kubectl describe pod my-cluster-name-rs0-0

# 示例输出:
# ....
# Containers:
# ....
# rs-sidecar-0:
#   Container ID:  docker://f0c3437295d0ec819753c581aae174a0b8d062337f80897144eb8148249ba742
#   Image:         busybox
#   Image ID:      docker-pullable://busybox@sha256:139abcf41943b8bcd4bc5c42ee71ddc9402c7ad69ad9e177b0a9bc4541f14924
#   Port:          <none>
#   Host Port:     <none>
#   Command:
#     /bin/sh
#   Args:
#     -c
#     while true; do echo echo $(date -u) 'test' >> /dev/null; sleep 5; done
#   State:          Running
#     Started:      Thu, 11 Nov 2021 10:38:15 +0300
#   Ready:          True
#   Restart Count:  0
#   Environment:    <none>
#   Mounts:
#     /var/run/secrets/kubernetes.io/serviceaccount from kube-api-access-fbrbn (ro)
# ....
```

## 交互式访问 sidecar 容器的 shell

您可以按以下方式登录到您的 sidecar 容器：

```Bash
kubectl exec -it my-cluster-name-rs0-0 -c rs-sidecar-0 -- sh
/ #
```

## 将卷挂载到 sidecar 容器中

可以将卷挂载到 sidecar 容器中。

以下各小节介绍了不同的卷类型，这些卷类型已在 sidecar 容器中进行过测试，并且可以正常工作。

### 持久卷

当需要不依赖 Pod 生命周期的动态制备存储时，可以使用持久卷。要使用此类卷，应使用 persistentVolumeClaim (pvc) 申请持久存储，而不用配置 pv 的存储细节。

下面的示例使用名为 sidecar-volume-claim 的 pvc 申请了 1G 的存储空间，并将相应的持久卷挂载到 `rs-sidecar-0` 容器文件系统的 `/volume0` 目录下：

```YAML
...
sidecars:
- image: busybox
  command: ["/bin/sh"]
  args: ["-c", "while true; do echo echo $(date -u) 'test' >> /dev/null; sleep 5; done"]
  name: rs-sidecar-0
  volumeMounts:
  - mountPath: /volume0
    name: sidecar-volume-claim
sidecarPVCs:
- apiVersion: v1
  kind: PersistentVolumeClaim
  metadata:
    name: sidecar-volume-claim
  spec:
    resources:
      requests:
        storage: 1Gi
    volumeMode: Filesystem
    accessModes:
      - ReadWriteOnce
```

> **Note**
>
> mongos Pod 的 sidecar 容器对持久卷的支持有限：如果部署的集群中只有一个 mongos，或使用 `ReadWriteMany/ReadOnlyMany` 访问模式（但并非每个 pv 都有这些模式），则可以使用 `sharding.mongos.sidecarPVCs` 选项。

### Secret

您可以使用 secret 卷将需要额外保护的信息（如密码）传递给容器。secret 卷通过 Kubernetes API 存储，并以 RAM-stored 文件的形式挂载到容器中。

挂载 secret 卷的方法如下：

```YAML
...
sidecars:
- image: busybox
  command: ["/bin/sh"]
  args: ["-c", "while true; do echo echo $(date -u) 'test' >> /dev/null; sleep 5; done"]
  name: rs-sidecar-0
  volumeMounts:
  - mountPath: /secret
    name: sidecar-secret
sidecarVolumes:
- name: sidecar-secret
  secret:
    secretName: mysecret
```

上述示例创建了一个 `sidecar-secret` 卷（基于已有的 `mysecret` secret 对象），并将其挂载到 `rs-sidecar-0` 容器文件系统的 `/secret` 目录下。

> **Note**
>
> 在使用之前，需要先创建一个 secret 对象。

### configMap

您可以使用 configMap 卷向容器传递一些配置参数。secret 对象通过 Kubernetes API 存储，并以 RAM-stored 文件的形式挂载到容器中。

挂载 configMap 卷的方法如下：

```YAML
...
sidecars:
- image: busybox
  command: ["/bin/sh"]
  args: ["-c", "while true; do echo echo $(date -u) 'test' >> /dev/null; sleep 5; done"]
  name: rs-sidecar-0
  volumeMounts:
  - mountPath: /config
    name: sidecar-config
sidecarVolumes:
- name: sidecar-config
  configMap:
    name: myconfigmap
```

上述示例创建了一个 `sidecar-config` 卷（基于已有的 `myconfigmap` configMap 对象），并将其挂载到 `rs-sidecar-0` 容器文件系统的 `/config` 目录下。

> **Note**
>
> 在使用之前，需要先创建一个 configMap 对象。
