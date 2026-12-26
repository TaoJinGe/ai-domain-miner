# Windows 代码签名（消除 SmartScreen“未知发布者”）

## 结论

SmartScreen 提示 **不是程序 bug**，而是 Windows 对未签名、低信誉 EXE 的默认行为。

不购买/申请代码签名证书，就没有可靠的技术办法让所有用户不再看到：

```text
Windows 已保护你的电脑
Microsoft Defender SmartScreen 阻止了无法识别的应用启动
```

自签名证书、修改 EXE 属性、改文件名都不能解决；自签名只会在用户机器上产生另一个不受信任的提示。

## 需要的证书

按预算和上线速度选择一种：

| 方案 | 说明 | SmartScreen |
| --- | --- | --- |
| EV 代码签名证书 | 硬件令牌/云 HSM，身份审核严格 | 通常立即建立信誉 |
| OV 代码签名证书 | 文件形式 PFX，价格较低 | 需要下载量积累信誉，初期仍可能提示 |
| Azure Trusted Signing | 微软云签名，按月付费 | 取决于证书类型和信誉 |
| SignPath Foundation | 对符合条件的开源项目提供免费签名 | 取决于其证书 |
| Microsoft Store / MSIX | 由商店签名分发 | 商店渠道不弹此提示 |

个人/公司需要准备营业执照或身份证明，证书颁发机构会审核。

## 本仓库已支持的自动签名

GitHub Actions 的 Windows 构建支持两个 Secret：

- `WINDOWS_CERT_PFX_BASE64`
  - PFX 文件的 Base64
  - PowerShell：
    ```powershell
    [Convert]::ToBase64String([IO.File]::ReadAllBytes("code-signing.pfx"))
    ```
- `WINDOWS_CERT_PASSWORD`
  - PFX 导出密码

配置后，`Release` 工作流会：

1. 用 `signtool.exe` 对 `bin/ai-domain-miner.exe` 做 SHA256 Authenticode 签名并时间戳
2. 构建 Inno Setup 安装包
3. 再对安装包签名
4. 再压缩 portable ZIP 并生成 SHA256/Ed25519 更新签名

未配置 Secret 时仍可构建，但产物保持未签名，SmartScreen 提示不会消失。

## 验证签名

```powershell
Get-AuthenticodeSignature .\AI-Domain-Miner-1.0.26-windows-amd64-installer.exe | Format-List
```

期望：

```text
Status      : Valid
StatusMessage : Signature verified.
SignerCertificate : ...
```

## 注意

- 证书私钥只能放在 GitHub Actions Secret，不能提交到仓库。
- PFX 密码不能写进脚本、日志或 Release 资产。
- 签名后仍然需要一定下载信誉；OV 证书可能初期仍提示，EV/Trusted Signing 通常更快。
- 已下载的旧未签名安装包不会因为服务器更换而自动变可信，必须重新下载新签名的版本。
