# 在 minikube 上安装

## 先决条件
- 安装 docker
- 安装 minikube
- 安装 kubectl

## 安装步骤

1. 使用 `minikube` 在本地部署 kubernetes，示例如下

    ```Bash
    minikube start --memory=5120 --cpus=4 --disk-size=30g
    ```

2. 获取 operator 镜像、 deploy 配置文件以及 SequoiaDB(DDS) 镜像

3. 检查修改 `bundle.yaml` 中 operator 镜像

    ```Bash
    vim ./deploy/bundle.yaml

    # 根据本地情况自行修改
    image: sequoiadb/sequoiadb-dds-kubernetes-operator:latest
    ```

4. 部署 operator

    ```Bash
    kubectl apply --server-side -f deploy/bundle.yaml
    ```

5. 检查修改 `cr-minimal``.yaml` 中的 SequoiaDB(DDS) 镜像

    ```Bash
    vim ./deploy/cr-minimal.yaml

    # 根据本地情况自行修改
    image: sequoiadb/sequoiadb-dds:latest
    ```

6. 部署  SequoiaDB(DDS) 集群，默认包含一个副本集、一个 mongos、一个 config server。

    ```Plaintext
    kubectl apply -f deploy/cr-minimal.yaml
    ```

7. 部署的过程可能需要一些时间，当 SequoiaDB(DDS) 所有 pod 都达到运行状态时，部署完成。通过如下命令查看 pod 状态：

    ```Bash
    kubectl get pods
    ```

8. 列出 Secrets 对象

    Secrets 对象名称格式为 `<cluster_name>-secrets`，默认为 `my-cluster-name-secrets`

    ```Bash
    kubectl get secrets -n <namespace>
    ```

9. 从 Sercets 对象中获取管理员用户凭据

    - 获取用户名。默认为 `databaseAdmin`

        ```Bash
        kubectl get secret <secret-name> -n <namespace> -o yaml -o jsonpath='{.data.SEQUOIADB_DDS_DATABASE_ADMIN_USER}' | base64 --decode | tr '\n' ' ' && echo " "
        ```

    - 获取密码

        ```Bash
        kubectl get secret <secret-name> -n <namespace> -o yaml -o jsonpath='{.data.SEQUOIADB_DDS_DATABASE_ADMIN_PASSWORD}' | base64 --decode | tr '\n' ' ' && echo " "
        ```

10. 启动一个 SequoaiDB(DDS)  客户端 pod

    ```Bash
    kubectl run -i --rm --tty dds-client --image=sequoiadb/sequoaidb-dds:latest --restart=Never -- bash -il
    ```

11. 在客户端 pod 中连接 SequoiaDB(DDS) 集群

    ```Bash
    mongo "mongodb://userAdmin:userAdmin123456@minimal-cluster-name-mongos.default.svc.cluster.local/admin?ssl=false"
    ```