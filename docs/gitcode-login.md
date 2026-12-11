# GitCode 登录

登录页提供“使用 GitCode 登录”。同事点击后转到 GitCode 授权，同意后回到 Multica，以 GitCode 资料里的邮箱作为账号登录。服务端在 `/api/config` 的 `gitcode_client_id` 字段里提供 GitCode 应用的编号，这个字段有值时登录页显示这个按钮。邮箱验证码登录照常可用，Google 登录按钮在配置了 Google 登录时显示。

登录是一次 OAuth 2.0 授权码流程。浏览器带着应用编号（`client_id`）、回调地址（`redirect_uri`）、授权类型 `code`（`response_type`）、授权范围 `user_info` 和一段状态数据（`state`）跳到 `https://gitcode.com/oauth/authorize`。同事同意授权后，GitCode 带着授权码回到网页的 `/auth/callback`。回调页根据状态数据里的 `provider:gitcode` 认出这次登录来自 GitCode，调用 `POST /api/auth/gitcode`，请求体里是授权码和回调地址。服务端用授权码向 GitCode 换取访问令牌，用令牌读取用户的资料，再按资料里的邮箱找到或新建账号，最后签发登录凭证。

回调地址是网页地址加 `/auth/callback`。它由网页在每次登录时生成，随登录请求交给服务端；服务端不保存回调地址的配置，请求里没有回调地址时接口返回 400。一个部署的网页地址是 `http://multica.example.com:3001` 时，在 GitCode 应用里登记的回调地址就是 `http://multica.example.com:3001/auth/callback`。

`multica login` 打开的也是这个登录页，状态数据里带着命令行的回调地址。用 GitCode 登录成功后，回调页把登录凭证交还给命令行。

## 账号规则

Multica 用邮箱标识账号，所以 GitCode 资料里的邮箱必须已经公开。资料里没有邮箱时登录被拒绝，页面提示“你的 GitCode 账号未设置公开邮箱。请先到 GitCode 个人设置中填写公开邮箱，然后重新登录。”

邮箱还没有账号时，服务端新建账号，姓名和头像取自 GitCode 资料，资料里没有姓名时用登录名。能否新建账号与邮箱验证码登录相同，由 `ALLOW_SIGNUP`、`ALLOWED_EMAILS`、`ALLOWED_EMAIL_DOMAINS` 和待接受的邀请决定。邮箱已有账号时进入这个账号，看到原来的工作区；这个账号的姓名还是默认值（邮箱里 @ 前面的部分）或者还没有头像时，用 GitCode 资料补上。被临时停用的账号不能通过 GitCode 登录。

## 配置与监控

GitCode 登录由两个环境变量控制。它们写在部署目录的 `.env` 里，由 `docker-compose.selfhost.yml` 传给服务端容器。

```dotenv
GITCODE_CLIENT_ID=<GitCode 应用的 Client ID>
GITCODE_CLIENT_SECRET=<GitCode 应用的 Client Secret>
```

`GITCODE_CLIENT_ID` 有值时登录页显示 GitCode 按钮，它同时用于生成跳转到 GitCode 的地址。`GITCODE_CLIENT_SECRET` 只在服务端使用：换取令牌时，应用编号和授权码放在请求的查询串里，应用密钥放在请求体里。两个值没有配置齐全时，登录接口以 403 拒绝请求，错误码是 `gitcode_login_not_configured`。

修改这两个值后，在部署目录执行下面的命令重新创建服务端容器。

```bash
docker compose -f docker-compose.selfhost.yml up -d backend
```

每次通过 GitCode 登录成功，服务端记录一条 `user logged in via gitcode` 日志，带用户编号和邮箱。换取令牌失败、读取用户资料失败时各记录一条错误日志，带 GitCode 返回的状态码和响应正文。`/api/auth/gitcode` 与 `/api/auth/google` 共用同一个访问频率限制。

## 上线验证与回滚

上线前确认两个配置值与 GitCode 应用一致，并且应用登记的回调地址里有本环境的网页地址加 `/auth/callback`。

上线后在浏览器里依次验证：登录页显示“使用 GitCode 登录”；用一个新邮箱登录后进入工作区，账号的邮箱、姓名和头像与 GitCode 上的一致；用一个已有账号的邮箱登录后进入原来的工作区；用一个没有公开邮箱的 GitCode 账号登录时看到上面引用的提示。再在一台装有 CLI 的机器上执行 `multica login`，用 GitCode 完成登录，确认命令行收到登录凭证。

GitCode 登录不涉及数据库结构的变更。回退时清空 `.env` 里的 `GITCODE_CLIENT_ID` 和 `GITCODE_CLIENT_SECRET`，重新创建服务端容器，登录页随即不再提供 GitCode 登录。通过 GitCode 登录创建的账号保留，它们与其他账号一样以邮箱标识。
