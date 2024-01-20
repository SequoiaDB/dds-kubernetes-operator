# dds-operator-doc
SequoiaDB DDS Operator 文档，依赖 MarkDown 文档源文件和 mkdocs 工具 ，用于生成 SequoiaDB DDS Operator 用户手册。

仓库包含以下内容：
- `docs/`: MD 文件目录，按章节存放文档源文件
- `mkdocs.yml`: mkdocs 工具配置文件

## 构建流程

### 1. 本地获取代码工程
```bash
> git clone http://gitlab.sequoiadb.com/sequoiadb/sequoiadb-dds-kubernetes-operator.git
```

### 2. 新增或修改文档源文件

#### 新增文档
在 docs 目录下按章节新增对应 MD 文件
```
docs
├── 01-introduction.md
├── 02-getting-start
│   ├── ...
│   ├── 02-connection-dds.md
```

按照目录层级结构，在 nav 标签下，调整 `mkdocs.yml` 中的章节目录格式
```
nav: # nav 导航标签决定整个文档的目录结构
  - <文档标题>
      - <MD文件相对路径>
      - <文档子标题> 
        - <MD文件相对路径>
```

举例：
```
nav:
  - 简介:
    -  01-introduction.md
  - 快速入门指南:
    - 快速安装:
        - 02-getting-start/01-quick-install/01-kubectl_install.md
        - 02-getting-start/01-quick-install/02-helm_install.md
```

#### 修改文档
修改 MD 文件内容即可，无需调整 `mkdocs.yml` 配置文件

### 3. 容器化构建
DDS 用户手册采取容器化构建的方式，依赖[dds-doc-builder](http://gitlab.sequoiadb.com/sequoiadb/dds-doc-builder)镜像

#### 获取 dds-doc-builder 镜像
```bash
> docker pull <镜像仓库地址>/sequoiadb/dds-doc-builder:<builder镜像tag>
> docker tag 
   <镜像仓库地址>/sequoiadb/dds-doc-builder:<builder镜像tag>
   sequoiadb/dds-doc-builder:<builder镜像tag>
```

#### 启动容器

```bash
> docker container run [-u <uid>:<gid>]
    -v <dds-operator-doc项目本地绝对路径>:<dds-operator-doc项目容器映射绝对路径> 
    sequoiadb/dds-doc-builder:<builder镜像tag> 
    python3 build.py <dds-operator-doc项目容器映射绝对路径>/manual
```
> <dds-operator-doc项目容器映射绝对路径> 是容器内路径，可以任意指定

使用 `root 用户` 获取项目和 `非 root 用户` 获取项目，在启动容器的命令上有所区别

##### root 用户获取 dds-operator-doc 项目

举例：使用 root 用户获取的 dds-operator-doc 项目后，执行启动容器命令
```bash
> docker container run 
    -v /opt/src/sequoiadb-dds-kubernetes-operator:/usr/src/dds-operator 
    sequoiadb/dds-doc-builder:0.2.0
    python3 build.py /usr/src/dds-operator/manual
```

##### 非 root 用户获取 dds-operator-doc 项目
容器内默认使用 root 用户执行操作，但 dds-operator-doc 项目属于非 root 用户，会使得启动容器执行命令报错，且残留的文件属于 root 用户，无法正常清理，因此**启动容器时，需要使用 -u 指定所属用户 uid 和 gid**

举例：使用 sdbadmin 用户获取的 dds-operator-doc 项目后，执行启动容器命令
```bash
# 使用 id 命令获取 sdbadmin 用户的 uid 和 gid
> id sdbadmin
uid=1001(sdbadmin) gid=1001(sdbadmin_group) groups=1001(sdbadmin_group),998(docker)

 # 使用 -u 指定 sdbadmin 用户的 uid 和 gid
> docker container run -u 1001:1001
    -v /opt/src/sequoiadb-dds-kubernetes-operator:/usr/src/dds-operator 
    sequoiadb/dds-operator-doc-builder:0.2.0
    python3 build.py /usr/src/dds-operator/manual
```

### 4. 获取用户手册 PDF 文档
构建完成后，在当前目录下，将会生成 site/ 目录，目录下包含 PDF 格式的用户手册。
```
docs
├── site
│   ├── sequoiadb-dds-operator-<版本号>.pdf
```
> 其中，版本号由 sequoiadb-dds-kubernetes-operator 项目的最新 tag 生成，版本发布前，需在项目最新提交上构建 tag (例如：r3.4.4) 
