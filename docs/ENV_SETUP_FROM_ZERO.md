# macOS 从 0 迁移与安装指南（本项目专用）

本文档用于把当前 `spreadsheet` 项目迁移到另一台全新 macOS 电脑，并完成可运行的本地开发环境。

项目结构：
- 前端：`apps/web`（Vue 3 + Vite + TypeScript）
- 后端：`apps/api`（Go + Gin + GORM + PostgreSQL）

---

## 1. 目标版本（建议固定）

- macOS：`13+`（Ventura 或更新）
- Node.js：`20.x LTS`（建议 `20.19.0`）
- pnpm：`10.x`
- Go：`1.25.x`（`apps/api/go.mod` 当前要求 `go 1.25.0`）
- PostgreSQL：`16+`
- Air：最新版

---

## 2. 一次性安装基础工具

## 2.1 安装 Xcode Command Line Tools

```bash
xcode-select --install
```

## 2.2 安装 Homebrew

```bash
/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"
```

安装后把 brew 环境写入 shell（Apple Silicon）：
```bash
echo 'eval "$(/opt/homebrew/bin/brew shellenv)"' >> ~/.zprofile
eval "$(/opt/homebrew/bin/brew shellenv)"
```

验证：
```bash
brew --version
```

## 2.3 安装 Git

```bash
brew install git
git --version
```

---

## 3. 安装 Node（用 nvm）与 pnpm

## 3.1 安装 nvm

```bash
brew install nvm
mkdir -p ~/.nvm
```

把以下内容加入 `~/.zshrc`：

```bash
export NVM_DIR="$HOME/.nvm"
[ -s "/opt/homebrew/opt/nvm/nvm.sh" ] && \. "/opt/homebrew/opt/nvm/nvm.sh"
[ -s "/opt/homebrew/opt/nvm/etc/bash_completion.d/nvm" ] && \. "/opt/homebrew/opt/nvm/etc/bash_completion.d/nvm"
```

重新加载：
```bash
source ~/.zshrc
```

## 3.2 安装并切换 Node 20

```bash
nvm install 20.19.0
nvm use 20.19.0
nvm alias default 20.19.0
node -v
npm -v
```

## 3.3 安装 pnpm

```bash
npm install -g pnpm
pnpm -v
```

---

## 4. 安装 Go 与 Air

## 4.1 安装 Go

```bash
brew install go
go version
```

如果版本低于 `1.25.x`，请升级后再继续。

## 4.2 安装 Air（后端热更新）

```bash
go install github.com/air-verse/air@latest
```

把 Go bin 加入 PATH（若未配置）：

```bash
echo 'export PATH="$PATH:$(go env GOPATH)/bin"' >> ~/.zshrc
source ~/.zshrc
air -v
```

---

## 5. 安装 PostgreSQL 并初始化

## 5.1 安装与启动

```bash
brew install postgresql@16
brew services start postgresql@16
```

验证服务：
```bash
brew services list | grep postgresql
```

## 5.2 创建项目数据库

```bash
createdb spreadsheet
psql -d spreadsheet -c '\l'
```

如果你希望使用自定义用户名密码，请先创建角色并授权，再更新 `.env`。

---

## 6. 拉取项目并安装依赖

```bash
git clone <你的仓库地址>
cd spreadsheet
pnpm install
```

可选：提前下载 Go 依赖
```bash
cd apps/api
go mod download
cd ../..
```

---

## 7. 配置环境变量

## 7.1 后端环境变量（必须）

在 `apps/api/.env` 新建：

```env
APP_ENV=development
APP_PORT=8080

DB_HOST=127.0.0.1
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=
DB_NAME=spreadsheet
DB_SSLMODE=disable

JWT_SECRET=change_me_to_a_long_random_string
JWT_ACCESS_TTL_MINUTES=120
JWT_REFRESH_TTL_HOURS=168

UPLOAD_DIR=uploads
UPLOAD_MAX_SIZE_MB=10

RESET_DB_ON_START=false
```

说明：
- `apps/api/internal/config/config.go` 会自动读取 `.env`。
- `JWT_SECRET` 必须有值。
- `RESET_DB_ON_START` 在开发环境可用，生产环境不要设为 `true`。

## 7.2 前端环境变量（建议）

在 `apps/web/.env.local` 新建：

```env
VITE_API_BASE_URL=http://localhost:8080
```

备注：当前代码中 `apps/web/src/api/client.ts` 使用的是 `import.meta.env.BASE_URL`，不是 `VITE_API_BASE_URL`。为避免踩坑，建议后续把该变量读取统一修正为 `VITE_API_BASE_URL`。

---

## 8. 启动项目

推荐两个终端分别启动：

终端 A（后端）：
```bash
cd apps/api
air -c .air.toml
```

终端 B（前端）：
```bash
cd apps/web
pnpm dev
```

访问：
- 前端：`http://localhost:5173`
- 后端健康检查：`http://localhost:8080/health`

可选：在仓库根目录一键并行启动
```bash
pnpm dev
```

---

## 9. 迁移验收清单

1. `go version` 显示 `1.25.x`
2. `node -v` 显示 `v20.x`
3. `pnpm -v` 正常
4. `air -v` 正常
5. `brew services list` 中 PostgreSQL 为 `started`
6. `http://localhost:8080/health` 返回 `{"ok":true}`
7. 前端可打开登录页并完成注册/登录
8. `apps/api/uploads` 会自动创建 `files` 与 `avatars` 子目录

---

## 10. 常见问题

## 10.1 `air: command not found`

```bash
echo 'export PATH="$PATH:$(go env GOPATH)/bin"' >> ~/.zshrc
source ~/.zshrc
air -v
```

## 10.2 PostgreSQL 无法连接

检查：
- 服务是否启动：`brew services list`
- `.env` 的 `DB_HOST/DB_PORT/DB_USER/DB_PASSWORD/DB_NAME`
- 数据库是否存在：`psql -d spreadsheet -c '\dt'`

## 10.3 Node 版本不对

```bash
nvm use 20.19.0
nvm alias default 20.19.0
node -v
```

## 10.4 端口冲突

- 前端默认：`5173`
- 后端默认：`8080`
- PostgreSQL 默认：`5432`

修改对应配置后重启服务。

---

## 11. 给另一台 Mac 的最小交付包

1. 本文档：`docs/ENV_SETUP_FROM_ZERO.md`
2. 后端模板配置：`apps/api/.env.example`（建议新增，不要放真实密码）
3. 当前稳定版本记录：
   - Node：`20.19.0`
   - Go：`1.25.x`
   - PostgreSQL：`16+`
4. 一份开发测试账号（仅开发环境）

