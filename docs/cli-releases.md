# CLI 的发布与安装

Multica 的 CLI（`multica` 命令，daemon 也在同一个程序里）以 GitHub Release 的形式发布在 Multica 代码所在的仓库里。一个部署从哪个仓库取 CLI，由环境变量 `MULTICA_RELEASE_REPO` 决定。服务端通过 `/api/config` 的 `release_repo` 字段把仓库名提供给网页和 CLI；网页上的安装命令、下载页、运行时页面的升级提示、`multica update` 和 daemon 的自动升级都从这个字段取仓库名，网页和 CLI 的代码里没有写死的仓库地址。

## 安装

运行时页面的“添加机器”对话框和 CLI 介绍页给出安装命令。命令从仓库 `main` 分支的 `scripts/` 目录取安装脚本，并用环境变量 `MULTICA_RELEASE_REPO` 告诉脚本到哪个仓库取安装包。

macOS 和 Linux：

```bash
curl -fsSL https://raw.githubusercontent.com/<账号/仓库>/main/scripts/install.sh | MULTICA_RELEASE_REPO=<账号/仓库> bash
```

Windows（PowerShell）：

```powershell
$env:MULTICA_RELEASE_REPO='<账号/仓库>'; irm https://raw.githubusercontent.com/<账号/仓库>/main/scripts/install.ps1 | iex
```

安装脚本向 GitHub 查询这个仓库的最新版本，也就是 `releases/latest` 指向的 Release；然后下载与当前操作系统和架构对应的安装包 `multica-cli-<版本>-<系统>-<架构>`，把 `multica` 放进可执行文件目录。没有设置 `MULTICA_RELEASE_REPO` 时，脚本打印用法并以非零状态退出。

## 连接到部署

安装后执行运行时页面给出的连接命令，两个地址由页面按本部署的配置生成：

```bash
multica setup self-host --server-url <接口地址> --app-url <网页地址>
```

这条命令确认服务端可以访问后保存连接地址，打开浏览器让同事登录；登录完成后启动 daemon，这台机器随即作为一台运行时出现在运行时页面上。

目标机器上没有浏览器时，展开“添加机器”对话框里的“那台机器打不开浏览器？”，按其中的四条命令操作：

```bash
multica config set server_url <接口地址>
multica config set app_url <网页地址>
multica login --token <个人访问令牌>
multica daemon start
```

个人访问令牌由同事本人在网页的设置里创建（API Token）。

## 下载页与升级

下载页提供 CLI 的版本号、六个安装包和安装命令。安装包覆盖 macOS、Linux、Windows，每个系统各有 amd64 和 arm64 两种架构。版本号和安装包的链接取自该仓库的 Release，页面上的“所有版本”链接指向该仓库的 Release 列表。

仓库发布新版本后，在装有 CLI 的机器上执行：

```bash
multica update
```

`multica update` 先向连接的服务端读取仓库名，再向 GitHub 查询这个仓库的最新版本。最新版本与当前版本相同时提示已是最新；不同时下载与当前平台对应的安装包，用 Release 里的 `checksums.txt` 校验后替换当前的 `multica`。

运行时页面的升级提示和 daemon 的自动升级只比较由三段数字组成的版本号，例如 `1.0.1`。版本号不是三段数字时（例如从源码构建的 CLI），这两处既不提示升级也不自动升级，CLI 的升级通过 `multica update` 完成。

## 配置与监控

`MULTICA_RELEASE_REPO` 是必填项，格式是 GitHub 的“账号/仓库”，填写发布 CLI 安装包的仓库。每个部署都在部署目录的 `.env` 里填写：

```dotenv
MULTICA_RELEASE_REPO=<账号/仓库>
```

服务端在 `/api/config` 里提供这个值，修改后执行下面的命令重新创建服务端容器。网页在打开时读取 `/api/config`，CLI 在执行 `multica update` 时读取。

```bash
docker compose -f docker-compose.selfhost.yml up -d backend
```

用安装脚本带服务器一起安装时（`bash -s -- --with-server`，Windows 上是 `MULTICA_MODE=with-server`），脚本把安装命令带来的 `MULTICA_RELEASE_REPO` 写进它生成的 `.env`。部署目录里已经有 `.env` 时，脚本沿用这个文件里的值。

安装脚本和安装包来自同一个仓库：脚本取自它的 `main` 分支，安装包取自它的 Release。改用另一个仓库时，它的 `main` 分支上要有 `scripts/install.sh` 和 `scripts/install.ps1`，它的 Release 里要有六个安装包和 `checksums.txt`。

发布流程同时构建服务端和网页的镜像。部署在 `.env` 里用下面三项选择镜像：

```dotenv
MULTICA_BACKEND_IMAGE=ghcr.io/<账号>/multica-backend
MULTICA_WEB_IMAGE=ghcr.io/<账号>/multica-web
MULTICA_IMAGE_TAG=<版本标签>
```

部署主机以匿名方式拉取镜像，所以这两个镜像包在 GitHub 上的可见性必须是公开。镜像包的可见性在它的 Package settings 页面里查看和修改。下面这条命令在一台没有登录 GitHub 的机器上执行，能输出镜像的清单就说明可以匿名拉取：

```bash
docker manifest inspect ghcr.io/<账号>/multica-backend:<版本标签>
```

## 发布流程

版本标签触发发布。在 `main` 分支的一个提交上创建并推送版本标签后，`.github/workflows/release.yml` 自动运行。

版本标签的格式是 `v<主版本>.<次版本>.<修订号>`，例如 `v1.0.0`。版本号从 `v1.0.0` 起，每一版都比前一版大，并且始终高于官方仓库 `multica-ai/multica` 的最新版本。

这样编版本号有两个原因。电脑上已经装有官方 CLI 时，Windows 的安装脚本只有在最新发布的版本号大于已安装的版本号时，才把它换成本仓库的 CLI。运行时页面的“更新”按钮和 daemon 的自动升级只对三段数字的版本号生效。

一个标签同时是 Git 标签和镜像的标签；去掉开头的 `v` 之后是 CLI 的版本号，也就是 `multica version` 打印的值。

工作流分三步：

1. 检查：运行服务端的测试和依赖漏洞扫描（`govulncheck`）。
2. 发布 CLI：为 macOS、Windows、Linux 的两种架构构建 CLI，生成六个安装包和 `checksums.txt`，发布到该标签对应的 GitHub Release，并把这个 Release 标记为仓库的最新版本。
3. 构建镜像：构建 `multica-backend` 和 `multica-web`，每个镜像都包含 linux/amd64 和 linux/arm64，推送到 `ghcr.io/<账号>/`。

安装脚本、`multica update` 和下载页都通过仓库的最新版本找到安装包。一次发布以工作流三步全部成功为准，任何一步失败时这个版本不用于部署。漏洞扫描失败时的处理见 `.github/RELEASING.md`。

## 上线验证与回滚

一次发布在用于部署之前，确认下面几项：

- 该版本标签的 Release 页面上有六个安装包和 `checksums.txt`。
- 在一台没有登录 GitHub 的机器上，两个镜像都能用 `docker manifest inspect` 读取，清单里有 amd64 和 arm64 两种架构。
- 在一台目标机器上执行页面上的安装命令后，`multica version` 打印的版本与 Release 的版本一致。
- 执行连接命令并登录后，运行时页面上这台机器在线；把一个任务派给绑定在这台运行时上的智能体，任务被领取并完成。

升级一个部署时，把 `.env` 里的 `MULTICA_IMAGE_TAG` 改成新的版本标签，然后在部署目录执行：

```bash
docker compose -f docker-compose.selfhost.yml pull backend frontend
docker compose -f docker-compose.selfhost.yml up -d
```

回滚时把 `MULTICA_IMAGE_TAG` 改回上一个版本标签，再执行同样的两条命令。回滚更换的只是镜像：迁移在服务端启动时自动执行（见 `SELF_HOSTING.md`），而且只执行向上的迁移，两个版本之间有数据库迁移时，数据库结构保留为新版本的结构，旧版本的服务端运行在它上面。

已经安装的 CLI 需要回到旧版本时，从 Release 页面下载该版本的安装包，用 `checksums.txt` 校验后替换 `multica`。
