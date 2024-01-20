# 仲裁者和无投票节点

 SequoiaDB(DDS) 复制模型基于选举，当复制集的节点选择哪个节点成为主节点时，就会进行复制。

 选举的需要会影响集群中节点数量的选择。正因为选举的存在所以要避免偶数个节点，而且选举至少要有 3 个、最多不超过 7 个参与节点。

 不过，有时适合选举的节点数与存储数据所需的节点数之间会出现矛盾。解决这一矛盾的方法有两种：

- 增加仲裁节点，它们参与选举，但不存储数据、
- 增加非投票节点，这些节点可以存储数据，但不参与选举。

## 添加仲裁节点(arbiter)

 通常情况下，每个节点都存储一份完整的数据副本，但为了减少磁盘 IO 和数据库使用的空间，也可能会增加一个仲裁节点。仲裁节点不能成为主节点，也没有完整的数据副本。仲裁节点有一票选举权，可以让参与选举的成员数量变为奇数。仲裁节点不需要持久卷。

 如果需要，SequoiaDB(DDS) 可以创建复制集仲裁节点。该功能可在 `deploy/cr.yaml` 文件的 Replica Set 部分进行配置：

- 将 `arbiter.enabled` 选项设为 `true` 以允许使用仲裁节点实例、
- 使用 `arbiter.size` 选项设置所需的仲裁节点实例数量。

 例如，`deploy/cr.yaml` 中的以下配置将创建一个包含 4 个数据实例和 1 个仲裁器的群集：

```YAML
....
replsets:
  ....
  size: 4
  ....
  arbiter:
    enabled: true
    size: 1
    ....
```

其他选项的说明请参见[自定义资源选项](https://ujyczvcfvj.feishu.cn/docx/STKCdaq9DofrWUxSSYQcAhfTnBh#DFWZd6DV8ooUTExp46ocQlT3npd)，参考其中的 `replsets.arbiter` 部分。

## 添加无表决权节点(non-voting)

 无表决权成员是指不参与投票过程的复制集节点。如果节点数超过 7 个，或者边缘位置有一个显然不应参与投票的节点，则需要使用此功能。

无表决权节点(non-voting)支持处于技术预览状态，不建议用于生产环境。

 SequoiaDB(DDS) 能够在 `deploy/cr.yaml` 文件的 Replica Set 部分配置无表决权的节点：

- 将 `nonvoting.enabled` 选项设为 `true`，以允许无表决权实例
- 使用 `nonvoting.size` 选项设置所需的无表决权实例数量

 例如，`deploy/cr.yaml` 中的以下配置将创建一个包含 3 个数据实例和 1 个无表决权实例的群集：

```YAML
....
replsets:
  ....
  size: 3
  ....
  nonvoting:
    enabled: true
    size: 1
    ....
```