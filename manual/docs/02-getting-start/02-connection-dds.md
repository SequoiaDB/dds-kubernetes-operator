# 连接到 dds

连接之前部署的 SequoiaDB(DDS) 需要构建连接 URI 字符串，它包括管理用户的凭据，这些凭据存储在 Secrets 对象中。具体操作如下：

1. 列出 Secrets 对象

   Secrets 对象名称格式为 `<cluster_name>-secrets`，默认为 `my-cluster-name-secrets`

   ```Bash
   kubectl get secrets -n <namespace>
   ```

2. 从 Sercets 对象中获取管理员用户凭据

   - 获取用户名。默认为 `databaseAdmin`

      ```Bash
      kubectl get secret <secret-name> -n <namespace> -o yaml -o jsonpath='{.data.SEQUOIADB_DDS_DATABASE_ADMIN_USER}' | base64 --decode | tr '\n' ' ' && echo " "
      ```

   - 获取密码

      ```Plaintext
      kubectl get secret <secret-name> -n <namespace> -o yaml -o jsonpath='{.data.SEQUOIADB_DDS_DATABASE_ADMIN_PASSWORD}' | base64 --decode | tr '\n' ' ' && echo " "
      ```

3. 启动一个 SequoaiDB(DDS)  客户端 pod

   ```Bash
   kubectl -n <namespace> run -i --rm --tty dds-client --image=sequoiadb/sequoiadb-dds:latest --restart=Never -- bash -il
   ```

4. 连接到 SequoaiDB(DDS) 的 `router`

   ```Plaintext
   mongosh "mongodb://databaseAdmin:<databaseAdminPassword>@<cluster-name>-mongos.<namespace>.svc.cluster.local/admin?ssl=false"
   ```

5. 连接到 SequoaiDB(DDS) 的副本集

   ```Plaintext
   mongosh  "mongodb://databaseAdmin:<databaseAdminPassword>@<cluster-name>-rs0.<namespace>.svc.cluster.local/admin?replicaSet=rs0&ssl=false"
   ```

6. 插入数据

   ```Plaintext
   admin> for (var i = 1; i <= 50; i++) {   db.test.insertOne( { x : i } )}
   ```

7. 查询数据

   ```Plaintext
   admin> db.test.find()
   ```