-- 0002_visitor_and_daily —— 访客维度与日聚合
--
-- 本迁移补齐 v0.9.0 的访客维度与聚合表：
--   - `tool_calls` 增加两个**可空**的访客标识列；
--   - `stats_daily` 存按 (日, 分类, 工具) 的聚合；
--   - `stats_daily_visitors` 存按 (日, 分类, 工具) 的去重访客；
--   - `stats_secret` 存本实例的随机密钥，用于派生访客键与日盐。
--
-- 两列都**可空**：历史行没有访客维度，空值**不参与**访客去重。

-- 访客键：浏览器本地随机标识的不可逆哈希，前 16 字节的十六进制。
ALTER TABLE tool_calls ADD COLUMN visitor_key TEXT;

-- 日盐 IP 哈希：IP 经日盐派生后的哈希，前 16 字节的十六进制。
ALTER TABLE tool_calls ADD COLUMN ip_day_hash TEXT;

-- 日聚合表：按 (日, 分类, 工具) 汇总。
CREATE TABLE IF NOT EXISTS stats_daily (
    day               TEXT    NOT NULL,           -- YYYY-MM-DD
    category          TEXT    NOT NULL,           -- 分类
    slug              TEXT    NOT NULL,           -- 工具标识
    calls             INTEGER NOT NULL DEFAULT 0, -- 调用次数
    errors            INTEGER NOT NULL DEFAULT 0, -- 失败次数
    ok_calls          INTEGER NOT NULL DEFAULT 0, -- 成功次数
    total_duration_ms INTEGER NOT NULL DEFAULT 0, -- 耗时合计（毫秒）
    PRIMARY KEY (day, category, slug)
);

-- 日访客去重表：同一 (日, 分类, 工具) 下的独立访客。
--
-- `visitor_key` 存 `coalesce(visitor_key, ip_day_hash)` 的结果：
-- 浏览器标识缺失时回退到日盐 IP 哈希，两者都是伪匿名值。
CREATE TABLE IF NOT EXISTS stats_daily_visitors (
    day         TEXT NOT NULL,
    category    TEXT NOT NULL,
    slug        TEXT NOT NULL,
    visitor_key TEXT NOT NULL,
    PRIMARY KEY (day, category, slug, visitor_key)
);

-- 本实例的随机密钥：用于派生访客键与日盐。
--
-- 只写入**一次**，之后只读；删除数据库会导致访客键变化，累计访客随之重置。
CREATE TABLE IF NOT EXISTS stats_secret (
    id     INTEGER PRIMARY KEY CHECK (id = 1),
    secret BLOB    NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_tool_calls_ts ON tool_calls (ts);
CREATE INDEX IF NOT EXISTS idx_stats_daily_day ON stats_daily (day);
CREATE INDEX IF NOT EXISTS idx_stats_daily_visitors_day ON stats_daily_visitors (day);
