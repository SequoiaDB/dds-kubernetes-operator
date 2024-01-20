# 静态数据加密

 SequoiaDB(DDS) 默认下不启用静态数据加密，可通过如下的操作开启静态数据加密功能：

- 创建密钥，密钥必须是 base64 编码的 32 个字符的字符串

  ```Bash
  openssl rand -base64 32 > key.file
  ```

- 使用 base64 编码密钥

  ```Bash
  cat key.file | base64 --wrap=0
  ```

- 创建存储密钥 secret 的 yaml 文件

  ```YAML
  apiVersion: v1
  data:
    encryption-key: < base64 编码后的字符串>
  kind: Secret
  metadata:
    name: <secret 名称>
  ```

- 创建 secret

  ```Bash
  kubectl apply -f <secret file> -n <namespace>
  ```

- 在 `cr.yaml` 中指定 sercet

  ```YAML
  secrets:
    ...
    encryptionKey: <secret 名称>
  ```

  如果存储密钥的 Secret 不存在，则 operator 将自动创建一个

- 在 `cr.yaml` 中开启静态数据加密，可在 `replsets.configuration`、`replsets.nonvoting.configuration`、`sharding.configsvrReplSet.configuration` 中分别配置：
  - `enableEncryption`：是否开启静态数据加密，默认为 false
  - `encryptionCipherMode`：加密模式，支持如下类型
    - `SM4-CBC`，国密算法，为默认值
    - `AES256-CBC`
    - `AES256-GCM`

  ```YAML
  ...
  configuration: |
    ...
    security:
      enableEncryption: true
      encryptionCipherMode: "SM4-CBC"
      ...
  ```

  应用 `cr.yaml` 使配置生效

  ```Bash
  kubectl deploy -f deploy/cr.yaml
  ```