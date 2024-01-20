# 传输加密（TLS/SSL）

 SequoiaDB(DDS) 使用传输层安全（TLS）加密协议进行以下类型的通信：

- 内部--集群中 SequoiaDB(DDS) 实例之间的通信
- 外部--客户端应用程序与集群之间的通信

 内部证书也可用作授权方法。

 TLS 安全证书可通过多种方式生成。默认情况下，如果没有可用的证书 secrets，operator 会自动生成长期证书。其他选项如下：

- operator 可以使用专门安装的 cert-manager，它将自动生成和更新短期 TLS 证书、
- 手动生成证书。

 也可以使用 `deploy/ssl-secrets.yaml` 文件中的预生成证书进行测试，**但强烈建议不要在生产系统中使用！**

 以下各小节将介绍如何使用 operator 自行配置 TLS，以及如何在需要时暂时禁用。

## 安装并使用 cert-manager

### 关于 cert-manager

 cert-manager 是一个 Kubernetes 证书管理控制器，广泛用于自动管理和签发 TLS 证书。它由社区驱动，并且是开源的。

 在安装了 cert-manager 并部署了 operator 后，operator 会向 cert-manager 申请证书。cert-manager 充当自签名签发器并生成证书。自签名签发器是 operator 命名空间的本地签发器。创建该自签名签发器是因为SequoiaDB(DDS) 要求所有证书均由同一 CA（证书颁发机构）颁发。

 自签名签发器允许你部署和使用 SequoiaDB(DDS) operator，而无需单独创建群集签发器。

### 安装 cert-manager

 安装 cert-manager 的步骤如下：

- 创建 namepsace
- 禁用 cert-manager namepsace 下的资源验证
- 安装 cert-manager

 以下命令将执行上述所有必要操作：

```Bash
kubectl apply -f https://github.com/jetstack/cert-manager/releases/download/v1.12.4/cert-manager.yaml --validate=false
```

 安装完成后，运行以下命令即可验证 cert-manager：

```Bash
kubectl get pods -n cert-manager
```

 输出结果

```Bash
NAME                                       READY   STATUS    RESTARTS   AGE
cert-manager-7d59dd4888-tmjqq              1/1     Running   0          3m8s
cert-manager-cainjector-85899d45d9-8ncw9   1/1     Running   0          3m8s
cert-manager-webhook-84fcdcd5d-697k4       1/1     Running   0          3m8s
```

 一旦用 operator 创建了数据库集群，operator 就会自动触发 cert-manager 创建证书。无论你何时检查证书是否过期，它们总是有效的短期证书。

## 手动生成证书

 要手动生成证书，请按照以下步骤操作：

1. 配置证书颁发机构 (CA) 以生成 TLS 证书
2. 生成包含服务器详细信息的 CA 密钥和证书文件
3. 使用 CA 密钥、证书和服务器详细信息创建服务器 TLS 证书

 上述步骤生成的证书具有以下属性：

- `Server-pem` - 证书
- `Server-key.pem` - 私钥
- `ca.pem` - 证书颁发机构

 你应该生成两套证书：一套用于外部通信，另一套用于内部通信。为外部用途创建的密钥必须添加到 `deploy/cr.yaml` 文件的 `spec.secrets.ssl` 配置中。为内部通信生成的证书必须添加到 `deploy/cr.yaml` 文件的 `spec.secrets.sslInternal` 配置中。

如果你只创建了外部证书，那么 operator 将不会生成内部证书，而是使用你提供的证书进行外部和内部的通信。

 假设您的群集名称是 my-cluster-name，手动生成证书的操作如下：

```Bash
CLUSTER_NAME=my-cluster-name
NAMESPACE=default
cat <<EOF | cfssl gencert -initca - | cfssljson -bare ca
  {
    "CN": "Root CA",
    "names": [
      {
        "O": "DDS"
      }
    ],
    "key": {
      "algo": "rsa",
      "size": 2048
    }
  }
EOF

cat <<EOF > ca-config.json
  {
    "signing": {
      "default": {
        "expiry": "87600h",
        "usages": ["signing", "key encipherment", "server auth", "client auth"]
      }
    }
  }
EOF

cat <<EOF | cfssl gencert -ca=ca.pem  -ca-key=ca-key.pem -config=./ca-config.json - | cfssljson -bare server
  {
    "hosts": [
      "localhost",
      "${CLUSTER_NAME}-rs0",
      "${CLUSTER_NAME}-rs0.${NAMESPACE}",
      "${CLUSTER_NAME}-rs0.${NAMESPACE}.svc.cluster.local",
      "*.${CLUSTER_NAME}-rs0",
      "*.${CLUSTER_NAME}-rs0.${NAMESPACE}",
      "*.${CLUSTER_NAME}-rs0.${NAMESPACE}.svc.cluster.local"
    ],
    "names": [
      {
        "O": "DDS"
      }
    ],
    "CN": "${CLUSTER_NAME/-rs0}",
    "key": {
      "algo": "rsa",
      "size": 2048
    }
  }
EOF
cfssl bundle -ca-bundle=ca.pem -cert=server.pem | cfssljson -bare server

kubectl create secret generic my-cluster-name-ssl-internal --from-file=tls.crt=server.pem --from-file=tls.key=server-key.pem --from-file=ca.crt=ca.pem --type=kubernetes.io/tls

cat <<EOF | cfssl gencert -ca=ca.pem  -ca-key=ca-key.pem -config=./ca-config.json - | cfssljson -bare client
  {
    "hosts": [
      "${CLUSTER_NAME}-rs0",
      "${CLUSTER_NAME}-rs0.${NAMESPACE}",
      "${CLUSTER_NAME}-rs0.${NAMESPACE}.svc.cluster.local",
      "*.${CLUSTER_NAME}-rs0",
      "*.${CLUSTER_NAME}-rs0.${NAMESPACE}",
      "*.${CLUSTER_NAME}-rs0.${NAMESPACE}.svc.cluster.local"
    ],
    "names": [
      {
        "O": "DDS"
      }
    ],
    "CN": "${CLUSTER_NAME/-rs0}",
    "key": {
      "algo": "rsa",
      "size": 2048
    }
  }
EOF

kubectl create secret generic my-cluster-name-ssl --from-file=tls.crt=client.pem --from-file=tls.key=client-key.pem --from-file=ca.crt=ca.pem --type=kubernetes.io/tls
```

### 更新证书

 如果使用 cert-manager 则会自动更新证书。如果手动生成的证书，则需要及时手动更新。

 cert-manager 签发的 TLS 证书是短期证书，有效期为 3 个月。它们会按计划自动重新签发，不会停机。

![cert图][cert]

### 检查你的证书过期时间

1. 检查必要的 secrets 名称（默认情况下是`my-cluster-name-ssl` 和`my-cluster-name-ssl-internal`）：

    ```Bash
    kubectl get certificate

    # 示例输出：
    # NAME                           READY   SECRET                         AGE
    # my-cluster-name-ssl            True    my-cluster-name-ssl            49m
    # my-cluster-name-ssl-internal   True    my-cluster-name-ssl-internal   49m
    ```

2. 您还可以选择检查证书颁发机构是否正常运行：

    ```Bash
    kubectl get issuer

    # 示例输出：
    # NAME                              READY   AGE
    # my-cluster-name-dds-issuer      True    61m
    # my-cluster-name-dds-ca-issuer   True    61m
    ```

两个签发器具体作用如下：

`my-cluster-name-``dds``-ca-issuer` 签发器用于创建自签名 CA 证书（`my-cluster-name-ca-cert`），`my-cluster-name-``dds``-issuer` 签发器用于创建由 `my-cluster-name-ca-cert` CA 证书签名的 SSL 证书（`my-cluster-name-ssl` 和 `my-cluster-name-ssl-internal`）。

3. 使用以下命令查看证书有效期

    ```Bash
    kubectl get secret/my-cluster-name-ssl-internal -o jsonpath='{.data.tls\.crt}' | base64 --decode | openssl x509 -noout -dates
    kubectl get secret/my-cluster-name-ssl -o jsonpath='{.data.ca\.crt}' | base64 --decode | openssl x509 -noout -dates

    # 示例输出：
    # notBefore=Apr 25 12:09:38 2022 GMT notAfter=Jul 24 12:09:38 2022 GMT
    # notBefore=Apr 25 12:09:38 2022 GMT notAfter=Jul 24 12:09:38 2022 GMT
    ```

### 不停机更新证书

 如果不使用 cert-manager，而是手动创建了证书，则可以按照接下来的步骤对这些仍然有效的证书进行不停机更新。

对于已经过期的证书，请使用其他方法。

 对于没有过期的旧证书，可以使用 operator 推出新证书（CA 和 TLS），具体方法如下：

1. 生成新的 CA 证书 (`ca.pem`)。也可以选择生成新的 TLS 证书和密钥，可以在操作 f 中执行
2. 获取当前 CA (`ca.pem.old`) 和 TLS (`tls.pem.old`) 证书以及 TLS 证书密钥 (`tls.key.old`)：

    ```Bash
    kubectl get secret/my-cluster-name-ssl-internal -o jsonpath='{.data.ca\.crt}' | base64 --decode > ca.pem.old
    kubectl get secret/my-cluster-name-ssl-internal -o jsonpath='{.data.tls\.crt}' | base64 --decode > tls.pem.old
    kubectl get secret/my-cluster-name-ssl-internal -o jsonpath='{.data.tls\.key}' | base64 --decode > tls.key.old
    ```

3. 将新的 `ca.pem` 和当前的 `ca.pem` 合并为 `ca.pem.combined` 文件：

    ```Bash
    cat ca.pem ca.pem.old >> ca.pem.combined
    ```

4. 创建一个新的 secret 对象，其中包含旧的 TLS 证书 (`tls.pem.old`) 和旧的密钥 (`tls.key.old`)，同时包含一个合并的 `ca.pem` (`ca.pem.combined`)：

    ```Bash
    kubectl delete secret/my-cluster-name-ssl-internal
    kubectl create secret generic my-cluster-name-ssl-internal --from-file=tls.crt=tls.pem.old --from-file=tls.key=tls.key.old --from-file=ca.crt=ca.pem.combined --type=kubernetes.io/tls
    ```

5. 由于每个节点都有旧的 TLS 证书/密钥以及新旧 CA 证书，因此集群将进行滚动调节。
6. 如果在步骤 1 中没有生成新的 TLS 证书和密钥，那么可以在当前步骤下生成。
7. 第二次创建新的 secret 对象：使用新的 TLS 证书（示例中为 `server.pem`）及其密钥（`server-key.pem`），并再次使用合并的 CA 证书（`ca.pem.combined`）：

    ```Bash
    kubectl delete secret/my-cluster-name-ssl-internal
    kubectl create secret generic my-cluster-name-ssl-internal --from-file=tls.crt=server.pem --from-file=tls.key=server-key.pem --from-file=ca.crt=ca.pem.combined --type=kubernetes.io/tls
    ```

8. 群集会进行滚动调节。因为每个节点都已拥有新的 CA 证书（作为合并 CA 证书的一部分，）所以拥有新 TLS 证书的节点可以顺利加入。新加入的节点有一个组合 CA 证书，因此它可以根据旧的 TLS 证书进行验证。
9. 创建最终 secret 对象：使用新的 TLS 证书 (`server.pmm`) 及其密钥 (`server-key.pem`)，以及新的 CA 证书 (`ca.pem`)：

    ```Bash
    kubectl delete secret/my-cluster-name-ssl-internal
    kubectl create secret generic my-cluster-name-ssl-internal --from-file=tls.crt=server.pem --from-file=tls.key=server-key.pem --from-file=ca.crt=ca.pem --type=kubernetes.io/tls
    ```

10. 集群将进行滚动调节。由于旧 CA 证书已被删除，并且每个节点也都使用了新 TLS 证书，所以没有节点再依赖旧 CA 证书。

### 停机更新证书

 如果您的证书已经过期，则应按以下步骤进行：

1. 以标准方式[暂停群集](https://ujyczvcfvj.feishu.cn/docx/STKCdaq9DofrWUxSSYQcAhfTnBh#Ch9Td08Yvo4QRqxPdNYcMA9jnRd)，并确保其处于暂停状态。
2. 如果使用证书管理器，请删除签发者和 TLS 证书：

    ```Bash
    kubectl delete issuer/my-cluster-name-dds-ca-issuer issuer/my-cluster-name-dds-issuer 
    kubectl delete certificate/my-cluster-name-ssl certificate/my-cluster-name-ssl-internal
    ```

3. 删除 secret 以强制核对 SSL

    ```Bash
    kubectl delete secret/my-cluster-name-ssl secret/my-cluster-name-ssl-internal
    ```

4. 检查证书，确保核对成功。
5. 以标准方式解除[群集暂停](https://ujyczvcfvj.feishu.cn/docx/STKCdaq9DofrWUxSSYQcAhfTnBh#Ch9Td08Yvo4QRqxPdNYcMA9jnRd)。

### 不使用 TLS

 也可以不使用 TLS，但我们建议你在运行群集时启用 TLS 协议。

 要禁用 TLS 协议，请将 `deploy/cr.yaml` 文件中的 `spec.allowUnsafeConfigurations` 配置设置为 `true`，并确保没有可用的证书密钥。只有在这种情况下，群集才能在没有 TLS 的情况下运行。

通常，operator 会阻止用户使用不安全参数配置群集（以少于 3 个副本集实例或不带 TLS 等启动群集），并自动将此类不安全参数更改为安全默认值。如果将群集切换到不安全配置许可模式，则无法通过将 `spec.allowsafeConfigurations`配置设置为 `false` 来切换回来，该标记将被忽略。


[^_^]:本文使用的链接
[cert]:../images/cert.png