# 使用 helm 安装

 Helm 是 Kubernetes 的软件包管理器。Helm chart 是一个 package，其中包含将应用程序部署到 Kubernetes 集群所需的所有资源。

## 先决条件

要安装和部署 operator，您需要具备以下条件：

- Helm v3。
- kubectl 命令行工具。
- Kubernetes 环境。您可以出于测试目的在 Minikube 上进行本地部署，也可以使用你选择的任何云提供商。

## 安装

1. 在 Kubernetes 中 创建命名空间：

   ```Bash
   kubectl create namespace <namespace>
   ```

2. 安装 SequoiaDB(DDS) operator：

   ```Bash
   helm install my-operator dds-operator-0.1.0.tgz --namespace <namespace>
   ```

3. 安装 SequoiaDB(DDS)

   ```Bash
   helm install my-dds dds-db-3.4.2.tgz --namespace <namespace>
   ```

4. 检查 operator 和 SequoiaDB(DDS) 的 Pod 状态

   ```Bash
   kubectl get dds -n <namespace>

   # 示例输出：
   # NAME              ENDPOINT                                           STATUS   AGE
   # my-dds-dds-db     my-dds-dds-db-mongos.default.svc.cluster.local     ready    5m26s
   ```

   您已使用默认参数成功安装和部署了 operator。

   默认的 SequoiaDB(DDS) 配置包括三个数据服务实例、三个路由服务器实例和三个配置服务器实例，并启用了分片。
