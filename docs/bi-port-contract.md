# 报表报告(BI)移植契约

前端调用 `apiRequest` 走 `/api/v1`，统一包络 `{code,message,data}`。所有接口需要登录；
写接口使用 `guard.Require("sys:bi_*:*")`（权限码见 0003_bi.sql）。

## 通用

- 主键 `id` varchar(36)（`ids.New()`）。
- 归属人 = `created_by`；`share` 0/1 公开；`status` 0/1。
- 可见范围：本人 / `share=1` / 收到 `bi_share` 授权（`to_user_id = 当前用户` 且 `permission=ALLOW`；关系表硬删，无软删/停用行）/ 管理员。
- 管理权：管理员或本人。列表/详情返回 `canManage`。
- 时间字段 ISO 字符串：`createdAt` / `updatedAt`。
- 列表返回 `{rows,total}`；分页可选 `page/pageSize/keyword`。

## 数据源 `/bi/data-sources`

- `GET /bi/data-sources?keyword=&page=&pageSize=` → `{rows:DataSourceRow[],total}`
- `GET /bi/data-sources/{id}`、`POST /bi/data-sources`、`PUT /bi/data-sources/{id}`、`DELETE /bi/data-sources/{id}`
- `POST /bi/data-sources/probe` body `{id?, sourceType, connection?}` → `{ok, message, elapsedMs}`
- `GET /bi/data-sources/{id}/schema` → `{tables:[{name,comment,columns:[{name,type,comment,isPrimaryKey}]}]}`
- `GET /bi/data-sources/importable`（登录 + BI 读页面权限）→ `{databases, rawSources, subjects}`，见下
- `POST /bi/data-sources/import`（`sys:bi_datasource:add`）body `{items:[{kind:'database'|'raw'|'subject',refId}]}`（1~50 项）→ `{rows:DataSourceRow[], skipped:[{refId,reason}]}`

`DataSourceRow = {id,name,sourceType,refId,refName,connection:{host,port,database,username,password},share,status,createdAt,updatedAt,createdBy,createdByName,canManage}`

- `sourceType ∈ 'mysql'|'postgresql'|'internal_raw'|'internal_subject'`。
- 普通创建/更新接口仍只接受 `mysql`/`postgresql`，不能直接创建内置数据源；内置数据源通过 `POST /bi/data-sources/import` 生成。
- 引用型数据源 `refId` 非空：
  - `mysql`/`postgresql`：引用数据系统 `data_source`（类型 database）的 id；连接的真实 host/port/database/username/password 实时取 `data_source.config_json.database`（`name`→`database`、`user`→`username`，`type` 为空按 mysql）；接口返回 password 始终置空，探测/查询用真实密码。
  - `internal_raw`：引用数据系统 `data_source` 的 id，字段取 `config_json.fields`。
  - `internal_subject`：引用数据系统 `data_subject_type.code`，字段取 `fields_json`。
- 更新引用型/内置数据源时只允许修改 `name`/`share`/`status`，请求里的 `sourceType`/`connection` 变更会被忽略。
- `refName`：引用数据源名称 / 主体类型名称；引用的数据源或主体类型已删除时返回「引用已失效」。
- 编辑普通数据源时 connection.password 留空表示不修改。
- 内置数据集探测直接返回 `{ok:false,message:'内置数据集无需测试连接'}`；引用型数据库源用实时解析的连接探测。
- Schema：外部/引用型读取真实库表结构；`internal_raw` 返回虚拟表 `data_raw`（`config_json.fields` → name/type=text/comment，加系统列 `source_time` datetime、`source_key` text、`created_at` datetime、`updated_at` datetime、`id` text）；`internal_subject` 返回虚拟表 `data_subject`（`fields_json` → name/原 type/comment，加系统列 `updated_at`/`created_at`/`id`）。与系统列重名的业务字段会被系统列覆盖。引用的数据源/主体类型不存在或已删返回 404。
- `POST /bi/data-sources/{id}/field-values`（登录 + BI 读页面权限）用于分组映射填充候选值：
  - body：`{tableName, field, limit?}`；`tableName` 必填 max-length 128，`field` 必填 max-length 128，`limit` 可选 1..200（缺省 100，越界返回 400）。
  - `field` 支持裸字段或 `main.字段`，`main.` 前缀会被去掉；外部数据源按标识符白名单校验并加方言引号，内置数据集按虚拟表字段白名单校验（未知字段、错误主表名返回 400）。
  - 响应：`{values:[{value,count}], truncated}`，按 `count` 降序；`values` 为空时返回 `[]`（非 null）；`truncated` 表示去重值数超过 `limit`（查询 `limit+1` 判断）。
  - 空值（`NULL` 与空字符串 `''`）被忽略；内置数据集只统计 `status=1` 且未删除、属于当前引用来源的数据；外部源仅执行只读 `SELECT` 聚合（`CAST(col AS CHAR/TEXT)`、`GROUP BY`、`ORDER BY COUNT(*) DESC`）。
  - 提取到的值不做长度截断（保留原值）；映射规则保存时仍受 `source/target` 的 `max-length:191` 校验约束。
  - 响应示例：`{"values":[{"value":"华东","count":3},{"value":"华南","count":2}],"truncated":false}`

`GET /bi/data-sources/importable` 返回：
```json
{
  "databases": [{"sourceId","name","engine","host","port","database","username","share","imported"}],
  "rawSources": [{"sourceId","name","sourceType","fieldCount","rowCount","imported"}],
  "subjects": [{"code","name","fieldCount","rowCount","imported"}]
}
```
- 可见性沿用数据系统口径：`data_source` 未删且（本人 / `share=1` / 管理员）；主体类型启用且未删；不要求数据系统菜单权限。
- `rowCount` 只统计 `status=1` 且未删的 `data_raw`（按 `source_id`）/`data_subject`（按 `subject_type`）。
- `imported` 表示当前用户已有同 `source_type + ref_id` 的未删除 BI 数据源。
- `POST /bi/data-sources/import`：同名默认取来源名称、`share=0`、`status=1`；同用户已存在相同 `source_type + ref_id` 则跳过；单项失败（不存在/不可见/类型不符）只记入 `skipped`，不影响整批，重复导入不报错。

## 分组映射 `/bi/group-mappings`

- `GET`（keyword）、`GET /{id}`、`POST`、`PUT /{id}`、`DELETE /{id}`
- Row = 通用字段 + `config: [{source,target}]`

## 筛选条件 `/bi/filters`

- `GET`、`GET /{id}`、`POST`、`PUT /{id}`、`DELETE /{id}`
- `config = {dataSourceId, mainTableName, joins:[{type:'INNER JOIN'|'LEFT JOIN'|'RIGHT JOIN', table, alias, on}], conditions: ConditionNode}`

条件节点：
- 组：`{logic:'AND'|'OR', items: ConditionNode[]}`
- 叶子：`{field, operator, value?}`；operator ∈ `= != >= <= IN NOT IN IS NULL IS NOT NULL LIKE BETWEEN`
  - 单值：string/number/boolean；IN/NOT IN：数组；BETWEEN：`[start,end]`；IS NULL/IS NOT NULL：无 value

## 指标 `/bi/metrics`

- `GET`（scope=all|owned|sharedByMe|sharedToMe）、`GET /{id}`、`POST`、`PUT /{id}`、`DELETE /{id}`
- `POST /bi/metrics/preview` body `{config, timeRange?, page?, pageSize?, groupValue?}` → `PreviewResult`（不落库，编辑器实时预览）
- `POST /bi/metrics/{id}/query` body `{timeRange?, page?, pageSize?, groupValue?}` → `PreviewResult`

`MetricConfig`：
```json
{
  "dataSourceId": "...",
  "mainTableName": "orders",
  "searchTimeField": "main.created_at",
  "groups": [{"field":"region","groupMappingId":"","forceFill":false}],
  "aggregation": [{"type":"SUM","field":"amount"}],
  "filter": {"joins":[],"conditions":{"logic":"AND","items":[]}},
  "total": [{"variant":"current","strategy":"SUM"}],
  "defaultTimeRange": {"startTime":"2026-01-01","endTime":"2026-01-31"}
}
```
聚合类型 `SUM|AVG|COUNT|MAX|MIN`（COUNT 无 field）。`aggregation` 字段为数组但**仅支持恰好一个主聚合**（数组长度必须为 1；0 条或多条都会被后端校验拒绝），查询引擎只使用该主聚合。变体 `current|ly|lp|yoy|mom|share`；合计策略再加 `NONE`。

`PreviewResult`：
```json
{
  "rows":[{"group":"华东","current":100,"ly":90,"lp":95,"yoy":0.111,"mom":0.05,"share":0.4}],
  "total":{"group":"合计","current":100,"ly":90,"lp":95,"yoy":0.111,"mom":0.05,"share":0.4},
  "columns":["group","current","ly","lp","yoy","mom","share"],
  "meta":{"startTime":"2026-01-01","endTime":"2026-01-31"}
}
```
- `ly` = 去年同期（往前 1 年同区间），`lp` = 上一周期（往前一个区间长度）；
- `yoy = (current-ly)/ly`，`mom = (current-lp)/lp`，`share = current / 全部 current 求和`，分母为 0 时为 null。
- 分组字段绑定 `groupMappingId` 时按映射 target 归并；`forceFill=true` 时补齐映射中所有 target 行（缺的数值为 0）。多分组字段用 `\u0000` 连接。

## 报表 `/bi/sheets`

- `GET`（scope）、`GET /{id}`、`POST`、`PUT /{id}`、`DELETE /{id}`
- `POST /bi/sheets/preview` body `{columns:[{columnId,metricId,timeRange}], total?}` → `{rows: Record<columnId, PreviewRow[]>, totals: Record<columnId, PreviewRow>}`
- `GET /bi/sheets/{id}/compat?newMetricId=...` → `{ok, reason?}`

`SheetConfig`：
```json
{
  "columns": [
    {"id":"col-1","label":"地区","mode":"group","data":{}},
    {"id":"col-2","label":"销售额","mode":"metric","data":{"id":"metric-id","variant":"current"}},
    {"id":"col-3","label":"自定义","mode":"user","data":{"values":{}}},
    {"id":"col-4","label":"公式","mode":"formula","data":[{"type":"ref","columnId":"col-2"},{"type":"op","operator":"+"},{"type":"num","value":1}]}
  ],
  "total": {"enabled":false,"strategies":{}},
  "appearance": {}
}
```
列节点可有 `children` 组成多级表头（父节点无 mode）；`format:{prefix,suffix}`。

## 报告 `/bi/reports`

- `GET`、`GET /{id}`、`POST`、`PUT /{id}`、`DELETE /{id}`、`POST /{id}/clone`
- `ReportConfig = {components: ReportComponent[], canvas:'grid'|'white'|'dot'|'transparent', width:number, height:number}`
- 组件 `type ∈ title|text|line|bar|pie|digit|sheet`，含 `id,x,y,w,h` 与 `metricId?`、`variants?`、`fixedTimeRange?`、`appearance?` 等；前端渲染时按组件里 `metricId` 调 `/bi/metrics/{id}/query`。

## 分享 `/bi/shares`

- `GET /bi/shares?direction=from|to` → rows（含 `targetType,targetId,targetName,toUser,fromUser,permission,parentShareId,childCount,createdAt`）
- `POST /bi/shares` body `{targetType,targetId,toUserIds:[],permission,parentShareId?}` → rows
- `DELETE /bi/shares/{id}`（撤销，仅发起人/管理员）
- `GET /bi/shares/grantees?targetType=&targetId=` → `[{shareId,userId,userName,userEmail,permission}]`
- `POST /bi/shares/revoke-grant` body `{targetType,targetId,toUserId}`
- 分享创建后给接收人写 `sys_notification`（经 notice 服务或直接落通知事件）。

## 评论 `/bi/comments`

- `GET /bi/comments?targetType=&targetId=` → 根评论含 `replies`、`user{id,name,email}`
- `POST /bi/comments` body `{targetType,targetId,content,parentId?,mentions?:string[]}`
- `DELETE /bi/comments/{id}`（本人/管理员，软删）
