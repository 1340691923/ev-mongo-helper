# MongoDB Helper - ElasticView插件

## 📖 项目简介

MongoDB Helper 是一个基于 ElasticView 平台的 MongoDB 可视化查询插件，为开发者和管理员提供直观、高效的 MongoDB 数据库管理工具。

## ✨ 主要功能

### 🔍 可视化查询构建
- **智能查询构建器**：通过图形化界面构建复杂的 MongoDB 查询
- **条件筛选**：支持多种操作符（等于、大于、小于、包含、正则等）
- **逻辑组合**：AND/OR 逻辑组合，支持嵌套条件
- **实时预览**：查询语句实时预览和语法验证

### 📊 数据管理
- **数据库操作**：创建、删除、重命名数据库
- **集合管理**：创建、删除、清空、重命名集合
- **文档操作**：增删改查、批量操作、数据导入导出
- **索引管理**：创建、删除、查看索引信息

### 🎯 高级特性
- **智能字段识别**：自动识别字段类型，支持 ObjectId、日期、数字等
- **查询模板**：预设常用查询模板，提高查询效率
- **数据导出**：支持 JSON、CSV 格式导出
- **树形结构**：直观的数据库和集合层级展示
- **搜索过滤**：快速定位数据库和集合

## 🛠️ 技术栈

### 后端
- **Go 1.20+**：高性能后端服务
- **Gin**：轻量级 Web 框架
- **MongoDB Driver**：官方 MongoDB Go 驱动
- **Eve Plugin SDK**：ElasticView 插件开发SDK

### 前端
- **Vue 3**：渐进式 JavaScript 框架
- **Element Plus**：Vue 3 组件库
- **Monaco Editor**：代码编辑器
- **TypeScript**：类型安全的 JavaScript

## 📦 安装要求

### 环境要求
- **Go 版本**：>= 1.20
- **Node 版本**：>= 20.14.0
- **ElasticView**：已启动基座程序

### 开发工具安装
```bash
# 安装 ElasticView 插件开发工具
go install github.com/1340691923/eve-plugin-sdk-go/cmd/ev_plugin_cli@v0.0.20

# 安装 pnpm
npm install -g pnpm
```

## 🚀 快速开始

### 1. 下载依赖

```bash
# 检查项目依赖和环境（项目根目录运行）
ev_plugin_cli doctor 

# 使用 ev_plugin_cli 下载项目依赖
ev_plugin_cli install

# 或者手动安装依赖
# 后端：go mod tidy
# 前端：cd frontend && pnpm install
```

### 2. 开发模式运行

```bash
ev_plugin_cli dev
```

### 3. 构建插件
```bash
# 使用 ev_plugin_cli 构建插件包（自动构建前端和后端）
ev_plugin_cli build

```


## 📁 项目结构

```
mongo-helper/
├── backend/                 # 后端项目目录
│   ├── api/                # 控制器层
│   │   ├── base_controller.go
│   │   └── mongo_query_controller.go
│   ├── dto/                # 数据传输对象
│   │   ├── mongo_metrics_dto.go
│   │   ├── mongo_panel_dto.go
│   │   └── mongo_query_dto.go
│   ├── my_error/           # 自定义异常处理
│   ├── response/           # 响应处理
│   ├── router/             # 路由定义
│   └── utils/              # 工具函数
│       └── bson_converter.go
├── frontend/               # 前端项目目录
│   ├── src/
│   │   ├── api/            # API 接口
│   │   ├── components/     # Vue 组件
│   │   ├── views/          # 页面视图
│   │   └── utils/          # 工具函数
│   ├── package.json
│   └── vite.config.ts
├── main.go                 # 主程序入口
├── plugin.json             # 插件配置
└── README.md
```

## ⚙️ 配置说明

### plugin.json 配置
```json
{
  "developer": "官方插件开发者",
  "version": "0.0.2",
  "plugin_name": "MongoDB小助手",
  "plugin_alias": "mongo-helper",
  "frontend_debug": true,
  "frontend_dev_port": 7002,
  "frontend_routes": [
    {
      "path": "mongo-query",
      "name": "mongo-query",
      "meta": {
        "title": "可视化查询",
        "icon": "el-icon-search"
      }
    }
  ]
}
```

## 🔧 开发指南

### 使用 ev_plugin_cli 开发
```bash
# 检查项目依赖和环境
ev_plugin_cli doctor

# 下载项目依赖
ev_plugin_cli install

# 启动开发模式（同时启动前后端，自动监听文件变化）
ev_plugin_cli dev

# 构建插件（自动构建前端和后端）
ev_plugin_cli build

# 查看帮助
ev_plugin_cli --help
```

### 后端开发
- 控制器位于 `backend/api/` 目录
- DTO 结构体位于 `backend/dto/` 目录
- 路由配置在 `backend/router/` 目录

### 前端开发
- 页面组件位于 `frontend/src/views/` 目录
- 通用组件位于 `frontend/src/components/` 目录
- API 接口位于 `frontend/src/api/` 目录

## 📝 使用说明

### 安装插件到 ElasticView
```bash
# 手动安装：将构建的插件文件复制到 ElasticView 的 plugin 目录
# 或者通过 ElasticView 管理界面安装插件
```

### 连接 MongoDB
1. 启动 ElasticView 基座程序
2. 安装并启动 MongoDB Helper 插件
3. 在插件界面配置 MongoDB 连接信息

### 执行查询
1. 在左侧树形结构中选择数据库和集合
2. 使用查询构建器设置筛选条件
3. 点击执行查询查看结果
4. 支持导出查询结果为 JSON 或 CSV 格式

### 数据管理
- **创建数据库**：右键点击根节点选择创建数据库
- **创建集合**：右键点击数据库节点选择创建集合
- **管理文档**：在查询结果中进行增删改操作
- **管理索引**：在集合详情中查看和管理索引


## 🙏 致谢

- [ElasticView](https://github.com/1340691923/ElasticView) - 提供优秀的插件开发平台
- [MongoDB](https://www.mongodb.com/) - 强大的 NoSQL 数据库
- [Vue.js](https://vuejs.org/) - 渐进式 JavaScript 框架
- [Element Plus](https://element-plus.org/) - Vue 3 组件库

## 📞 联系方式

如有问题或建议，请通过以下方式联系：

- 提交 Issue：[GitHub Issues](https://github.com/your-repo/mongo-helper/issues)
- 微信：qq1340691923

---

⭐ 如果这个项目对您有帮助，请给我们一个Star！
