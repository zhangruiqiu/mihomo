# mihomo（Android/ARM64 瘦身 eBPF 自建版）

面向 Android/ARM64（如 BoxProxy）的个人自建 [MetaCubeX/mihomo](https://github.com/MetaCubeX/mihomo) 核心。在官方 `Alpha` 基础上集成外置 eBPF 透明代理（`CHIZI-0618/sing-ebpf`）、`x365` / `miu` / `ninja` 协议支持以及 Bettbox 移动端性能与省电补丁，并裁剪掉手机端不需要的虚拟组网模块。

> **免责声明**：本项目为个人自建分支。使用本仓库产物遇到问题请在本仓库提交 Issue，勿向上游 `MetaCubeX/mihomo`、`TanakaLun/mihomo`、`CHIZI-0618/sing-ebpf`、`AirportR/mihomo` 或 `appshubcc/Bettbox` 反馈。

---

## 核心特性

- **外置 eBPF 透明代理**：基于 `TanakaLun/mihomo` 路线接入 `github.com/CHIZI-0618/sing-ebpf`（`v0.1.0-beta.3`），支持 Android `cgroup v2` 本机透明代理与热点共享流量拦截。
- **官方最新底座**：同步至 `MetaCubeX/mihomo` `Alpha`（`v1.19.35` / `af0c8cd6`）。
- **扩展协议支持**：保留 `x365`、`miu`、`ninja`（已移除 `iwan`）。
- **移动端核心优化**：合入 Bettbox `v1.20.3` / `v1.20.4` 独立可用核心补丁（自适应 4KB/32KB 转发缓冲、FakeIP 每秒批量落盘、256 条有界 TLS/uTLS 会话缓存、VMess WS 控制帧校验、Fallback 首活节点补全、空闲连接回收等）。
- **轻量瘦身与省电取舍**：
  - 编译裁剪 `EasyTier` / `ZeroTier` / `Tailscale`（`-tags "with_gvisor with_ebpf no_easytier no_zerotier no_tailscale"`），体积缩减约 28%~30%。
  - **不启用 `with_low_memory`**：16 KiB 缓冲会导致系统调用翻倍、每 GiB CPU 耗时增加，在手机上更费电。
  - **不包含 `Smart` 策略组与 `iwan` 协议**，保持核心精简。

---

## 下载与手机端部署（BoxProxy）

在 [Releases](https://github.com/zhangruiqiu/mihomo/releases) 下载 `mihomo-android-arm64-*-slim-ebpf.gz`，传到手机 `/data/local/tmp/` 后以 root 执行（替换前先停止 BoxProxy 核心）：

```bash
cd /data/local/tmp
gzip -d mihomo-android-arm64-*.gz
cp /data/user/0/com.boxproxy.box/files/box/bin/mihomo /data/local/tmp/mihomo-old.bak
cp mihomo-android-arm64-* /data/user/0/com.boxproxy.box/files/box/bin/mihomo
chown root:net_admin /data/user/0/com.boxproxy.box/files/box/bin/mihomo
chmod 6755 /data/user/0/com.boxproxy.box/files/box/bin/mihomo
```

> 权限说明：`chown root:net_admin` 与 `chmod 6755`（setgid）均不可省略。运行 eBPF 需满足 root（`CAP_BPF` + `CAP_NET_ADMIN`）与 `cgroup v2`。

---

## eBPF 配置说明（重要）

外置 `sing-ebpf` 已移除旧版顶层 `mode` 与 `bypass-rule-set` 字段，遇到旧键名会在启动校验时直接报错。请改用 `local:` / `shared:` 作用域写法（完整文档见 [docs/ebpf-inbound.md](docs/ebpf-inbound.md)）：

```yaml
listeners:
  - name: ebpf-in
    type: ebpf
    local:
      enable: true
      data-plane: cgroup
      dns-mode: hijack
      ipv6: true
      bypass-private-address: true
      bypass-rule-set:
        - geoip-cn
    # 如需手机热点共享代理再开启 shared（注意网卡字段为 interface，非 include-interface）
    shared:
      enable: false
      interface:
        - wlan0
      bypass-rule-set:
        - geoip-cn
```

- **`miu` 配置注意**：`psk` 至少 16 位字符，`padding-scheme` 建议留空（走 PSK 派生方案）。
- **`ninja` 配置注意**：`node-password` 为必填项。
- **省电建议**：日常使用请将 `log-level` 设为 `warning` 或 `info`，避免长期开启 `debug`。

---

## 本地交叉编译

需要 Go `1.26+`，先对依赖 `sing-tun` 应用 `.github/patch/sing-tun.patch`，再执行：

```bash
GOOS=android GOARCH=arm64 CGO_ENABLED=0 go build \
  -tags "with_gvisor with_ebpf no_easytier no_zerotier no_tailscale" \
  -trimpath \
  -ldflags "-w -s -buildid=" \
  -o mihomo-android-arm64-slim .
```

---

## 致谢

本项目基于以下上游项目与开源贡献者的工作构建：

- [MetaCubeX/mihomo](https://github.com/MetaCubeX/mihomo) — 官方代理核心（GPL-3.0）
- [TanakaLun/mihomo](https://github.com/TanakaLun/mihomo) — 外置 `sing-ebpf` 适配与上游整合
- [CHIZI-0618/sing-ebpf](https://github.com/CHIZI-0618/sing-ebpf) — Linux / Android eBPF 透明代理库
- [AirportR/mihomo](https://github.com/AirportR/mihomo) — `x365` / `miu` / `ninja` 协议整合
- [MiuProtocol/Miu](https://github.com/MiuProtocol/Miu) & [SakurakaiCat/x365-core](https://github.com/SakurakaiCat/x365-core) — 协议核心实现
- [kimoefox/Clash.Meta](https://github.com/kimoefox/Clash.Meta) & [appshubcc/Bettbox](https://github.com/appshubcc/Bettbox) — 移动端核心优化补丁
