# GoShop · GoFrame 网购系统（MVP）

基于 GoFrame v2 的电商后端 MVP，已跑通「注册 → 浏览商品 → 加购物车 → 下单 → 支付」闭环，
并附带两个原生 JS 页面：商城前台与后台管理。

## 环境要求

| 组件 | 版本 |
| --- | --- |
| Go | 1.27 |
| MySQL | 8.4 LTS（utf8mb4，时区 +08:00） |
| GoFrame CLI | v2.10.3（与框架版本保持一致） |

```bash
gf version     # 版本不一致时：go install github.com/gogf/gf/cmd/gf/v2@latest
```

## 快速开始

1. 建库并导入结构与演示数据：

```bash
mysql -h 127.0.0.1 -uroot -p gfstudy < manifest/sql/schema.sql
mysql -h 127.0.0.1 -uroot -p gfstudy < manifest/sql/seed.sql
```

2. 准备本地配置（含密码，不入库）：

```bash
cp manifest/config/config.example.yaml manifest/config/config.yaml
# 修改数据库账号密码
```

3. 配置实验三的邮件功能

   - 已有数据库执行一次 `manifest/sql/upgrade/20261215_email_auth.sql`。新建数据库导入 `schema.sql` 即可。
   - 在本地 `config.yaml` 填写 `mail.address`（隐式 TLS SMTP 地址，通常为 `主机名:465`）、`mail.username`、`mail.password`（SMTP 授权码）和 `mail.from`（发件地址）。
   - `auth.jwtSecret` 填至少 32 字节的随机密钥。留空时每次启动生成进程内密钥，服务重启后需要重新登录。
   - 已有演示账号继续用用户名登录。通过邮件验证注册的账号可用邮箱登录和重置密码。

4. 启动

```bash
go run .                 # 或双击 scripts/start-dev.bat
```

- 商城首页：http://127.0.0.1:8000/
- 后台管理：http://127.0.0.1:8000/admin.html
- 接口文档：http://127.0.0.1:8000/swagger/
- OpenAPI：http://127.0.0.1:8000/api.json

新库的 `seed.sql` 提供演示商品和分类。首次进入管理后台时，先通过商城注册自己的账号，再由数据库管理员给该账号授予角色（将 `YOUR_USERNAME` 替换为实际用户名）。

```sql
UPDATE `user` SET role = 1 WHERE username = 'YOUR_USERNAME';
```

## 目录结构（GoFrame 官方分层）

```
api/                    接口契约：Req/Res + g.Meta 路由标签
  └── <模块>/v1/        各版本入参出参
internal/
  ├── cmd/              路由装配、中间件挂载
  ├── consts/           项目常量：订单状态、商品上下架状态
  ├── controller/       控制器：只做参数接收与响应组装
  ├── dao/              数据访问（gf gen dao 生成）
  ├── logic/            业务实现（init() 中向 service 注册）
  ├── middleware/       HTTP 中间件：登录态校验
  ├── model/            业务 DTO（跨层复用）
  │   ├── do/           写入模型（生成）
  │   └── entity/       表结构实体（生成）
  └── service/          业务接口（gf gen service 生成）
manifest/
  ├── config/           运行配置
  ├── deploy/           k8s 部署模板
  └── sql/              建表与种子数据
resource/public/        前端页面：index.html 商城、admin.html 后台
utility/                通用工具（金额分换算等）
```

依赖方向：`controller → service（接口） → logic（实现） → dao`，controller 不直接碰 dao。

## 接口一览

| 模块 | 接口 | 说明 |
| --- | --- | --- |
| 用户 | `POST /user/register`、`POST /user/login`、`POST /user/logout`、`GET /user/info`、`POST /user/profile`、`POST /user/password` | 邮箱验证码注册、用户名或邮箱登录并签发 JWT；支持修改资料及密码 |
| 分类 | `GET /category/list` | 二级分类，深度优先排序 |
| 商品 | `GET /goods/list`、`GET /goods/detail`、`GET /goods/reviews` | 仅返回上架商品；详情带评分汇总 |
| 购物车 | `POST /cart/add|update|delete|clear`、`GET /cart/list` | 需登录 |
| 订单 | `POST /order/create|pay|cancel|review`、`GET /order/list|detail` | 需登录 |
| 后台 | 见下方「后台管理」 | 需登录 + 管理员 |

统一响应体：`{"code":0,"message":"OK","data":{...}}`，由 `ghttp.MiddlewareHandlerResponse` 输出。

## 实验三商品 REST API

| 方法与路径 | 权限 | 成功响应 |
| --- | --- | --- |
| `GET /api/goods` | 公开 | `200 OK`，分页 JSON |
| `GET /api/goods/{id}` | 公开 | `200 OK`，商品 JSON |
| `POST /api/goods` | 管理员 | `201 Created`，商品 ID 和 `Location` 响应头 |
| `PUT /api/goods/{id}` | 管理员 | `200 OK`，商品 ID |
| `DELETE /api/goods/{id}` | 管理员 | `204 No Content` |

参数无效、未登录、权限不足和商品不存在分别返回 `400`、`401`、`403`、`404`。错误 JSON 包含 `status` 和 `message`。登录响应中的 `data.token` 可用作 `Authorization: Bearer <token>`，网页通过 HttpOnly Cookie 携带 JWT。

邮箱验证码由 `POST /user/email-code` 发起，`purpose` 取 `register` 或 `reset`。验证码有效期 5 分钟，同一邮箱和用途最多每 60 秒发送一次，允许 5 次验证尝试。注册提交 `email`、`code`、`username`、`password`，可选 `nickname`。重置提交 `email`、`code`、`password` 到 `POST /user/password/reset`。
## 后台管理

入口 `http://127.0.0.1:8000/admin.html`，商城页右上角也会给管理员显示「管理后台」入口。

**权限模型**：`user.role` 字段（0 普通用户 / 1 管理员）。鉴权时从数据库读取角色，
所以管理员被降权后立即生效，不用等会话过期。三道关口：

| 情形 | 返回 |
| --- | --- |
| 未登录 | `code: 61`（请先登录） |
| 已登录但非管理员 | `code: 40301`（需要管理员权限） |
| 管理员 | 正常数据 |

中间件挂载顺序在 `internal/cmd/cmd.go`：`MiddlewareHandlerResponse` → `Auth` → `Admin`。

`Auth` 验证 JWT 的签名和有效期，并从数据库读取账号状态、密码版本和角色。禁用、降权或重置密码会影响后续请求。

**接口**（统一前缀 `/admin`）：

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/admin/stats` | 概览：今日订单/销售额、待发货、累计订单、在售商品、用户数 |
| GET | `/admin/goods/list` | 商品列表，含下架商品，支持关键字/分类/状态筛选 |
| POST | `/admin/goods/save` | 新建或编辑商品（`id` 为空即新建） |
| POST | `/admin/goods/status` | 上下架 |
| POST | `/admin/goods/delete` | 删除商品（同时清理购物车引用，订单快照不受影响） |
| GET | `/admin/category/list` | 分类列表，含停用分类，带商品数与子分类数 |
| POST | `/admin/category/save` | 新建或编辑分类（`id` 为空即新建，仅支持两级） |
| POST | `/admin/category/delete` | 删除分类（有子分类或商品时拒绝，返回具体原因） |
| GET | `/admin/order/list` | 全站订单，支持状态/订单号/收货人筛选；带 `userId` 时只看该用户的订单 |
| GET | `/admin/order/detail` | 单笔订单明细（含商品快照与下单人），不受用户限制 |
| POST | `/admin/order/ship` | 发货：已付款 → 已发货 |
| POST | `/admin/order/finish` | 完成：已发货 → 已完成 |
| GET | `/admin/user/list` | 用户列表，支持关键字/角色/状态筛选，带订单数与累计消费 |
| POST | `/admin/user/create` | 新建用户：用户名、初始密码、昵称、邮箱、手机号、角色、状态 |
| POST | `/admin/user/save` | 编辑用户：昵称、邮箱、手机号、角色、启用/禁用 |
| POST | `/admin/user/reset-password` | 重置密码（管理员无需知道原密码） |
| GET | `/admin/review/list` | 评价列表，支持状态/星级/商品/关键字（内容、商品名、用户名）筛选 |
| POST | `/admin/review/status` | 显示或隐藏评价（1 显示 / 0 隐藏） |

**给已有环境升级**：

```bash
# 旧库没有 role 字段时先加列
mysql -h 127.0.0.1 -u root -p gfstudy < manifest/sql/upgrade/20261028_user_role.sql

# 建立 admin 管理员账号，并收回 alice 的管理员权限
mysql -h 127.0.0.1 -u root -p gfstudy < manifest/sql/upgrade/20261028_admin_role.sql

# 商品评价表
mysql -h 127.0.0.1 -u root -p gfstudy < manifest/sql/upgrade/20261029_goods_review.sql
```

第二个脚本用 `INSERT ... ON DUPLICATE KEY UPDATE`，所以 admin 已存在时不会覆盖它的密码，
只纠正 `role`/`status`；脚本里的哈希对应演示密码，仅适合本地开发环境。

手工指定管理员：`UPDATE user SET role = 1 WHERE username = 'xxx';`

**数据库外键**（2026-12 补充）：业务关联由数据库兜底。应用层校验是第一道，外键是第二道——
绕过代码直接改库时也能拦住孤儿数据。

| 外键 | 删除策略 | 含义 |
|---|---|---|
| `goods.category_id → category.id` | RESTRICT | 分类下有商品，不能删 |
| `cart.user_id → user.id` | CASCADE | 删用户时清空购物车 |
| `cart.goods_id → goods.id` | CASCADE | 删商品时清空对应购物车项 |
| `orders.user_id → user.id` | RESTRICT | 有订单的用户不能删，历史必须留 |
| `order_item.order_id → orders.id` | CASCADE | 删订单连带明细 |
| `order_item.goods_id → goods.id` | RESTRICT | 有订单的商品不能物理删除，只能下架 |
| `goods_review.order_item_id → order_item.id` | CASCADE | 删明细连带评价 |
| `goods_review.user_id → user.id` | RESTRICT | 有评价的用户不能删 |

**不加外键的三类**：`category.parent_id`（顶级分类用 `0` 作哨兵值，与自引用外键冲突）、
`goods_review.goods_id` 和 `goods_review.order_id`（可由 `order_item_id` 推导的冗余字段）。

一致性巡检脚本：`tools/dbq/orphan_check.sql`（9 项孤儿检查，全部返回 0 行即为健康）。

**分类管理的约束**（logic 层先校验，不靠前端拦；数据库外键兜底）：

- 只支持两级。父分类必须存在且自身是顶级分类；已经有子分类的分类不能被挂到别的分类下。
- 同一父级下不允许重名（避免前台出现两个一样的筛选项）。
- 删除前检查子分类与商品：有就拒绝并说明具体数量，避免产生孤儿分类或空分类的商品。
- 顶级分类的「商品数」会累加子分类，否则父分类永远显示 0 件，看起来像统计错误。
- 停用只是后台标记：前台 `/category/list` 不再返回，但商品仍保留在该分类下，后台也能看到。

**用户管理的约束**：

- **邮箱与手机号是可选但唯一的**。留空时写入 `NULL` 而不是空字符串——这两列是
  `UNIQUE` 且允许 `NULL`，多个 `NULL` 互不冲突；若存空串，第二个不填邮箱的账号就会撞唯一键。
  因此保存时统一走 `nullableContact()` 转换，编辑里清空字段能真正清掉。
- 页面上的「快捷启用/禁用」会把昵称、邮箱、手机号原样回传：`save` 是整体覆盖，
  漏传等于把这些字段清空。
- 新建用户与注册接口共用同一套用户名/密码长度校验，邮箱格式用 `email` 规则、
  手机号用 `phone-loose`（`1[3-9]` 开头 11 位，不写死号段，新号段不用改代码）。
- 编辑时用户名只读——它是登录身份，改名会让对方无法用原账号登录。
- 不能降级或禁用**当前登录的账号**，否则会把自己锁在后台外面。
- 不能让系统失去最后一名可用管理员（降级/禁用前会数一遍剩余管理员）。
- 昵称留空时自动回退成用户名，避免列表里出现空白行。
- 累计消费只统计已付款、已发货、已完成的订单，待付款和已取消不计入。
- 重置密码后原密码立即失效，但不会踢掉已登录的会话；要立刻断开请先禁用再启用该账号。
- 用户管理表格每行的「订单」可以下钻到该用户全部订单（复用 `/admin/order/list?userId=`），
  点「明细」再看单笔订单的商品快照。订单管理页每行也有同样的「明细」按钮。

**用户自助改资料**（`POST /user/profile`）：

- 只开放昵称、邮箱、手机号三项。用户名是登录身份，角色与状态是管理员权限，都不在可改范围内，
  所以即便前端被篡改也越不了权。
- 个人资料接口校验当前 JWT 和账号状态。资料页的邮箱是联系邮箱，通过注册验证的邮箱用于登录和重置密码。
- 邮箱/手机号的唯一性校验排除自己（`checkContactUnique(..., id)`），否则原样提交会被判重复。

**用户自助改密码**（`POST /user/password`）：

- **必须验原密码**。只凭会话不够——别人碰一下没锁屏的浏览器，就能把密码换成自己的。
- 校验顺序：账号存在且未禁用 → 原密码 `bcrypt.CompareHashAndPassword` 通过 → 新密码不能与原密码相同。
  原密码错、新旧相同都返回 `code 51` 并给出具体原因，前端直接显示在表单下方。
- 新密码走与注册同一套规则（6-32 位）并重新 bcrypt 哈希，**绝不落明文**。
- 验证原密码并修改成功后，当前浏览器收到新 JWT。其他设备的旧 JWT 随密码更新失效。
- 与后台「重置密码」的分工：用户自己改要验原密码，管理员重置不需要（客服场景，管理员也不知道原密码）。

## 商品评价

写入在订单侧（`POST /order/review`），读取在商品侧（`GET /goods/reviews`），逻辑都收在
`internal/logic/review`，goods / order 两个控制器都调 `service.Review()`。

**约束**（logic 层校验，唯一键与外键兜底）：

- **一条订单明细只能评一次**。`goods_review.order_item_id` 上有唯一键，先 `Count()` 给人话提示，
  并发撞车时靠唯一键兜底，把 `Duplicate entry` 转成同一句「该商品已经评价过了」。
- **只有已完成（status=3）的订单能评**，否则下单当天就能刷好评。
- 用**订单明细 ID** 定位商品，而不是前端传 goodsId：少一个可被伪造的参数，
  也天然支持「同一商品在不同订单里各评一次」。
- 不是自己的明细统一返回「订单明细不存在」，不透露别人的订单里有没有这件商品。
- 评分 1-5 必填，内容选填且最多 500 字，支持匿名。

**读取**：

- 汇总用一次 `GROUP BY rating` 算出平均分、总条数、各星级分布，不逐条累加；平均分保留一位小数。
- 列表分页，星级筛选（`rating=0` 表示全部），汇总数字**不受筛选影响**，始终是全局的。
- 匿名评价在接口层就把昵称替换成「匿名用户」并只返回 `anonymous` 标记，**不下发 user_id**。
- 昵称批量取一次（避免 N+1）；用户已被删除时显示「已注销用户」，不留空白。
- 详情接口 `GET /goods/detail` 直接带 `rating` / `reviewCount`，前端画星级不用额外请求。
- 订单详情里每条明细带 `orderItemId` 与 `reviewed`，前端据此决定显示「评价」还是「已评价」。

**后台审核**（`GET /admin/review/list` + `POST /admin/review/status`）：

- 隐藏/显示是软操作，`status` 一条记录说了算：前台列表与评分汇总都只算 `status=1`，隐藏后立即从前台消失。
- 后台列表用一次 `LEFT JOIN goods / user` 带上商品名与评价人，避免逐条回查；商品被物理删除时显示「商品已删除」。
- 与前台列表相反，**后台不替换匿名昵称**——管理员需要知道是谁评的，只有前端加了个「匿名」标记。
- 顶部的「显示中 / 已隐藏」计数刻意**不跟随状态筛选**，否则切到「已隐藏」时另一个数字会变 0，看起来像统计错误。
- 支持按状态、星级、商品、关键字（评价内容 / 商品名 / 用户名）筛选，分页与其他后台列表一致。

**其它**：

- 评价内容是唯一由用户自由填写并回显的字段，前端渲染前统一走 `esc()` 转义，别直接拼 HTML。
- 隐藏只是不展示，不改评分数据；把一条 1 星评价隐藏后，商品平均分会立刻重算（这是故意的，运营风险评价可下架）。

## 代码生成约定

以下文件由 CLI 生成维护，**不要手改**（改动会被覆盖）：

```bash
gf gen ctrl      # api/<模块>/<模块>.go 接口 + api/<模块>/v1 骨架
gf gen dao       # internal/dao、internal/model/do、internal/model/entity
gf gen service   # internal/service 接口 + internal/logic/logic.go 聚合注册
```

- 新增接口：先在 `api/<模块>/v1/` 写 Req/Res（含 `g.Meta` 路由标签），再 `gf gen ctrl` 生成骨架，最后填 controller 与 logic。
- `gf gen service` 按 `logic` 包的 `sXxx` 结构体方法生成接口，改接口签名后必须重跑。
- `internal/service`、`internal/logic` 之外的文件属于手写区。

## 关键实现约定

- **金额用整数分**：`utility/money` 做元/分换算，避免 float64 累加误差。
- **防超卖**：扣库存用 `Where("stock >= ?", n).Decrement(...)` 条件更新，影响行数为 0 即回滚事务。
- **订单快照**：`order_item` 存商品名/封面/单价，商品后续改价不影响历史订单。
- **越权防护**：所有写操作都带 `user_id` 条件，查不到统一返回「不存在」。
- **错误码**：业务错误用 `gerror.NewCode(gcode.Code...)`，由响应中间件统一格式化。
- **时区**：DSN 带 `loc=Local&parseTime=true`，否则 datetime 会差 8 小时。
- **状态流转靠条件更新**：发货/完成/取消都带 `WHERE status = 原状态`，重复点击第二次影响 0 行，
  天然幂等，不需要额外加锁。

## 说明

静态资源当前从 `resource/public` 目录读取（便于前端热改）。如需单文件部署，
可执行 `gf pack resource internal/packed/packed.go` 并在 `main.go` 空白导入 `internal/packed`，
把资源内嵌进二进制——代价是前端改动后需要重新打包。
