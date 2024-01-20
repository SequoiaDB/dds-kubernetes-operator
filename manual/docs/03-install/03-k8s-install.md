# 在 kubernetes 上安装

1. 获取 operator 镜像与 deploy 配置文件，获取 SequoiaDB(DDS) 镜像
2. 应用 SequoiaDB(DDS) 的核心资源，它们定义在 `deploy/crd.yaml` 文件中，该步骤在一个 Kubernetes 集群中只需要执行一次

   ```Bash
   kubectl apply --server-side -f deploy/crd.yaml
   ```

3. 创建命名空间，设置命名空间的上下文以供后续使用

   ```Bash
   kubectl create namespace <namespace name>
   kubectl config set-context $(kubectl config current-context) --namespace=<namespace name>
   ```

4. 为 operator 配置基于角色的访问控制 (RBAC)，以便 operator 可以通过 Kubernetes API 处理  SequoiaDB(DDS) 及其相关资源对象，访问控制定义在 `deploy/rbac.yaml `文件中

   ```Bash
   kubectl apply -f deploy/rbac.yaml
   ```

5. 检查修改 `operator``.yaml` 中 operator 镜像，使 Kubernetes 集群能正常访问

   ```Bash
   vim ./deploy/operator.yaml

   # 根据本地情况自行修改
   image: sequoiadb/sequoiadb-dds-kubernetes-operator:latest
   ```

6. 启动 operator

   ```Bash
   kubectl apply -f deploy/operator.yaml
   ```

7. 设置 SequoiaDB(DDS) 集群的用户，默认的用户定义在 `deploy/secrets.yaml`

   ```Bash
   kubectl apply -f deploy/secrets.yaml
   ```

8. 设置 TLS 证书。默认情况下 operator 可以自动生成证书，因此不需要操作。但**在生产环境下强烈建议用户使用自身的证书**，示例的 TLS 证书配置为 `deploy/ssl-secrets.yaml`

   ```Bash
   kubectl apply -f deploy/ssl-secrets.yaml
   ```

9. operator启动后，使用以下命令部署 SequoiaDB(DDS) 集群，可根据需要自行修改 `deploy/cr.yaml`中的配置

   ```Bash
   kubectl apply -f deploy/cr.yaml
   ```

10. 部署的过程可能需要一些时间。当所有 Pod 都完成表示部署成功。可使用如下命令检查

   ```Bash
   kubectl get pods
   ```

11. 启动 SequoiaDB(DDS) 客户端 pod

   ```Bash
   kubectl run -i --rm --tty dds-client --image=sequoiadb/sequoaidb-dds:latest --restart=Never -- bash -il
   ```

12. 连接，用户名定义在之前的 Secret 中

   ```Bash
   mongo "mongodb://userAdmin:userAdmin123456@my-cluster-name-mongos.<namespace name>.svc.cluster.local/admin?ssl=false"
   ```