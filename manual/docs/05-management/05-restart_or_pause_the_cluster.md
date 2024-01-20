# 重启集群

在某些外部情况下，可能需要暂时关闭群集，然后再重新启动。

为此，`deploy/cr.yaml` 文件包含一个特殊的配置 `spec.pause`。将其设置为 `true`可优雅地停止群集：

```YAML
spec:
  .......
  pause: true
```

要在群集关闭后启动群集，只需将 `spec.pause` 键还原为 `false`。
