# 监控

## 使用 sidecar 容器运行 mongodb_exporter

1. 修改 `deploy/cr.yaml`配置文件的 `replsets`，`configsvrReplSet` 和 `mongos` 配置项的 `sidecars`, `expose` 和 `configuration` 部分：
	- `sidecars`:为每个容器配置 mongodb_exporter sidecars 容器
    - `expose`:在 k8s 集群上暴露 SequoiaDB(DDS) Pod
    - `configuration`:配置慢查询分析器（除了 mongos 容器）

    ```YAML
    ...
    spec:
      ...
      replsets:
        - name: rs0
          ...
          configuration: |
            operationProfiling:
              mode: slowOp
              slowOpThresholdMs: 100
          expose:
            enabled: true
            exposeType: ClusterIP
          sidecars:
          - image: percona/mongodb_exporter:0.40.0
            name: mongodb-exporter
            ports:
            - containerPort: 9216
            args:
            - "--mongodb.uri"
            - "mongodb://${SEQUOIADB_DDS_CLUSTER_MONITOR_USER}:${SEQUOIADB_DDS_CLUSTER_MONITOR_PASSWORD}@localhost:27017"
            - "--mongodb.global-conn-pool"
            - "--web.listen-address"
            - ":9216"
            - "--collect-all"
            - "--discovering-mode"

      sharding:
        ...
        configsvrReplSet:
          ...
          configuration: |
            operationProfiling:
              mode: slowOp
              slowOpThresholdMs: 100
          expose:
            enabled: true
            exposeType: ClusterIP
          sidecars:
          - image: percona/mongodb_exporter:0.40.0
            name: mongodb-exporter
            ports:
            - containerPort: 9216
            args:
            - "--mongodb.uri"
            - "mongodb://${SEQUOIADB_DDS_CLUSTER_MONITOR_USER}:${SEQUOIADB_DDS_CLUSTER_MONITOR_PASSWORD}@localhost:27017"
            - "--mongodb.global-conn-pool"
            - "--web.listen-address"
            - ":9216"
            - "--collect-all"
            - "--discovering-mode"

        ...
        mongos:
          ...
          expose:
            servicePerPod: true
            exposeType: ClusterIP
          sidecars:
          - image: percona/mongodb_exporter:0.40.0
            name: mongodb-exporter
            ports:
            - containerPort: 9216
            args:
            - "--mongodb.uri"
            - "mongodb://${SEQUOIADB_DDS_CLUSTER_MONITOR_USER}:${SEQUOIADB_DDS_CLUSTER_MONITOR_PASSWORD}@localhost:27017"
            - "--mongodb.global-conn-pool"
            - "--web.listen-address"
            - ":9216"
            - "--collect-all"
            - "--discovering-mode"
    ```

2. 部署 SequoiaDB(DDS) 集群

    ```Bash
    kubectl apply -f deploy/cr.yaml -n <namespace>
    ```

3. 依次开放所有 SequoiaDB(DDS) Pod 的 mongodb exporter 端口号 9216（mongodb operator 默认创建的 service 只开放 27017，Prometheus 连接到 exporter 采集指标会使用这个端口号）

    查看每个节点 Pod 的 service

    ```Bash
    kubectl get service -n <namespace>

    # 示例输出：
    # NAME                      TYPE        CLUSTER-IP       EXTERNAL-IP   PORT(S)     AGE
    # my-db-dds-db-cfg          ClusterIP   None             <none>        27017/TCP   9m42s
    # my-db-dds-db-cfg-0        ClusterIP   10.109.148.77    <none>        27017/TCP   9m42s
    # my-db-dds-db-mongos-0     ClusterIP   10.102.161.105   <none>        27017/TCP   15s
    # my-db-dds-db-rs0          ClusterIP   None             <none>        27017/TCP   9m42s
    # my-db-dds-db-rs0-0        ClusterIP   10.107.155.50    <none>        27017/TCP   9m42s
    ```

    依次修改 my-db-dds-db-cfg-0，my-db-dds-db-mongos-0，my-db-dds-db-rs0-0 的 yaml，增加一个 9216端口

    ```Bash
    kubectl edit service <service-name> -n <namespace>

    # vi 编辑器增加如下内容并保存退出
    # ...
    # spec:
    #   ...
    #   ports:
    #   - name: exporter
    #     port: 9216
    #     targetPort: 9216
    # ...
    ```

    全部修改后验证是否开放端口：

    ```Bash
    kubectl get service -n <namespace>

    # 示例输出：
    # NAME                      TYPE        CLUSTER-IP       EXTERNAL-IP   PORT(S)              AGE
    # my-db-dds-db-cfg          ClusterIP   None             <none>        27017/TCP            9m42s
    # my-db-dds-db-cfg-0        ClusterIP   10.109.148.77    <none>        27017/TCP,9216/TCP   9m42s
    # my-db-dds-db-mongos-0     ClusterIP   10.102.161.105   <none>        27017/TCP,9216/TCP   15s
    # my-db-dds-db-rs0          ClusterIP   None             <none>        27017/TCP            9m42s
    # my-db-dds-db-rs0-0        ClusterIP   10.107.155.50    <none>        27017/TCP,9216/TCP   9m42s
    ```

## 部署 prometheus 并使用 mongo exporter

1. 克隆 [GitHub | kubernetes-prometheus](https://github.com/techiescamp/kubernetes-prometheus) 仓库，包含了在 k8s 上部署 prometheus 需要的配置文件

    ```Bash
    git clone https://github.com/techiescamp/kubernetes-prometheus
    cd kubernetes-prometheus
    ```

2. 创建一个用于监控的命名空间（如果使用其他命名空间如 default 需要修改后续的配置文件中 namespace 配置项）

    ```Bash
    kubectl create namespace monitoring
    ```

3. 创建部署 Prometheus 需要的 RBAC 权限

    ```Bash
    kubectl create -f clusterRole.yaml
    ```

4. 创建一个 configMap 将 Prometheus 配置映射到此 configMap 中，后续可直接更新 config-map.yaml 文件来修改对应配置。

    config-map.yaml 的主要两个配置：

    - `data.prometheus.yaml`：此配置项这是主要的 Prometheus 配置，其中包含所有抓取配置、服务发现详细信息、存储位置、数据保留配置等）
    - `data.prometheus.rules`：此配置项包含所有 Prometheus 报警规则

    修改 `config-map.yaml` 增加 mongodb exporter 的配置

    ```YAML
    ...
    data:
      ...
      prometheus.yml: |-
        ...
        scrape_configs:
          - job_name: 'mongos-0-exporter'
            static_configs:
            - targets: ['my-db-dds-db-mongos-0.default.svc.cluster.local:9216']
          - job_name: 'rs0-0-exporter'
            static_configs:
            - targets: ['my-db-dds-db-rs0-0.default.svc.cluster.local:9216']
          - job_name: 'cfg-0-exporter'
            static_configs:
            - targets: ['my-db-dds-db-cfg-0.default.svc.cluster.local:9216']
    ```

    创建 config-map

    ```Bash
    kubectl create -f config-map.yaml
    ```

5. 创建一个 Deployment 资源部署 prometheus

    ```Bash
    kubectl create -f prometheus-deployment.yaml
    ```

6. 查看部署情况

    ```Bash
    kubectl get deployments --namespace monitoring

    # 示例输出：
    # NAME                    READY   UP-TO-DATE   AVAILABLE   AGE
    # prometheus-deployment   1/1     1            1           13s
    ```

7. 通过外部访问 Prometheus 仪表盘

    方法一：临时将 prometheus pod 端口映射到宿主机端口上（处于前台会占用一个 shell 窗口）

    ```Bash
    # 获取 pod 名
    kubectl get pods --namespace=monitoring

    # 示例输出：
    # NAME                                     READY   STATUS    RESTARTS   AGE
    # prometheus-deployment-6d47bcd474-fkp45   1/1     Running   0          5m47s

    # 执行如下命令后可通过浏览器访问 http://localhost:8080
    kubectl port-forward prometheus-deployment-6d47bcd474-fkp45 8080:9090 -n monitoring
    ```

    方法二：创建一个 NodePort 类型的 service 用于暴露端口

    ```Bash
    kubectl create -f prometheus-service.yaml --namespace=monitoring
    ```

    后续浏览器访问任何一个 k8s 节点的 30000 端口即可访问 prometheus web ui

## 部署 grafana 并连接到 prometheus

1. 创建一个 `grafana.yaml` 文件，写入如下内容：

    ```YAML
    ---
    apiVersion: v1
    kind: PersistentVolumeClaim
    metadata:
      name: grafana-pvc
    spec:
      accessModes:
        - ReadWriteOnce
      resources:
        requests:
          storage: 1Gi
    ---
    apiVersion: apps/v1
    kind: Deployment
    metadata:
      labels:
        app: grafana
      name: grafana
    spec:
      selector:
        matchLabels:
          app: grafana
      template:
        metadata:
          labels:
            app: grafana
        spec:
          securityContext:
            fsGroup: 472
            supplementalGroups:
              - 0
          containers:
            - name: grafana
              image: grafana/grafana:latest
              imagePullPolicy: IfNotPresent
              ports:
                - containerPort: 3000
                  name: http-grafana
                  protocol: TCP
              readinessProbe:
                failureThreshold: 3
                httpGet:
                  path: /robots.txt
                  port: 3000
                  scheme: HTTP
                initialDelaySeconds: 10
                periodSeconds: 30
                successThreshold: 1
                timeoutSeconds: 2
              livenessProbe:
                failureThreshold: 3
                initialDelaySeconds: 30
                periodSeconds: 10
                successThreshold: 1
                tcpSocket:
                  port: 3000
                timeoutSeconds: 1
              resources:
                requests:
                  cpu: 250m
                  memory: 750Mi
              volumeMounts:
                - mountPath: /var/lib/grafana
                  name: grafana-pv
          volumes:
            - name: grafana-pv
              persistentVolumeClaim:
                claimName: grafana-pvc
    ---
    apiVersion: v1
    kind: Service
    metadata:
      name: grafana
    spec:
      ports:
        - port: 3000
          protocol: TCP
          targetPort: http-grafana
      selector:
        app: grafana
      sessionAffinity: None
      type: LoadBalancer
    ```

    执行部署

    ```Bash
    kubectl apply -f grafana.yaml --namespace monitoring
    ```

2. 浏览器访问任何一个 k8s 节点的 3000 端口即可访问 grafana web ui，默认用户密码为 admin，admin
3. grafana 添加数据源连接到 prometheus

    ![添加数据源图][grafana-add-data-source]

    填入 prometheus 在 k8s 上暴露的地址：`http://prometheus-service.monitoring.svc.cluster.local:8080`

    点击最下面的 save&test 按钮

    ![保存连接图][grafana-build-dashborad]

4. 构建仪表盘

    ![构建仪表盘图][grafana-connect-prometheus]

[^_^]: 本文使用的链接
[grafana-add-data-source]:../images/grafana-add-data-source.png
[grafana-build-dashborad]:../images/grafana-connect-prometheus.png
[grafana-connect-prometheus]:../images/grafana-build-dashborad.png
