# sub2api 中转站数据接口文档

## 0. 文档说明

- 用途：作为本项目后续「数据爬取」开发的唯一接口依据，采集端与展示端均以此为准。
- 来源：基于 sub2api 官方源码（`git@github.com:Wei-Shaw/sub2api.git`）的本地静态分析；示例部署 {BASE_URL} 的路由存在性经探测确认（未携带凭证时返回 401，而非 404）。
- 占位符：{BASE_URL}、{ADMIN_EMAIL}、{ADMIN_PASSWORD}、{ACCESS_TOKEN}、{REFRESH_TOKEN}、{USER_ID}、{MODEL}、{START_DATE}、{END_DATE}、{TIMEZONE}。
- 安全约定：账号、密码、JWT 等敏感信息不得写入文档、仓库或提交记录，仅可本地临时使用。
- 约定：下文中「响应体」表格描述统一响应信封 `data` 内的字段；信封本身见 2.3。响应示例均为美化后的完整 JSON。

## 1. 需求与接口速查

| 序号 | 需求 | 主要接口 | 备注 |
| --- | --- | --- | --- |
| 1 | 登录 | `POST /api/v1/auth/login` | 取得 access_token / refresh_token |
| 2 | 模型总体请求量、Token、实际计费（含时序） | `GET /api/v1/admin/dashboard/stats`、`/admin/dashboard/models`、`/admin/dashboard/trend` | trend 提供折线图时序数据 |
| 3 | 各用户各模型的消费、请求量、Token、金额（含时序） | `GET /api/v1/admin/dashboard/models?user_id=`、`/admin/dashboard/trend?user_id=&model=`、`/admin/usage/stats`、`/admin/usage`、`/admin/dashboard/user-breakdown` | 详见 4.2 |
| 4 | 全站用户列表、信息、剩余余额（含翻页） | `GET /api/v1/admin/users` | 分页轮询见 4.3 |
| 5 | 充值信息（兑换码 + 直接充值） | `GET /api/v1/admin/redeem-codes`、`/admin/payment/orders`、`/admin/users/:id/balance-history`、`/admin/payment/dashboard` | 区分方法见 4.4 |

## 2. 通用约定

### 2.1 基础地址

- API 前缀统一为 `/api/v1`。
- 完整地址示例：`{BASE_URL}/api/v1/...`；示例部署：`https://cyxbmw.cheap`。

### 2.2 认证

- 登录成功后返回 `access_token`（JWT）与 `refresh_token`。
- 后续请求统一携带请求头：`Authorization: Bearer {ACCESS_TOKEN}`。
- 管理端（`/api/v1/admin/**`）另支持管理密钥认证：请求头 `x-api-key: <admin-api-key>`；其中以 `adm_sc_` 开头的为受限范围密钥。
- 管理端接口要求登录用户角色为 `admin`，否则返回 403 `Admin access required`。
- 会话绑定：服务端以「客户端 IP + User-Agent」绑定会话，任一项变化即撤销会话（可在系统设置关闭）。爬虫须固定出口 IP 与 User-Agent。
- 修改密码会使旧 token 失效（`token_version` 校验）。

### 2.3 响应信封

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| code | int | 业务成功时为 0 |
| message | string | 提示信息，成功为 success |
| reason | string | 错误原因（可选） |
| metadata | object | 错误附加信息（可选） |
| data | any | 业务数据；分页时为分页对象 |

- 分页对象结构：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| items | array | 数据列表 |
| total | int | 总条数 |
| page | int | 当前页 |
| page_size | int | 每页条数 |
| pages | int | 总页数 |

- 鉴权类错误信封不同：`{"code":"UNAUTHORIZED","message":"..."}`，`code` 为字符串，对应 HTTP 401/403。

### 2.4 分页与排序

| 参数 | 类型 | 说明 |
| --- | --- | --- |
| page | int | 页码，默认 1 |
| page_size | int | 每页条数，默认 20，最大 1000（亦可用 limit） |
| sort_by | string | 排序字段 |
| sort_order | string | asc / desc |

### 2.5 时间与粒度

| 参数 | 类型 | 说明 |
| --- | --- | --- |
| start_date | string | 起始日期，格式 YYYY-MM-DD |
| end_date | string | 结束日期，格式 YYYY-MM-DD |
| timezone | string | 时区，如 Asia/Shanghai |
| granularity | string | day（默认）或 hour |

### 2.6 计费字段口径

| 字段 | 含义 |
| --- | --- |
| cost | 标准计费金额 |
| actual_cost | 实际扣除金额（用户实际计费，报表以此为准） |
| account_cost | 账号口径成本（仅部分管理端接口返回） |

## 3. 认证接口

### 3.1 登录

- 路径：`POST /api/v1/auth/login`

**请求体**

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| email | string | 是 | 管理员登录邮箱（必须邮箱格式） |
| password | string | 是 | 登录密码 |
| turnstile_token | string | 否 | 站点启用 Turnstile 时必填 |
| tencent_captcha_ticket | string | 否 | 站点启用腾讯验证码时必填 |
| tencent_captcha_randstr | string | 否 | 腾讯验证码 randstr |

**请求体示例**
```json
{
  "email": "{ADMIN_EMAIL}",
  "password": "{ADMIN_PASSWORD}"
}
```

**响应体（data 字段）**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| data.access_token | string | 访问令牌（JWT） |
| data.refresh_token | string | 刷新令牌 |
| data.expires_in | int | access_token 有效期（秒） |
| data.token_type | string | 固定 Bearer |
| data.user | object | 用户对象，字段见 5.1 |

**响应示例（美化 JSON）**
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "access_token": "{ACCESS_TOKEN}",
    "refresh_token": "{REFRESH_TOKEN}",
    "expires_in": 3600,
    "token_type": "Bearer",
    "user": {
      "id": 1,
      "email": "admin@example.com",
      "username": "admin",
      "role": "admin",
      "balance": 0.0,
      "frozen_balance": 0.0,
      "concurrency": 0,
      "status": "active",
      "allowed_groups": [1],
      "total_recharged": 0.0,
      "created_at": "2026-12-01T00:00:00Z",
      "updated_at": "2026-12-17T00:00:00Z"
    }
  }
}
```

### 3.2 两步验证登录（站点开启 TOTP 时）

- 路径：`POST /api/v1/auth/login/2fa`

**请求体**

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| temp_token | string | 是 | 登录响应中的临时令牌 |
| totp_code | string | 是 | 6 位动态验证码 |

**请求体示例**
```json
{
  "temp_token": "{TEMP_TOKEN}",
  "totp_code": "123456"
}
```

**响应体（data 字段）**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| data.requires_2fa | bool | 是否需要两步验证 |
| data.temp_token | string | 临时令牌（如需两步验证时返回） |
| data.user_email_masked | string | 打码后的邮箱 |

**响应示例（美化 JSON）**
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "requires_2fa": true,
    "temp_token": "{TEMP_TOKEN}",
    "user_email_masked": "a***@example.com"
  }
}
```

### 3.3 刷新令牌

- 路径：`POST /api/v1/auth/refresh`

**请求体**

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| refresh_token | string | 是 | 刷新令牌 |

**请求体示例**
```json
{
  "refresh_token": "{REFRESH_TOKEN}"
}
```

**响应体（data 字段）**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| data.access_token | string | 新的访问令牌 |
| data.refresh_token | string | 新的刷新令牌 |
| data.expires_in | int | access_token 有效期（秒） |
| data.token_type | string | 固定 Bearer |

**响应示例（美化 JSON）**
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "access_token": "{ACCESS_TOKEN}",
    "refresh_token": "{REFRESH_TOKEN}",
    "expires_in": 3600,
    "token_type": "Bearer"
  }
}
```

### 3.4 当前用户

- 路径：`GET /api/v1/auth/me`
- 请求参数：无
- 响应体：`data` 为用户对象，字段见 5.1。

### 3.5 登出

- 路径：`POST /api/v1/auth/logout`

**请求体**

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| refresh_token | string | 否 | 需撤销的刷新令牌 |

**响应体（data 字段）**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| data.message | string | 登出结果提示 |

**响应示例（美化 JSON）**
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "message": "Logged out successfully"
  }
}
```

## 4. 业务接口详解

### 4.1 需求二：模型总体请求量、Token、实际计费（含时序）

#### 4.1.1 全站总体统计

- 路径：`GET /api/v1/admin/dashboard/stats`
- 请求参数：无

**响应体（data 字段）**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| data.total_users | int | 用户总数 |
| data.today_new_users | int | 今日新增用户 |
| data.active_users | int | 今日活跃用户 |
| data.hourly_active_users | int | 当前小时活跃用户 |
| data.total_api_keys | int | API Key 总数 |
| data.active_api_keys | int | 启用的 API Key 数 |
| data.total_accounts | int | 账号总数 |
| data.normal_accounts | int | 正常账号数 |
| data.error_accounts | int | 异常账号数 |
| data.ratelimit_accounts | int | 限流账号数 |
| data.overload_accounts | int | 过载账号数 |
| data.total_requests | int | 累计请求数 |
| data.total_input_tokens | int | 累计输入 Token |
| data.total_output_tokens | int | 累计输出 Token |
| data.total_cache_creation_tokens | int | 累计缓存创建 Token |
| data.total_cache_read_tokens | int | 累计缓存读取 Token |
| data.total_tokens | int | 累计总 Token |
| data.total_cost | number | 累计标准计费 |
| data.total_actual_cost | number | 累计实际扣除 |
| data.today_requests | int | 今日请求数 |
| data.today_tokens | int | 今日总 Token |
| data.today_cost | number | 今日标准计费 |
| data.today_actual_cost | number | 今日实际扣除 |
| data.average_duration_ms | number | 平均响应时间（毫秒） |
| data.uptime | int | 运行时长（秒） |
| data.rpm | int | 近 5 分钟平均每分钟请求数 |
| data.tpm | int | 近 5 分钟平均每分钟 Token 数 |
| data.stats_updated_at | string | 统计更新时间 |
| data.stats_stale | bool | 统计是否陈旧 |

**响应示例（美化 JSON）**
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "total_users": 0,
    "today_new_users": 0,
    "active_users": 0,
    "hourly_active_users": 0,
    "total_api_keys": 0,
    "active_api_keys": 0,
    "total_accounts": 0,
    "normal_accounts": 0,
    "error_accounts": 0,
    "ratelimit_accounts": 0,
    "overload_accounts": 0,
    "total_requests": 0,
    "total_input_tokens": 0,
    "total_output_tokens": 0,
    "total_cache_creation_tokens": 0,
    "total_cache_read_tokens": 0,
    "total_tokens": 0,
    "total_cost": 0.0,
    "total_actual_cost": 0.0,
    "today_requests": 0,
    "today_tokens": 0,
    "today_cost": 0.0,
    "today_actual_cost": 0.0,
    "average_duration_ms": 0.0,
    "uptime": 0,
    "rpm": 0,
    "tpm": 0,
    "stats_updated_at": "2026-12-17T00:00:00Z",
    "stats_stale": false
  }
}
```

#### 4.1.2 按模型汇总

- 路径：`GET /api/v1/admin/dashboard/models`

**请求参数（Query）**

| 参数 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| start_date | string | 否 | 起始日期，默认近 7 天 |
| end_date | string | 否 | 结束日期，默认明天 |
| timezone | string | 否 | 时区 |
| user_id | int | 否 | 按用户过滤 |
| api_key_id | int | 否 | 按 API Key 过滤 |
| account_id | int | 否 | 按账号过滤 |
| group_id | int | 否 | 按分组过滤 |
| model_source | string | 否 | requested / upstream / mapping，默认 requested |
| request_type | string | 否 | 请求类型过滤 |
| stream | bool | 否 | 是否流式 |
| billing_type | int | 否 | 计费类型 |

**响应体（data 字段）**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| data.start_date | string | 统计起始日期 |
| data.end_date | string | 统计结束日期 |
| data.models | array | 各模型统计列表 |
| data.models[].model | string | 模型名 |
| data.models[].requests | int | 请求数 |
| data.models[].input_tokens | int | 输入 Token |
| data.models[].output_tokens | int | 输出 Token |
| data.models[].cache_creation_tokens | int | 缓存创建 Token |
| data.models[].cache_read_tokens | int | 缓存读取 Token |
| data.models[].total_tokens | int | 总 Token |
| data.models[].cost | number | 标准计费 |
| data.models[].actual_cost | number | 实际扣除 |
| data.models[].account_cost | number | 账号成本 |

**响应示例（美化 JSON）**
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "models": [
      {
        "model": "claude-sonnet-4",
        "requests": 0,
        "input_tokens": 0,
        "output_tokens": 0,
        "cache_creation_tokens": 0,
        "cache_read_tokens": 0,
        "total_tokens": 0,
        "cost": 0.0,
        "actual_cost": 0.0,
        "account_cost": 0.0
      }
    ],
    "start_date": "2026-12-01",
    "end_date": "2026-12-17"
  }
}
```

#### 4.1.3 用量时序（折线图数据）

- 路径：`GET /api/v1/admin/dashboard/trend`

**请求参数（Query）**

| 参数 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| start_date | string | 否 | 起始日期 |
| end_date | string | 否 | 结束日期 |
| granularity | string | 否 | day（默认）或 hour |
| user_id | int | 否 | 按用户过滤 |
| api_key_id | int | 否 | 按 API Key 过滤 |
| account_id | int | 否 | 按账号过滤 |
| group_id | int | 否 | 按分组过滤 |
| model | string | 否 | 按模型过滤 |
| request_type | string | 否 | 请求类型过滤 |
| stream | bool | 否 | 是否流式 |
| billing_type | int | 否 | 计费类型 |

**响应体（data 字段）**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| data.granularity | string | 粒度 |
| data.start_date | string | 起始日期 |
| data.end_date | string | 结束日期 |
| data.trend | array | 时序数据点列表 |
| data.trend[].date | string | 日期/时间点 |
| data.trend[].requests | int | 请求数 |
| data.trend[].input_tokens | int | 输入 Token |
| data.trend[].output_tokens | int | 输出 Token |
| data.trend[].cache_creation_tokens | int | 缓存创建 Token |
| data.trend[].cache_read_tokens | int | 缓存读取 Token |
| data.trend[].total_tokens | int | 总 Token |
| data.trend[].cost | number | 标准计费 |
| data.trend[].actual_cost | number | 实际扣除 |

**响应示例（美化 JSON）**
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "trend": [
      {
        "date": "2026-12-17",
        "requests": 0,
        "input_tokens": 0,
        "output_tokens": 0,
        "cache_creation_tokens": 0,
        "cache_read_tokens": 0,
        "total_tokens": 0,
        "cost": 0.0,
        "actual_cost": 0.0
      }
    ],
    "start_date": "2026-12-01",
    "end_date": "2026-12-17",
    "granularity": "day"
  }
}
```

#### 4.1.4 区间聚合（可按模型过滤）

- 路径：`GET /api/v1/admin/usage/stats`

**请求参数（Query）**

| 参数 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| start_date | string | 否 | 起始日期（与 end_date 同用） |
| end_date | string | 否 | 结束日期（与 start_date 同用） |
| period | string | 否 | 未给日期时用 today / week / month |
| user_id | int | 否 | 按用户过滤 |
| api_key_id | int | 否 | 按 API Key 过滤 |
| account_id | int | 否 | 按账号过滤 |
| group_id | int | 否 | 按分组过滤 |
| model | string | 否 | 按模型过滤 |
| request_type | string | 否 | 请求类型过滤 |
| stream | bool | 否 | 是否流式 |
| billing_type | int | 否 | 计费类型 |
| billing_mode | string | 否 | 计费模式 |
| nocache | bool | 否 | 是否跳过缓存 |

**响应体（data 字段）**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| data.total_requests | int | 请求数 |
| data.total_input_tokens | int | 输入 Token |
| data.total_output_tokens | int | 输出 Token |
| data.total_cache_tokens | int | 缓存 Token 合计 |
| data.total_cache_creation_tokens | int | 缓存创建 Token |
| data.total_cache_read_tokens | int | 缓存读取 Token |
| data.total_tokens | int | 总 Token |
| data.total_cost | number | 标准计费 |
| data.total_actual_cost | number | 实际扣除 |
| data.average_duration_ms | number | 平均耗时 |
| data.endpoints | array | 端点维度明细（endpoint / requests / total_tokens / cost / actual_cost） |

**响应示例（美化 JSON）**
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "total_requests": 0,
    "total_input_tokens": 0,
    "total_output_tokens": 0,
    "total_cache_tokens": 0,
    "total_cache_creation_tokens": 0,
    "total_cache_read_tokens": 0,
    "total_tokens": 0,
    "total_cost": 0.0,
    "total_actual_cost": 0.0,
    "average_duration_ms": 0.0,
    "endpoints": [
      {
        "endpoint": "/v1/chat/completions",
        "requests": 0,
        "total_tokens": 0,
        "cost": 0.0,
        "actual_cost": 0.0
      }
    ]
  }
}
```

### 4.2 需求三：各用户各模型的消费、请求量、Token、金额（含时序）

组合以下接口获得「用户 × 模型」的汇总与时序（请求/响应参数同上，此处给出用途与关键差异）：

| 目标 | 接口 | 关键参数 | 返回要点 |
| --- | --- | --- | --- |
| 单用户各模型汇总 | `GET /admin/dashboard/models` | `user_id`、`start_date`、`end_date` | `models[]` 为该用户每个模型的 `requests/total_tokens/cost/actual_cost` |
| 单用户单模型时序 | `GET /admin/dashboard/trend` | `user_id`、`model`、`granularity=day` | `trend[]` 时序 |
| 单用户单模型区间汇总 | `GET /admin/usage/stats` | `user_id`、`model`、`start_date`、`end_date` | `UsageStats` 聚合 |
| 单模型下各用户对比 | `GET /admin/dashboard/user-breakdown` | `model`、`start_date`、`end_date`、`limit` | `users[]` 为 `UserBreakdownItem` |
| 逐条消费明细 | `GET /admin/usage` | `user_id`、`model`、`start_date`、`end_date` | 分页 `AdminUsageLog[]` |
| 全站用户消费排行 | `GET /admin/dashboard/users-ranking` | `start_date`、`end_date`、`limit` | `ranking[]` 与区间总量 |

> 注意：`GET /api/v1/admin/users/:id/usage` 当前返回占位数据（全 0），不可用于真实统计。

#### 4.2.1 按用户拆分（user-breakdown）

- 路径：`GET /api/v1/admin/dashboard/user-breakdown`

**请求参数（Query）**

| 参数 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| start_date | string | 否 | 起始日期 |
| end_date | string | 否 | 结束日期 |
| group_id | int | 否 | 按分组过滤 |
| model | string | 否 | 按模型过滤 |
| model_source | string | 否 | requested / upstream / mapping |
| endpoint | string | 否 | 按端点过滤 |
| endpoint_type | string | 否 | inbound / upstream / path |
| user_id | int | 否 | 按用户过滤 |
| api_key_id | int | 否 | 按 API Key 过滤 |
| account_id | int | 否 | 按账号过滤 |
| request_type | string | 否 | 请求类型 |
| stream | bool | 否 | 是否流式 |
| billing_type | int | 否 | 计费类型 |
| sort_by | string | 否 | 排序字段，默认 actual_cost |
| limit | int | 否 | 默认 50，最大 200 |

**响应体（data 字段）**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| data.start_date | string | 起始日期 |
| data.end_date | string | 结束日期 |
| data.users | array | 用户维度明细 |
| data.users[].user_id | int | 用户 ID |
| data.users[].email | string | 邮箱 |
| data.users[].requests | int | 请求数 |
| data.users[].input_tokens | int | 输入 Token |
| data.users[].output_tokens | int | 输出 Token |
| data.users[].cache_tokens | int | 缓存 Token |
| data.users[].total_tokens | int | 总 Token |
| data.users[].cost | number | 标准计费 |
| data.users[].actual_cost | number | 实际扣除 |
| data.users[].account_cost | number | 账号成本 |

**响应示例（美化 JSON）**
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "users": [
      {
        "user_id": 1,
        "email": "user@example.com",
        "requests": 0,
        "input_tokens": 0,
        "output_tokens": 0,
        "cache_tokens": 0,
        "total_tokens": 0,
        "cost": 0.0,
        "actual_cost": 0.0,
        "account_cost": 0.0
      }
    ],
    "start_date": "2026-12-01",
    "end_date": "2026-12-17"
  }
}
```

#### 4.2.2 用户消费排行（users-ranking）

- 路径：`GET /api/v1/admin/dashboard/users-ranking`

**请求参数（Query）**

| 参数 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| start_date | string | 否 | 起始日期 |
| end_date | string | 否 | 结束日期 |
| limit | int | 否 | 默认 12，最大 50 |

**响应体（data 字段）**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| data.ranking | array | 排行列表 |
| data.ranking[].user_id | int | 用户 ID |
| data.ranking[].email | string | 邮箱 |
| data.ranking[].username | string | 用户名 |
| data.ranking[].actual_cost | number | 实际扣除 |
| data.ranking[].requests | int | 请求数 |
| data.ranking[].tokens | int | Token 数 |
| data.total_actual_cost | number | 区间总实际扣除 |
| data.total_requests | int | 区间总请求数 |
| data.total_tokens | int | 区间总 Token |

**响应示例（美化 JSON）**
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "ranking": [
      {
        "user_id": 1,
        "email": "user@example.com",
        "username": "demo",
        "actual_cost": 0.0,
        "requests": 0,
        "tokens": 0
      }
    ],
    "total_actual_cost": 0.0,
    "total_requests": 0,
    "total_tokens": 0,
    "start_date": "2026-12-01",
    "end_date": "2026-12-17"
  }
}
```

### 4.3 需求四：全站用户列表、信息、剩余余额（含翻页）

#### 4.3.1 用户列表

- 路径：`GET /api/v1/admin/users`

**请求参数（Query）**

| 参数 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| page | int | 否 | 页码，默认 1 |
| page_size | int | 否 | 每页条数，默认 20 |
| status | string | 否 | 状态过滤 |
| role | string | 否 | 角色过滤 |
| search | string | 否 | 邮箱/用户名模糊搜索 |
| group_name | string | 否 | 分组名模糊过滤 |
| api_key_group_id | int | 否 | 按 API Key 绑定分组过滤 |
| sort_by | string | 否 | 默认 created_at |
| sort_order | string | 否 | 默认 desc |
| include_subscriptions | bool | 否 | 是否包含订阅 |
| attr[{id}] | string | 否 | 按自定义属性过滤，如 attr[1]=company |

**响应体（data 字段）**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| data.items | array | 用户列表（UserWithConcurrency） |
| data.items[].id | int | 用户 ID |
| data.items[].email | string | 邮箱 |
| data.items[].username | string | 用户名 |
| data.items[].role | string | 角色 |
| data.items[].balance | number | 剩余余额 |
| data.items[].frozen_balance | number | 冻结余额 |
| data.items[].total_recharged | number | 累计充值 |
| data.items[].concurrency | int | 并发上限 |
| data.items[].status | string | 状态 |
| data.items[].allowed_groups | array | 可用分组 ID |
| data.items[].notes | string | 管理员备注 |
| data.items[].last_active_at | string | 最近活跃时间 |
| data.items[].created_at | string | 创建时间 |
| data.items[].updated_at | string | 更新时间 |
| data.items[].current_concurrency | int | 当前并发 |
| data.total | int | 总条数 |
| data.page | int | 当前页 |
| data.page_size | int | 每页条数 |
| data.pages | int | 总页数 |

**响应示例（美化 JSON）**
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "items": [
      {
        "id": 1,
        "email": "user@example.com",
        "username": "demo",
        "role": "user",
        "balance": 0.0,
        "frozen_balance": 0.0,
        "total_recharged": 0.0,
        "concurrency": 0,
        "status": "active",
        "allowed_groups": [1],
        "notes": "",
        "last_active_at": "2026-12-17T00:00:00Z",
        "created_at": "2026-12-01T00:00:00Z",
        "updated_at": "2026-12-17T00:00:00Z",
        "current_concurrency": 0
      }
    ],
    "total": 1,
    "page": 1,
    "page_size": 20,
    "pages": 1
  }
}
```

#### 4.3.2 用户详情

- 路径：`GET /api/v1/admin/users/{USER_ID}`
- 请求参数：无
- 响应体：`data` 为单个 AdminUser，字段见 5.1。

### 4.4 需求五：充值信息（兑换 + 直接充值）

重要机制：直接充值订单在履约成功后会生成一条类型为 `balance` 的兑换码并自动核销入账（订单字段 `recharge_code` 即该码）。两类充值最终都以「balance 兑换记录」体现，可通过「兑换码是否对应某充值订单的 recharge_code」区分。

#### 4.4.1 直接充值：订单列表

- 路径：`GET /api/v1/admin/payment/orders`

**请求参数（Query）**

| 参数 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| page | int | 否 | 页码 |
| page_size | int | 否 | 每页条数 |
| user_id | int | 否 | 按用户过滤 |
| status | string | 否 | 订单状态 |
| order_type | string | 否 | balance（充值）/ subscription（订阅） |
| payment_type | string | 否 | 支付方式 |
| keyword | string | 否 | 关键字 |

**响应体（data 字段）**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| data.items | array | 订单列表（AdminPaymentOrderResult） |
| data.items[].id | int | 订单 ID |
| data.items[].user_id | int | 用户 ID |
| data.items[].user_email | string | 用户邮箱 |
| data.items[].amount | number | 订单金额 |
| data.items[].pay_amount | number | 实付金额 |
| data.items[].fee_rate | number | 手续费率 |
| data.items[].bonus_amount | number | 赠送金额 |
| data.items[].currency | string | 币种 |
| data.items[].recharge_code | string | 履约生成的兑换码 |
| data.items[].out_trade_no | string | 商户订单号 |
| data.items[].payment_type | string | 支付方式 |
| data.items[].order_type | string | 订单类型 |
| data.items[].status | string | 订单状态 |
| data.items[].paid_at | string | 支付时间 |
| data.items[].completed_at | string | 完成时间 |
| data.items[].created_at | string | 创建时间 |
| data.total / page / page_size / pages | int | 分页信息 |

**响应示例（美化 JSON）**
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "items": [
      {
        "id": 1,
        "user_id": 1,
        "user_email": "user@example.com",
        "amount": 100.0,
        "pay_amount": 100.0,
        "fee_rate": 0.0,
        "bonus_amount": 0.0,
        "currency": "CNY",
        "recharge_code": "RC-XXXX",
        "out_trade_no": "202612170001",
        "payment_type": "alipay",
        "order_type": "balance",
        "status": "COMPLETED",
        "paid_at": "2026-12-17T00:00:00Z",
        "completed_at": "2026-12-17T00:00:00Z",
        "created_at": "2026-12-17T00:00:00Z",
        "updated_at": "2026-12-17T00:00:00Z"
      }
    ],
    "total": 1,
    "page": 1,
    "page_size": 20,
    "pages": 1
  }
}
```

订单状态取值：`PENDING`、`PAID`、`RECHARGING`、`COMPLETED`、`EXPIRED`、`CANCELLED`、`FAILED`、`REFUND_REQUESTED`、`REFUNDING`、`REFUND_PENDING`、`PARTIALLY_REFUNDED`、`REFUNDED`、`REFUND_FAILED`。统计有效充值以 `COMPLETED`（或 `PAID`）为准。

#### 4.4.2 直接充值：充值看板

- 路径：`GET /api/v1/admin/payment/dashboard`

**请求参数（Query）**

| 参数 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| days | int | 否 | 统计天数，默认 30 |

**响应体（data 字段）**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| data.today_amount | object | 今日金额，按币种映射 |
| data.total_amount | object | 累计金额，按币种映射 |
| data.avg_amount | object | 平均金额，按币种映射 |
| data.today_count | int | 今日订单数 |
| data.total_count | int | 累计订单数 |
| data.pending_orders | int | 待支付订单数 |
| data.daily_series | array | 按天时序（date / amount / count） |
| data.payment_methods | array | 按支付方式统计（type / amount / count） |
| data.top_users | object | 按币种的用户排行（币种 -> 列表） |

**响应示例（美化 JSON）**
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "today_amount": {
      "CNY": 0.0
    },
    "total_amount": {
      "CNY": 0.0
    },
    "avg_amount": {
      "CNY": 0.0
    },
    "today_count": 0,
    "total_count": 0,
    "pending_orders": 0,
    "daily_series": [
      {
        "date": "2026-12-17",
        "amount": {
          "CNY": 0.0
        },
        "count": 0
      }
    ],
    "payment_methods": [
      {
        "type": "alipay",
        "amount": {
          "CNY": 0.0
        },
        "count": 0
      }
    ],
    "top_users": {
      "CNY": [
        {
          "user_id": 1,
          "email": "user@example.com",
          "amount": 0.0
        }
      ]
    }
  }
}
```

#### 4.4.3 单用户充值/余额流水

- 路径：`GET /api/v1/admin/users/{USER_ID}/balance-history`

**请求参数（Query）**

| 参数 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| page | int | 否 | 页码 |
| page_size | int | 否 | 每页条数 |
| type | string | 否 | balance / admin_balance / affiliate_balance / concurrency / admin_concurrency / subscription |

**响应体（data 字段）**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| data.items | array | 余额/并发变更记录（AdminRedeemCode） |
| data.items[].id | int | 记录 ID |
| data.items[].code | string | 兑换码/凭证 |
| data.items[].type | string | 类型 |
| data.items[].value | number | 金额或数量 |
| data.items[].status | string | 状态 |
| data.items[].used_by | int | 使用人 ID |
| data.items[].used_at | string | 使用时间 |
| data.items[].created_at | string | 创建时间 |
| data.items[].notes | string | 备注 |
| data.total | int | 总条数 |
| data.total_recharged | number | 该用户正向余额入账合计 |

**响应示例（美化 JSON）**
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "items": [
      {
        "id": 1,
        "code": "RC-XXXX",
        "type": "balance",
        "value": 100.0,
        "status": "used",
        "used_by": 1,
        "used_at": "2026-12-17T00:00:00Z",
        "created_at": "2026-12-17T00:00:00Z",
        "expires_at": null,
        "group_id": null,
        "validity_days": 0,
        "notes": ""
      }
    ],
    "total": 1,
    "page": 1,
    "page_size": 20,
    "pages": 1,
    "total_recharged": 100.0
  }
}
```

#### 4.4.4 兑换码列表

- 路径：`GET /api/v1/admin/redeem-codes`

**请求参数（Query）**

| 参数 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| page | int | 否 | 页码 |
| page_size | int | 否 | 每页条数 |
| type | string | 否 | balance / concurrency / subscription / invitation / admin_balance / admin_concurrency |
| status | string | 否 | unused / used / expired / disabled |
| search | string | 否 | 关键字搜索 |
| sort_by | string | 否 | 默认 id |
| sort_order | string | 否 | 默认 desc |

**响应体（data 字段）**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| data.items | array | 兑换码列表（AdminRedeemCode） |
| data.items[].id | int | 兑换码 ID |
| data.items[].code | string | 兑换码 |
| data.items[].type | string | 类型 |
| data.items[].value | number | 面值 |
| data.items[].status | string | 状态 |
| data.items[].used_by | int | 使用人 ID |
| data.items[].used_at | string | 使用时间 |
| data.items[].created_at | string | 创建时间 |
| data.items[].expires_at | string | 过期时间 |
| data.items[].group_id | int | 关联分组 |
| data.items[].validity_days | int | 有效天数 |
| data.items[].notes | string | 备注 |
| data.items[].user | object | 使用人信息 |
| data.total / page / page_size / pages | int | 分页信息 |

**响应示例（美化 JSON）**
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "items": [
      {
        "id": 1,
        "code": "RC-XXXX",
        "type": "balance",
        "value": 100.0,
        "status": "used",
        "used_by": 1,
        "used_at": "2026-12-17T00:00:00Z",
        "created_at": "2026-12-17T00:00:00Z",
        "expires_at": null,
        "group_id": null,
        "validity_days": 0,
        "notes": "",
        "user": {
          "id": 1,
          "email": "user@example.com"
        }
      }
    ],
    "total": 1,
    "page": 1,
    "page_size": 20,
    "pages": 1
  }
}
```

#### 4.4.5 兑换码详情 / 导出

- 详情：`GET /api/v1/admin/redeem-codes/{id}`，响应体为单个 AdminRedeemCode（字段同上）。
- 导出：`GET /api/v1/admin/redeem-codes/export`，返回 CSV，支持同款过滤参数。

#### 4.4.6 用户侧兑换历史

- 路径：`GET /api/v1/redeem/history`

**请求参数（Query）**

| 参数 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| page | int | 否 | 传入则按分页返回；不传则返回近 25 条数组 |
| page_size | int | 否 | 每页条数，最大 100 |

**响应体（data 字段）**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| data | array | 兑换记录数组（RedeemCode） |
| data[].id | int | 记录 ID |
| data[].code | string | 兑换码 |
| data[].type | string | 类型 |
| data[].value | number | 面值 |
| data[].status | string | 状态 |
| data[].used_at | string | 使用时间 |
| data[].created_at | string | 创建时间 |

**响应示例（美化 JSON）**
```json
{
  "code": 0,
  "message": "success",
  "data": [
    {
      "id": 1,
      "code": "RC-XXXX",
      "type": "balance",
      "value": 100.0,
      "status": "used",
      "used_by": 1,
      "used_at": "2026-12-17T00:00:00Z",
      "created_at": "2026-12-17T00:00:00Z",
      "expires_at": null,
      "group_id": null,
      "validity_days": 0
    }
  ]
}
```

#### 4.4.7 两类充值的区分与合并统计

- 直接充值：取 `/admin/payment/orders?order_type=balance` 中有效状态订单，按 `user_id` 汇总 `amount`；其 `recharge_code` 对应一条 balance 兑换记录。
- 兑换码充值：取 `/admin/redeem-codes?type=balance` 中 `status=used` 且 `code` 不对应任何充值订单 `recharge_code` 的记录，按 `used_by` 汇总 `value`；管理员手工调整（`admin_balance`）应单独归类。
- 合并统计时需按上述规则去重，避免「支付履约生成的兑换码」被重复计入兑换码充值。

## 5. 关键数据结构（完整 JSON 示例）

### 5.1 用户对象（dto.User / AdminUser）
```json
{
  "id": 1,
  "email": "user@example.com",
  "username": "demo",
  "role": "user",
  "balance": 0.0,
  "frozen_balance": 0.0,
  "concurrency": 0,
  "status": "active",
  "allowed_groups": [1],
  "total_recharged": 0.0,
  "last_active_at": "2026-12-17T00:00:00Z",
  "created_at": "2026-12-01T00:00:00Z",
  "updated_at": "2026-12-17T00:00:00Z",
  "notes": "",
  "last_used_at": "2026-12-17T00:00:00Z",
  "current_concurrency": 0
}
```

### 5.2 用量明细（AdminUsageLog）
```json
{
  "id": 1,
  "user_id": 1,
  "api_key_id": 1,
  "account_id": 1,
  "request_id": "req-xxxx",
  "model": "claude-sonnet-4",
  "group_id": 1,
  "input_tokens": 0,
  "output_tokens": 0,
  "cache_creation_tokens": 0,
  "cache_read_tokens": 0,
  "input_cost": 0.0,
  "output_cost": 0.0,
  "cache_creation_cost": 0.0,
  "cache_read_cost": 0.0,
  "total_cost": 0.0,
  "actual_cost": 0.0,
  "rate_multiplier": 1.0,
  "billing_type": 0,
  "request_type": "chat",
  "stream": false,
  "duration_ms": 0,
  "created_at": "2026-12-17T00:00:00Z",
  "user": {
    "id": 1,
    "email": "user@example.com"
  },
  "api_key": {
    "id": 1,
    "name": "default"
  }
}
```

### 5.3 兑换码（RedeemCode / AdminRedeemCode）
```json
{
  "id": 1,
  "code": "RC-XXXX",
  "type": "balance",
  "value": 100.0,
  "status": "used",
  "used_by": 1,
  "used_at": "2026-12-17T00:00:00Z",
  "created_at": "2026-12-17T00:00:00Z",
  "expires_at": null,
  "group_id": null,
  "validity_days": 0,
  "notes": "",
  "user": {
    "id": 1,
    "email": "user@example.com"
  }
}
```

### 5.4 支付订单（AdminPaymentOrderResult）
```json
{
  "id": 1,
  "user_id": 1,
  "user_email": "user@example.com",
  "amount": 100.0,
  "pay_amount": 100.0,
  "fee_rate": 0.0,
  "bonus_amount": 0.0,
  "currency": "CNY",
  "recharge_code": "RC-XXXX",
  "out_trade_no": "202612170001",
  "payment_type": "alipay",
  "payment_trade_no": "TRADE-XXXX",
  "order_type": "balance",
  "status": "COMPLETED",
  "refund_amount": 0.0,
  "paid_at": "2026-12-17T00:00:00Z",
  "completed_at": "2026-12-17T00:00:00Z",
  "created_at": "2026-12-17T00:00:00Z",
  "updated_at": "2026-12-17T00:00:00Z"
}
```

## 6. 已知限制与注意事项

1. 角色要求：`/api/v1/admin/**` 需 `admin` 角色 JWT 或管理密钥（`x-api-key`），普通用户 token 会返回 403。
2. 会话绑定：抓取端须固定出口 IP 与 User-Agent，否则会话可能被撤销。
3. 占位/不可用接口：`/admin/users/:id/usage`、`/admin/redeem-codes/stats`、`/admin/dashboard/realtime` 当前返回占位数据，禁止用于真实统计。
4. 错误信封差异：鉴权类错误 `code` 为字符串，业务错误 `code` 为数字，解析时需兼容。
5. 分页上限：`page_size` 最大 1000；导出接口固定取前 10000 条，超量需分页。
6. 币种：支付金额按币种分别返回，跨币种不可直接相加。
7. 统计口径：报表「实际计费」取 `actual_cost` / `total_actual_cost`；「标准计费」取 `cost` / `total_cost`。

## 7. 抓取实现建议（流程）

1. 使用 `{ADMIN_EMAIL}` / `{ADMIN_PASSWORD}` 调用 `POST /api/v1/auth/login` 获取 `access_token` 与 `refresh_token`；定时用 `/auth/refresh` 续期。
2. 统一封装请求头 `Authorization: Bearer {ACCESS_TOKEN}`，固定 User-Agent，设置连接/重试与限流。
3. 按需求分别拉取：总体与时序（4.1）、用户×模型明细（4.2）、用户列表与余额（4.3，按 `pages` 翻页）、充值（4.4，分别取订单与兑换码并去重合并）。
4. 将各接口结果落库并统一时区（建议 `Asia/Shanghai`），保留 `date` 维度以便绘制折线图。
5. 采集完成后统一校验：`total_requests`、`total_tokens`、`total_actual_cost` 在多接口间应可对齐。

