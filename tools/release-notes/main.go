package main

import (
	"bufio"
	"flag"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strings"
)

func main() {
	tag := flag.String("tag", "", "release tag, for example v1.0.0")
	repo := flag.String("repo", "TaoJinGe/ai-domain-miner-releases", "release repository")
	assetsDir := flag.String("assets", "", "directory containing actual release assets")
	namesFile := flag.String("asset-names", "", "optional newline-separated asset names")
	notesPath := flag.String("notes", "", "Markdown source with 新增功能/问题修复/优化改进 sections")
	outPath := flag.String("out", "", "output Markdown file")
	flag.Parse()

	if *tag == "" || *outPath == "" {
		fatal("tag and out are required")
	}
	names, err := loadNames(*assetsDir, *namesFile)
	if err != nil {
		fatal(err.Error())
	}
	if len(names) == 0 {
		fatal("no release assets found")
	}
	var notes string
	if *notesPath != "" {
		data, err := os.ReadFile(*notesPath)
		if err != nil {
			fatal(err.Error())
		}
		notes = string(data)
	}
	body := render(*tag, *repo, names, notes)
	if err := os.WriteFile(*outPath, []byte(body), 0o644); err != nil {
		fatal(err.Error())
	}
	fmt.Printf("release notes: %s (%d assets)\n", *outPath, len(names))
}

func loadNames(dir, namesFile string) ([]string, error) {
	var names []string
	if dir != "" {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return nil, err
		}
		for _, entry := range entries {
			if !entry.IsDir() {
				names = append(names, entry.Name())
			}
		}
	}
	if namesFile != "" {
		file, err := os.Open(namesFile)
		if err != nil {
			return nil, err
		}
		defer file.Close()
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			if name := strings.TrimSpace(scanner.Text()); name != "" {
				names = append(names, name)
			}
		}
		return names, scanner.Err()
	}
	sort.Strings(names)
	return names, nil
}

func render(tag, repo string, names []string, notes string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## AI 域名挖掘器 %s\n\n", tag)
	b.WriteString("> 用自然语言描述需求，持续生成域名、永久去重、查询可注册状态，并用 AI 按你的要求评分。\n\n")

	sections := parseSections(notes)
	b.WriteString(details("✨ 新增功能", sections["新增功能"]))
	b.WriteString(details("🐞 问题修复", sections["问题修复"]))
	b.WriteString(details("🚀 优化改进", sections["优化改进"]))
	b.WriteString("\n---\n\n## 📥 下载地址\n\n")
	b.WriteString("> 只列出本版本实际构建的安装包。点击文件名即可直接下载。\n\n")
	b.WriteString(downloadSection(tag, repo, names))
	b.WriteString("\n## 📦 安装说明\n\n")
	b.WriteString("### Windows\n")
	b.WriteString("- **正常安装版（推荐）**：安装到当前用户目录，自动创建快捷方式，不需要管理员权限。\n")
	b.WriteString("- **绿色免安装版**：解压后双击 `AI-Domain-Miner.exe`；配置和数据仍保存在 `%APPDATA%\\AIDomainMiner`。\n")
	b.WriteString("- Windows 10/11 需要 Microsoft Edge WebView2 Runtime（Windows 11 通常已内置）。\n\n")
	b.WriteString("### macOS\n")
	b.WriteString("- 打开 DMG，把应用拖入「应用程序」；首次启动如提示未验证开发者，请在 Finder 中右键 → 打开，或到「系统设置 → 隐私与安全性」允许。\n")
	b.WriteString("- ZIP 包解压后得到 `.app`，可直接运行；ZIP 也用于应用内自动更新。\n\n")
	b.WriteString("### Linux\n")
	b.WriteString("- 解压 `tar.gz`，运行 `./ai-domain-miner`。\n")
	b.WriteString("- 需要 GTK4 / WebKitGTK 6.0 运行库；不同发行版请使用其包管理器安装。\n\n")

	b.WriteString("## 🔄 更新说明\n\n")
	b.WriteString("- 已安装用户：打开「设置 → 软件更新 → 检查更新」，下载完成后重启即可。\n")
	b.WriteString("- 应用启动时默认自动检查正式版本；只检查，不自动下载。\n")
	b.WriteString("- 更新会校验 SHA-256 与 Ed25519 签名；校验失败不会替换当前版本。\n")
	b.WriteString("- 更新保留数据库、提示词、非敏感设置和系统凭据，不会清空用户数据。\n\n")

	b.WriteString("## 🔐 安全提示\n\n")
	b.WriteString("- 请只从本 Release 页面下载；不要使用第三方转载包。\n")
	b.WriteString("- 下方 Assets 中的 `SHA256SUMS.txt` 和每个更新包的 `.sig` 文件是自动更新所需附件，请勿删除。\n")
	b.WriteString("- Windows Authenticode 与 Apple Developer 代码签名尚未配置，SmartScreen / Gatekeeper 可能提示；应用内 Ed25519 更新签名仍会强制校验。\n\n")
	b.WriteString("---\n\n")
	b.WriteString("遇到问题请在本仓库提交 Issue，并附上版本号、操作系统和复现步骤。\n")
	return b.String()
}

func parseSections(markdown string) map[string]string {
	result := map[string]string{}
	heading := regexp.MustCompile(`(?m)^##\s+(新增功能|问题修复|优化改进)\s*$`)
	matches := heading.FindAllStringSubmatchIndex(markdown, -1)
	for i, match := range matches {
		name := markdown[match[2]:match[3]]
		start := match[1]
		end := len(markdown)
		if i+1 < len(matches) {
			end = matches[i+1][0]
		}
		result[name] = strings.TrimSpace(markdown[start:end])
	}
	return result
}

func details(title, body string) string {
	if strings.TrimSpace(body) == "" {
		body = "- 无。"
	}
	return fmt.Sprintf("<details>\n<summary><strong>%s</strong></summary>\n\n%s\n\n</details>\n\n", title, body)
}

func downloadSection(tag, repo string, names []string) string {
	var b strings.Builder
	winInstall := map[string]string{}
	winZip := map[string]string{}
	for _, arch := range []string{"amd64", "arm64"} {
		winInstall[arch] = find(names, "windows-"+arch+"-installer.exe")
		winZip[arch] = find(names, "windows-"+arch+".zip")
	}
	if winInstall["amd64"] != "" || winInstall["arm64"] != "" || winZip["amd64"] != "" || winZip["arm64"] != "" {
		b.WriteString("### 🪟 Windows\n\n")
		if winInstall["amd64"] != "" || winInstall["arm64"] != "" {
			b.WriteString("**正常安装版（推荐）** — 安装到当前用户目录，自动创建快捷方式。\n\n")
			writeLink(&b, "64位（常用）", assetURL(repo, tag, winInstall["amd64"]))
			writeLink(&b, "ARM64（不常用）", assetURL(repo, tag, winInstall["arm64"]))
			b.WriteString("\n")
		}
		if winZip["amd64"] != "" || winZip["arm64"] != "" {
			b.WriteString("**绿色免安装版** — 解压即用，不写系统安装目录。\n\n")
			writeLink(&b, "64位（常用）", assetURL(repo, tag, winZip["amd64"]))
			writeLink(&b, "ARM64（不常用）", assetURL(repo, tag, winZip["arm64"]))
			b.WriteString("\n")
		}
	}

	macDMG := find(names, "darwin-universal.dmg")
	macARM := find(names, "darwin-arm64.zip")
	macIntel := find(names, "darwin-amd64.zip")
	if macDMG != "" || macARM != "" || macIntel != "" {
		b.WriteString("### 🍎 macOS\n\n")
		writeLink(&b, "Universal 安装包（推荐，Intel / Apple Silicon 通用）", assetURL(repo, tag, macDMG))
		writeLink(&b, "Apple Silicon（M 芯片）ZIP", assetURL(repo, tag, macARM))
		writeLink(&b, "Intel 芯片 ZIP", assetURL(repo, tag, macIntel))
		b.WriteString("\n")
	}

	linuxAMD := find(names, "linux-amd64.tar.gz")
	linuxARM := find(names, "linux-arm64.tar.gz")
	if linuxAMD != "" || linuxARM != "" {
		b.WriteString("### 🐧 Linux\n\n")
		writeLink(&b, "64位（常用）", assetURL(repo, tag, linuxAMD))
		writeLink(&b, "ARM64（不常用）", assetURL(repo, tag, linuxARM))
		b.WriteString("\n")
	}

	checksum := findExact(names, "SHA256SUMS.txt")
	if checksum != "" {
		b.WriteString("### 校验文件\n\n")
		writeLink(&b, "SHA256SUMS.txt（全部安装包校验和）", assetURL(repo, tag, checksum))
		b.WriteString("\n")
	}
	if b.Len() == 0 {
		b.WriteString("本版本暂无可识别的安装包，请查看页面底部 Assets。\n\n")
	}
	return b.String()
}

func writeLink(b *strings.Builder, label, rawURL string) {
	if rawURL == "" {
		return
	}
	fmt.Fprintf(b, "- [%s](%s)\n", label, rawURL)
}

func find(names []string, suffix string) string {
	suffix = strings.ToLower(suffix)
	for _, name := range names {
		lower := strings.ToLower(name)
		if strings.HasSuffix(lower, suffix) && !strings.HasSuffix(lower, ".sig") {
			return name
		}
	}
	return ""
}

func findExact(names []string, target string) string {
	for _, name := range names {
		if name == target {
			return name
		}
	}
	return ""
}

func assetURL(repo, tag, name string) string {
	if name == "" {
		return ""
	}
	return fmt.Sprintf("https://github.com/%s/releases/download/%s/%s", repo, url.PathEscape(tag), url.PathEscape(name))
}

func fatal(message string) {
	fmt.Fprintln(os.Stderr, "release-notes:", message)
	os.Exit(1)
}
