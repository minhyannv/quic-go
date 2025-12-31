# quic-go demo (HTTP/3 server + client)

一个最小可运行的 QUIC / HTTP/3 示例：启动一个 HTTP/3 服务端，并用 HTTP/3 客户端请求 `/quic`，返回一个随机 UUID。

# QUIC 是什么？

QUIC（Quick UDP Internet Connections）是 Google 在 2012 年提出，后由 IETF 标准化的现代网络传输协议。它现在是 HTTP/3 的底层传输协议。

## 依赖

- **Go >= 1.22**
- 依赖库见 `go.mod`（核心：`github.com/quic-go/quic-go`）

## 生成证书

仓库内提供了脚本，生成 CA / 服务端 / 客户端证书：

```bash
./generate_certs.sh
```

生成产物默认在 `./certs/` 下：

- `ca.crt` / `ca.key`
- `server.crt` / `server.key`
- `client.crt` / `client.key`

## 启动服务端（HTTP/3 + TLS）

```bash
go run . \
  -mode=server \
  -addr=:8888 \
  -cert=./certs/server.crt \
  -key=./certs/server.key \
  -ca=./certs/ca.crt \
  -mtls=false \
  -qlogdir=
```

服务端会监听 UDP `:8888`，并提供：

- `https://127.0.0.1:8888/quic`

## 启动客户端（HTTP/3 + TLS）

```bash
go run . \
  -mode=client \
  -url=https://127.0.0.1:8888/quic \
  -attempts=3 \
  -timeout=2s \
  -ca=./certs/ca.crt \
  -insecure=false \
  -mtls=false \
  -client-cert=./certs/client.crt \
  -client-key=./certs/client.key \
  -qlogdir=
```

你会看到类似输出：

- `收到返回值 <uuid>`

> 这 3 种模式都是 HTTP/3(TLS 1.3)；区别只在于客户端是否验证服务端证书，以及是否启用 mTLS。

## 三种模式（命令含全部参数，可直接复制）

执行前先生成证书：

```bash
./generate_certs.sh
```

### 模式 1：服务端 TLS + 客户端跳过验证（仅调试）

服务端正常启 TLS；客户端用 `-insecure=true` 跳过服务端证书校验（不要在生产环境这么用）。

```bash
go run . \
  -mode=server \
  -addr=:8888 \
  -cert=./certs/server.crt \
  -key=./certs/server.key \
  -ca=./certs/ca.crt \
  -mtls=false \
  -qlogdir=
```

```bash
go run . \
  -mode=client \
  -url=https://127.0.0.1:8888/quic \
  -attempts=3 \
  -timeout=2s \
  -ca=./certs/ca.crt \
  -insecure=true \
  -mtls=false \
  -client-cert=./certs/client.crt \
  -client-key=./certs/client.key \
  -qlogdir=
```

### 模式 2：服务端 TLS + 客户端验证 CA（推荐默认）

客户端用 `-ca=./certs/ca.crt` 校验服务端证书（推荐）。

```bash
go run . \
  -mode=server \
  -addr=:8888 \
  -cert=./certs/server.crt \
  -key=./certs/server.key \
  -ca=./certs/ca.crt \
  -mtls=false \
  -qlogdir=
```

```bash
go run . \
  -mode=client \
  -url=https://127.0.0.1:8888/quic \
  -attempts=3 \
  -timeout=2s \
  -ca=./certs/ca.crt \
  -insecure=false \
  -mtls=false \
  -client-cert=./certs/client.crt \
  -client-key=./certs/client.key \
  -qlogdir=
```

### 模式 3：mTLS（双向认证）

服务端开启 `-mtls=true` 并用 `-ca` 校验客户端证书；客户端开启 `-mtls=true` 并配置 `-client-cert/-client-key`。

```bash
go run . \
  -mode=server \
  -addr=:8888 \
  -cert=./certs/server.crt \
  -key=./certs/server.key \
  -ca=./certs/ca.crt \
  -mtls=true \
  -qlogdir=
```

```bash
go run . \
  -mode=client \
  -url=https://127.0.0.1:8888/quic \
  -attempts=3 \
  -timeout=2s \
  -ca=./certs/ca.crt \
  -insecure=false \
  -mtls=true \
  -client-cert=./certs/client.crt \
  -client-key=./certs/client.key \
  -qlogdir=
```

## 常用参数

- **服务端**
    - `-addr`: 监听地址（UDP），默认 `:8888`
    - `-cert` / `-key`: 服务端证书与私钥
    - `-mtls`: 开启双向认证
    - `-ca`: mTLS 模式下用于校验客户端证书的 CA
- **客户端**
    - `-url`: 请求 URL
    - `-ca`: 用于校验服务端证书的 CA
    - `-mtls`: 开启双向认证（发送客户端证书）
    - `-client-cert` / `-client-key`: 客户端证书与私钥（mTLS）
    - `-insecure`: 跳过服务端证书校验（仅调试）