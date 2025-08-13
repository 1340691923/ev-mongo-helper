// ElasticView插件路由配置包 - 负责注册插件的HTTP接口路由
package router

import (
	"ev-plugin/backend/api"      // 导入API控制器包
	"ev-plugin/backend/response" // 导入响应处理包

	"github.com/1340691923/eve-plugin-sdk-go/backend/web_engine" // 导入ElasticView插件SDK的Web引擎
)

// WebServer 结构体 - 插件Web服务器的核心结构
// 包含Web引擎和各种控制器的实例
type WebServer struct {
	engine *web_engine.WebEngine // ElasticView插件SDK提供的Web引擎实例

	mongoQueryController *api.MongoQueryController // MongoDB可视化查询控制器
}

// NewWebServer 构造函数 - 使用依赖注入模式创建WebServer实例
// 参数 app: ElasticView插件SDK提供的Web引擎实例
// 返回值: 初始化完成的WebServer实例
func NewWebServer(app *web_engine.WebEngine) *WebServer {
	baseController := api.NewBaseController(response.NewResponse()) // 创建基础控制器，注入响应处理器

	mongoQueryController := api.NewMongoQueryController(baseController) // 创建MongoDB可视化查询控制器，注入基础控制器
	return &WebServer{
		engine:               app,                  // 注入Web引擎
		mongoQueryController: mongoQueryController, // 注入MongoDB可视化查询控制器
	}
}

// NewRouter 函数 - ElasticView插件路由注册的入口函数
// 这个函数会被主程序调用，用于注册插件的所有HTTP接口路由
// 参数 engine: ElasticView插件SDK提供的Web引擎实例
func NewRouter(engine *web_engine.WebEngine) {

	// 创建WebServer实例，完成依赖注入
	webSvr := NewWebServer(engine)

	// MongoDB查询相关路由
	mongoQueryGroup := engine.Group("可视化查询", "/api/mongo_query")
	{
		mongoQueryGroup.POST(false, "列出MongoDB数据库", "/ListDatabases", webSvr.mongoQueryController.ListDatabasesAction)
		// 注册列出集合接口 - POST方法，路径/api/ListCollections，处理器为ListCollectionsAction
		mongoQueryGroup.POST(false, "列出MongoDB集合", "/ListCollections", webSvr.mongoQueryController.ListCollectionsAction)

		// MongoDB表格操作API路由
		mongoQueryGroup.POST(false, "查询文档", "/FindDocuments", webSvr.mongoQueryController.FindDocumentsAction)

		mongoQueryGroup.POST(false, "预览查询语句", "/build_query", webSvr.mongoQueryController.BuildQueryAction)
		mongoQueryGroup.POST(false, "获取集合字段", "/get_collection_fields", webSvr.mongoQueryController.GetCollectionFieldsAction)
		mongoQueryGroup.POST(false, "获取集合索引", "/get_collection_indexes", webSvr.mongoQueryController.GetCollectionIndexesAction)
		mongoQueryGroup.POST(false, "导出文档", "/export", webSvr.mongoQueryController.ExportDataAction)
		// 新增创建功能路由
		mongoQueryGroup.POST(true, "创建集合", "/create_collection", webSvr.mongoQueryController.CreateCollectionAction)
		mongoQueryGroup.POST(true, "创建文档", "/create_document", webSvr.mongoQueryController.CreateDocumentAction)
		// 新增删除功能路由
		mongoQueryGroup.POST(true, "修改文档", "/update_document", webSvr.mongoQueryController.UpdateDocumentAction)

		mongoQueryGroup.POST(true, "删除文档", "/delete_document", webSvr.mongoQueryController.DeleteDocumentAction)
		mongoQueryGroup.POST(false, "导出集合", "/export_collection", webSvr.mongoQueryController.ExportCollectionAction)
		mongoQueryGroup.POST(true, "导入集合", "/import_collection", webSvr.mongoQueryController.ImportCollectionAction)
		mongoQueryGroup.POST(true, "重命名集合", "/rename_collection", webSvr.mongoQueryController.RenameCollectionAction)
		mongoQueryGroup.POST(true, "删除集合", "/delete_collection", webSvr.mongoQueryController.DeleteCollectionAction)
		mongoQueryGroup.POST(true, "清空集合", "/clear_collection", webSvr.mongoQueryController.ClearCollectionAction)
		mongoQueryGroup.POST(true, "修改索引", "/update_index", webSvr.mongoQueryController.UpdateIndexAction)
		mongoQueryGroup.POST(true, "创建索引", "/create_index", webSvr.mongoQueryController.CreateIndexAction)
		mongoQueryGroup.POST(true, "删除索引", "/delete_index", webSvr.mongoQueryController.DeleteIndexAction)
	}

}
