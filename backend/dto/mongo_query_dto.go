package dto

// BuildQueryReq 结构体 - 构建MongoDB查询请求参数
type BuildQueryReq struct {
	EsConnect   int              `json:"es_connect"`  // ES连接ID
	Database    string           `json:"database"`    // 数据库名称
	Collection  string           `json:"collection"`  // 集合名称
	Filters     []FilterItem     `json:"filters"`     // 查询条件列表
	Sorts       []SortItem       `json:"sorts"`       // 排序条件列表
	Projections []ProjectionItem `json:"projections"` // 投影条件列表
	Limit       int              `json:"limit"`       // 限制数量
}

// FilterItem 结构体 - 查询条件项
type FilterItem struct {
	Field     string      `json:"field"`     // 字段名
	Operator  string      `json:"operator"`  // 操作符
	Value     interface{} `json:"value"`     // 值
	FieldType string      `json:"fieldType"` // 字段类型
}

// SortItem 结构体 - 排序条件项
type SortItem struct {
	Field     string `json:"field"`     // 字段名
	Direction string `json:"direction"` // 排序方向(asc/desc)
}

// ProjectionItem 结构体 - 投影条件项
type ProjectionItem struct {
	Field   string `json:"field"`   // 字段名
	Include bool   `json:"include"` // 是否包含
}

// BuildQueryResponse 结构体 - 构建MongoDB查询响应数据
type BuildQueryResponse struct {
	Success bool        `json:"success"` // 是否成功
	Result  interface{} `json:"result"`  // 查询结果
	Query   interface{} `json:"query"`   // 构建的查询
	Total   int64       `json:"total"`   // 总记录数
	Message string      `json:"message"` // 响应消息
}

// QueryTemplate 结构体 - 查询模板
type QueryTemplate struct {
	Name        string `json:"name"`        // 模板名称
	Description string `json:"description"` // 模板描述
	Query       string `json:"query"`       // 查询语句
}

// GetQueryTemplatesResponse 结构体 - 获取查询模板响应数据
type GetQueryTemplatesResponse struct {
	Success   bool            `json:"success"`   // 是否成功
	Templates []QueryTemplate `json:"templates"` // 模板列表
	Message   string          `json:"message"`   // 响应消息
}

// ValidateQueryReq 结构体 - 验证查询语法请求参数
type ValidateQueryReq struct {
	Query string `json:"query"` // 查询语句(JSON字符串)
}

// ValidateQueryResponse 结构体 - 验证查询语法响应数据
type ValidateQueryResponse struct {
	Success bool   `json:"success"` // 是否成功
	Valid   bool   `json:"valid"`   // 是否有效
	Error   string `json:"error"`   // 错误信息
	Message string `json:"message"` // 响应消息
}

// GetCollectionFieldsRequest 获取集合字段请求
type GetCollectionFieldsRequest struct {
	EsConnect  int    `json:"es_connect" binding:"required"`
	Database   string `json:"database" binding:"required"`
	Collection string `json:"collection" binding:"required"`
}

// GetCollectionFieldsResponse 获取集合字段响应
type GetCollectionFieldsResponse struct {
	Success bool                `json:"success"`
	Fields  []map[string]string `json:"fields"`
	Message string              `json:"message"`
}

// GetCollectionIndexesRequest 获取集合索引请求
type GetCollectionIndexesRequest struct {
	EsConnect  int    `json:"es_connect" binding:"required"`
	Database   string `json:"database" binding:"required"`
	Collection string `json:"collection" binding:"required"`
}

// GetCollectionIndexesResponse 获取集合索引响应
type GetCollectionIndexesResponse struct {
	Success bool                     `json:"success"`
	Indexes []map[string]interface{} `json:"indexes"`
	Message string                   `json:"message"`
}

// ExecuteQueryRequest 执行查询请求
type ExecuteQueryRequest struct {
	EsConnect   int                    `json:"es_connect" binding:"required"`
	Database    string                 `json:"database" binding:"required"`
	Collection  string                 `json:"collection" binding:"required"`
	Filters     map[string]interface{} `json:"filters"`
	Sorts       []SortItem             `json:"sorts"`
	Projections []ProjectionItem       `json:"projections"`
	Limit       int                    `json:"limit"`
	Page        int                    `json:"page"` // 页码
	Skip        int                    `json:"skip"` // 跳过数量
}

// ExportDataRequest 导出数据请求
type ExportDataRequest struct {
	EsConnect   int              `json:"es_connect" binding:"required"` // ES连接ID
	Database    string           `json:"database" binding:"required"`   // 数据库名称
	Collection  string           `json:"collection" binding:"required"` // 集合名称
	Filters     []FilterItem     `json:"filters"`                       // 查询条件列表
	Sorts       []SortItem       `json:"sorts"`                         // 排序条件列表
	Projections []ProjectionItem `json:"projections"`                   // 投影条件列表
	Format      string           `json:"format"`                        // 导出格式 (excel, csv, json)
}

// CreateDatabaseRequest 创建数据库请求
type CreateDatabaseRequest struct {
	EsConnect int    `json:"es_connect" binding:"required"` // ES连接ID
	Name      string `json:"name" binding:"required"`       // 数据库名称
}

// CreateCollectionRequest 创建集合请求
type CreateCollectionRequest struct {
	EsConnect int    `json:"es_connect" binding:"required"` // ES连接ID
	Database  string `json:"database" binding:"required"`   // 数据库名称
	Name      string `json:"name" binding:"required"`       // 集合名称
	Capped    bool   `json:"capped"`                        // 是否为固定集合
	Size      int64  `json:"size"`                          // 固定集合大小（字节）
	Max       int64  `json:"max"`                           // 固定集合最大文档数
}

// CreateDocumentRequest 创建文档请求
type CreateDocumentRequest struct {
	EsConnect  int                    `json:"es_connect" binding:"required"` // ES连接ID
	Database   string                 `json:"database" binding:"required"`   // 数据库名称
	Collection string                 `json:"collection" binding:"required"` // 集合名称
	Document   map[string]interface{} `json:"document" binding:"required"`   // 文档内容
}

// CreateResponse 创建操作响应
type CreateResponse struct {
	Success bool   `json:"success"` // 是否成功
	ID      string `json:"id"`      // 创建的对象ID
	Message string `json:"message"` // 响应消息
}

// DeleteDocumentRequest 删除文档请求
type DeleteDocumentRequest struct {
	EsConnect  int    `json:"es_connect" binding:"required"`  // ES连接ID
	Database   string `json:"database" binding:"required"`    // 数据库名称
	Collection string `json:"collection" binding:"required"`  // 集合名称
	DocumentId string `json:"document_id" binding:"required"` // 文档ID
}

// BatchDeleteDocumentsRequest 批量删除文档请求
type BatchDeleteDocumentsRequest struct {
	EsConnect   int      `json:"es_connect" binding:"required"`   // ES连接ID
	Database    string   `json:"database" binding:"required"`     // 数据库名称
	Collection  string   `json:"collection" binding:"required"`   // 集合名称
	DocumentIds []string `json:"document_ids" binding:"required"` // 文档ID列表
}

// DeleteResponse 删除操作响应
type DeleteResponse struct {
	Success bool   `json:"success"` // 是否成功
	Message string `json:"message"` // 响应消息
}

// ExportCollectionReq 导出集合请求
type ExportCollectionReq struct {
	EsConnect  int    `json:"es_connect" binding:"required"` // ES连接ID
	Database   string `json:"database" binding:"required"`   // 数据库名称
	Collection string `json:"collection" binding:"required"` // 集合名称
}

// RenameCollectionReq 结构体 - 重命名集合请求参数
type RenameCollectionReq struct {
	EsConnect     int    `json:"es_connect" binding:"required"`     // ES连接ID
	Database      string `json:"database" binding:"required"`       // 数据库名称
	OldCollection string `json:"old_collection" binding:"required"` // 原集合名称
	NewCollection string `json:"new_collection" binding:"required"` // 新集合名称
}

// DeleteCollectionReq 结构体 - 删除集合请求参数
type DeleteCollectionReq struct {
	EsConnect  int    `json:"es_connect" binding:"required"` // ES连接ID
	Database   string `json:"database" binding:"required"`   // 数据库名称
	Collection string `json:"collection" binding:"required"` // 集合名称
}

// ClearCollectionReq 结构体 - 清空集合请求参数
type ClearCollectionReq struct {
	EsConnect  int    `json:"es_connect" binding:"required"` // ES连接ID
	Database   string `json:"database" binding:"required"`   // 数据库名称
	Collection string `json:"collection" binding:"required"` // 集合名称
}

// ImportCollectionReq 导入集合请求
type ImportCollectionReq struct {
	EsConnect  int                      `json:"es_connect" binding:"required"` // ES连接ID
	Database   string                   `json:"database" binding:"required"`   // 数据库名称
	Collection string                   `json:"collection" binding:"required"` // 集合名称
	Documents  []map[string]interface{} `json:"documents" binding:"required"`  // 要导入的文档数组
}

// UpdateIndexRequest 修改索引请求
type UpdateIndexRequest struct {
	EsConnect  int                    `json:"es_connect"` // ES连接ID
	Database   string                 `json:"database"`   // 数据库名称
	Collection string                 `json:"collection"` // 集合名称
	OldName    string                 `json:"oldName"`    // 原索引名称
	NewName    string                 `json:"newName"`    // 新索引名称
	Key        map[string]interface{} `json:"key"`        // 索引键（字段和排序方向）
	Unique     bool                   `json:"unique"`     // 是否为唯一索引
	Sparse     bool                   `json:"sparse"`     // 是否为稀疏索引
	Background bool                   `json:"background"` // 是否后台创建
}

// CreateIndexRequest 创建索引请求
type CreateIndexRequest struct {
	EsConnect  int                    `json:"es_connect"` // ES连接ID
	Database   string                 `json:"database"`   // 数据库名称
	Collection string                 `json:"collection"` // 集合名称
	Name       string                 `json:"name"`       // 索引名称
	Key        map[string]interface{} `json:"key"`        // 索引键（字段和排序方向）
	Unique     bool                   `json:"unique"`     // 是否为唯一索引
	Sparse     bool                   `json:"sparse"`     // 是否为稀疏索引
	Background bool                   `json:"background"` // 是否后台创建
}

// DeleteIndexRequest 删除索引请求
type DeleteIndexRequest struct {
	EsConnect  int    `json:"es_connect" binding:"required"` // ES连接ID
	Database   string `json:"database" binding:"required"`   // 数据库名称
	Collection string `json:"collection" binding:"required"` // 集合名称
	Name       string `json:"name" binding:"required"`       // 索引名称
}

// UpdateIndexResponse 修改索引响应
type UpdateIndexResponse struct {
	Success bool        `json:"success"` // 是否成功
	Message string      `json:"message"` // 消息
	Result  interface{} `json:"result"`  // 结果数据
}
