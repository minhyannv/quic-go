# quic-go demo (HTTP/3 server + client)

一个最小可运行的 QUIC / HTTP/3 示例：启动一个 HTTP/3 服务端，并用 HTTP/3 客户端请求 `/quic`，返回一个随机 UUID。

# QUIC 是什么？

QUIC（Quick UDP Internet Connections）是 Google 在 2012 年提出，后由 IETF 标准化的现代网络传输协议。它现在是 HTTP/3 的底层传输协议。

## 依赖

- **Go >= 1.22**
- 依赖库见 `go.mod`（核心：`github.com/quic-go/quic-go`）

## 生成证书

服务端需要 TLS 证书与私钥，默认读取当前目录下：

- `./cert.pem`
- `./priv.key`

仓库内提供了脚本：

```bash
./generate_key.sh
```

如果你想用别的文件名，可以在启动 server 时用 `-cert` / `-key` 指定。

## 启动服务端

```bash
go run . -mode=server -addr=:8888 -cert=./cert.pem -key=./priv.key
```

服务端会监听 UDP `:8888`，并提供：

- `https://127.0.0.1:8888/quic`

## 启动客户端

```bash
go run . -mode=client -url=https://127.0.0.1:8888/quic -attempts=3 -timeout=2s
```

你会看到类似输出：

- `收到返回值 <uuid>`

> 这个 demo 为了方便本地自签名证书测试，客户端设置了 `InsecureSkipVerify: true`。不要在生产环境这么用。

## 输出 qlog（可选）

本项目把 `-qlogdir` 映射到环境变量 `QLOGDIR`，用于让 `quic-go` 写 qlog 文件：

```bash
go run . -mode=client -qlogdir=./qlogs
```

或：

```bash
go run . -mode=server -qlogdir=./qlogs
```



