# FreeAPI 目录

本地查询免费 AI API 的 Go 应用。可以按模型或供应商名称搜索，还可以按免费类型、模型能力、供应商和免绑卡筛选。详情提供 RPM、TPM、RPD、TPD、上下文、共享额度、Key 申请入口和原始文档。部分条目只公开了供应商额度或模型示例。

## 启动

Windows 上双击 `FreeAPI.exe`，程序会打开默认浏览器。也可使用 Go 1.22 及以上版本在项目目录运行：

```powershell
go run .
```

默认地址为 `http://127.0.0.1:8765`，该端口被占用时会自动选择可用端口。按 `Ctrl+C` 结束服务。也可以指定本地端口。

```powershell
go run . -addr 127.0.0.1:8766 -no-browser
go build -o FreeAPI.exe .
```

前端和数据都打包在 Go 程序内，无需数据库、API Key 或联网即可浏览。`GET /api/catalog` 支持 `q`、`view=providers`、`tier`、`modality`、`provider`、`nocard=1` 和 `page`。

## 数据来源

- 供应商与部分模型示例来自 [Free LLM API Hub](https://github.com/pacocartones/free-llm-api-hub/tree/1553eebbd72cf0f0a9f1a8e5d1dc913fc54bc6af/data)，快照日期为 2026-11-24。
- 详细模型条目来自 [Free Inference](https://github.com/surendranb/free-inference/tree/34e93254e88a2c495914c86ac23e282c3624e1bc/data)，快照日期为 2026-11-30。仅导入带 API 入口且在来源中标记为活跃的记录，OpenCode Zen 的客户端专享免费项已排除。以供应商与模型名组合去重。页面保留每条记录自己的核验日期。

额度为公开快照资料。实际可用额度、适用模型、重置时间及账号余额以供应商控制台或官方文档为准。更新快照可替换 `data/hub.json` 和 `data/inference.json`，再重新构建。上游 MIT 许可随数据保存在 `data/`，也可以从程序中的“数据来源”打开。
