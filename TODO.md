# TODO · 等待 mygo v1.0.0 正式版发布

当前 `main` 使用 `github.com/egoist/mygo v1.0.0-beta.13`（截至 2026-12-15 的最新预发布版；Go 的 `@latest` 仍指向 v0.11.1，因为默认忽略预发布版）。原 0.8.3 已备份在本地 `0.x` 分支（未 push）。

待 `mygo v1.0.0` 正式版发布后执行：

1. 升级依赖并更新本地 vendor：
   ```bash
   go get github.com/egoist/mygo@v1.0.0
   go mod tidy
   go mod vendor
   ```
2. 验证：
   ```bash
   go tool mygo vet
   go vet ./...
   go test -count=1 ./...
   GOOS=windows GOARCH=amd64 go build ./...
   ```
3. Windows 上做一轮手工 QA / 打包（`./scripts/build-windows-portable.sh`）。
4. 删除本 `TODO.md`，提交 `v1.0.0` 依赖升级并推送：
   ```bash
   git push -u origin 0.x
   git push origin main
   ```
