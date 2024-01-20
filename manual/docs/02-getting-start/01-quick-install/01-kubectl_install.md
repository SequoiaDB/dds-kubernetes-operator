# 使用 kubectl 安装

## 先决条件

安装 SequoiaDB(DDS)，需要以下内容：

- **kubectl** 用于在 Kubernetes 上管理和部署应用程序的工具，包含在大多数 Kubernetes 发行版中
- **Kubernetes 集群环境**

## 安装

1. 获取 operator 镜像与 deploy 配置文件，获取 SequoiaDB(DDS) 镜像

2. 为集群创建 Kubernetes 命名空间。通过在自定义命名空间中安装 operator 来隔离 Kubernetes 中的工作负载是一种很好的做法

   ```bash
   kubectl create namespace <namespace>
   ```

3. 检查修改 `bundle.yaml` 中 operator 镜像，使 Kubernetes 集群能正常访问

   ```
   vim ./deploy/bundle.yaml

   image: sequoiadb/sequoiadb-dds-kubernetes-operator:latest
   ```

4. 部署 operator

   ```
   $ kubectl apply --server-side -f ./deploy/bundle.yaml -n <namespace>
   ```

5. 查看 operator 状态，处于 `ready` 状态时可继续后续步骤

   ```
   kubectl get pods -n <namespace>
   ```

6. 检查修改 `cr.yaml` 中的 SequoiaDB(DDS) 镜像，使 Kubernetes 集群能正常访问

   ```
   vim ./deploy/cr.yaml

   image: sequoiadb/sequoiadb-dds:latest
   ```

7. 部署 SequoiaDB(DDS)

   ```
   kubectl apply -f ./deploy/cr.yaml -n <namespace>
   ```

   说明：如果当前 Kubernetes 集群没有制备 pv 或未配置动态制备 pv 时，可将 `cr.yaml` 中的 `persistentVolumeClain` 注释，改为使用 `emptyDir`

8. 检查 SequoiaDB(DDS) 集群状态。

   ```
   kubectl get dds -n <namespace>
   ```

   部署过程可能需要一些时间。当该过程结束时集群将处于`ready`状态。

   ```
   NAME              ENDPOINT                                           STATUS   AGE
   my-cluster-name   my-cluster-name-mongos.default.svc.cluster.local   ready    5m26s
   ```

   至此，您已使用默认参数成功部署了 operator 与 Sequoiadb(DDS) 集群

9. 查看 operator 与 SequoiaDB(DDS) 集群 pod 状态

   ```
   kubectl get pods -n <namespace>
   ```
