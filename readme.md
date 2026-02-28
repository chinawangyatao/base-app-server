# go+gin 脚手架

## JWT 认证说明

- **公开接口**（无需 token）：在 `settings/router.go` 里直接挂在 `r` 上，如 `/ping`、`POST /api/auth/login`、`POST /api/auth/refresh`。
- **需鉴权接口**：挂在 `api.Use(middleware.JwtAuth())` 分组里，如 `GET /api/user/profile`、`POST /api/auth/logout`。

### 使用方式

1. **登录**：`POST /api/auth/login`，请求体 `{"username":"xxx","password":"xxx"}`，响应 `data.access_token`、`data.refresh_token`、`data.expire_in`（秒）。
2. **刷新 token**：`POST /api/auth/refresh`，请求体 `{"refresh_token":"xxx"}`，返回新的 access_token 与 refresh_token（旧 refresh 一次性失效）。
3. **访问需鉴权接口**：请求头 `Authorization: Bearer <access_token>`。
4. **登出**：`POST /api/auth/logout`，需带 access_token，服务端将该 token 加入黑名单，之后该 token 不可再使用。
5. 在 handler 中取当前用户：`middleware.GetUserID(c)`、`middleware.GetUsername(c)`。

### Token 刷新与黑名单

- **Access Token**：短期有效（默认 2 小时），带 jti，登出时 jti 写入 Redis 黑名单，鉴权时先校验再查黑名单。
- **Refresh Token**：长期有效（默认 7 天），存 Redis；刷新时用一次即删并下发新的一对 token。

配置见 `config.yaml` 的 `jwt` 段（`access_expire_hours`、`refresh_expire_hours`），生产环境请修改 `jwt.secret`。

---

## Swagger 文档

- 启动服务后访问：**http://localhost:8081/docs/index.html**
- **每次运行都会重新生成文档**：使用 `air` 时，构建前会自动执行 `go generate ./...`，会先跑 `swag init` 再编译，接口或注释有改动会直接反映到文档。若直接 `go run .`，可先执行 `go generate ./...` 再运行。
- 需鉴权接口在 Swagger 里点击「Authorize」填入 `Bearer <你的 token>` 即可调试。

---

## 请求校验

- 使用 `pkg/validate`：`validate.BindJSON(c, &req)` / `validate.BindQuery(c, &req)`，校验失败会自动返回 400 及中文提示。
- 请求体用 `binding` 标签，如 `binding:"required,min=1,max=64"`，详见 [validator](https://pkg.go.dev/github.com/go-playground/validator/v10)。
- 常见 tag：`required`、`min`、`max`、`len`、`email`、`oneof=a b c` 等；字段名与 tag 的中文映射在 `pkg/validate/validate.go` 的 `fieldErrorToChinese` 中可扩展。
