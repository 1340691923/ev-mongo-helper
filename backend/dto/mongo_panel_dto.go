package dto

// ExecuteCommandReq 结构体 - 执行MongoDB命令请求参数
type ExecuteCommandReq struct {
	EsConnect int    `json:"es_connect"` // ES连接ID
	Database  string `json:"database"`   // 数据库名称
	Command   string `json:"command"`    // MongoDB命令(JSON字符串)
}

// ExecuteCommandResponse 结构体 - 执行MongoDB命令响应数据
type ExecuteCommandResponse struct {
	Success bool        `json:"success"` // 是否成功
	Result  interface{} `json:"result"`  // 执行结果
	Message string      `json:"message"` // 响应消息
}

// ExecuteShellCommandReq 结构体 - 执行MongoDB Shell命令请求参数
type ExecuteShellCommandReq struct {
	EsConnect int    `json:"es_connect"` // ES连接ID
	Database  string `json:"database"`   // 数据库名称
	Command   string `json:"command"`    // MongoDB Shell命令字符串
}

// ExecuteShellCommandResponse 结构体 - 执行MongoDB Shell命令响应数据
type ExecuteShellCommandResponse struct {
	Success bool        `json:"success"` // 是否成功
	Result  interface{} `json:"result"`  // 执行结果
	Message string      `json:"message"` // 响应消息
}

// ExecuteQueryReq 结构体 - 执行MongoDB查询请求参数
type ExecuteQueryReq struct {
	EsConnect  int    `json:"es_connect"` // ES连接ID
	Database   string `json:"database"`   // 数据库名称
	Collection string `json:"collection"` // 集合名称
	Filter     string `json:"filter"`     // 查询条件(JSON字符串)
	Sort       string `json:"sort"`       // 排序条件(JSON字符串)
	Projection string `json:"projection"` // 投影条件(JSON字符串)
	Limit      int    `json:"limit"`      // 限制数量
}

// ExecuteQueryResponse 结构体 - 执行MongoDB查询响应数据
type ExecuteQueryResponse struct {
	Success bool        `json:"success"` // 是否成功
	Result  interface{} `json:"result"`  // 查询结果
	Total   int64       `json:"total"`   // 总记录数
	Page    int         `json:"page"`    // 当前页码
	Limit   int         `json:"limit"`   // 每页数量
	Message string      `json:"message"` // 响应消息
}

// GetDatabasesReq 结构体 - 获取数据库列表请求参数
type GetDatabasesReq struct {
	EsConnect int `json:"es_connect"` // ES连接ID
}

// GetDatabasesResponse 结构体 - 获取数据库列表响应数据
type GetDatabasesResponse struct {
	Success bool        `json:"success"` // 是否成功
	Result  interface{} `json:"result"`  // 数据库列表
	Message string      `json:"message"` // 响应消息
}

// GetCollectionsReq 结构体 - 获取集合列表请求参数
type GetCollectionsReq struct {
	EsConnect int    `json:"es_connect"` // ES连接ID
	Database  string `json:"database"`   // 数据库名称
}

// GetCollectionsResponse 结构体 - 获取集合列表响应数据
type GetCollectionsResponse struct {
	Success bool        `json:"success"` // 是否成功
	Result  interface{} `json:"result"`  // 集合列表
	Message string      `json:"message"` // 响应消息
}

// InsertDocumentReq 结构体 - 插入文档请求参数
type InsertDocumentReq struct {
	EsConnect  int                    `json:"es_connect"` // ES连接ID
	Database   string                 `json:"database"`   // 数据库名称
	Collection string                 `json:"collection"` // 集合名称
	Document   map[string]interface{} `json:"document"`   // 要插入的文档
}

// InsertDocumentResponse 结构体 - 插入文档响应数据
type InsertDocumentResponse struct {
	Success bool        `json:"success"` // 是否成功
	Result  interface{} `json:"result"`  // 执行结果
	Message string      `json:"message"` // 响应消息
}

// UpdateDocumentReq 结构体 - 更新文档请求参数
type UpdateDocumentReq struct {
	EsConnect  int                    `json:"es_connect"`  // ES连接ID
	Database   string                 `json:"database"`    // 数据库名称
	Collection string                 `json:"collection"`  // 集合名称
	DocumentID string                 `json:"document_id"` // 文档ID
	Filter     map[string]interface{} `json:"filter"`      // 查询条件
	Update     map[string]interface{} `json:"update"`      // 更新内容
}

// UpdateDocumentResponse 结构体 - 更新文档响应数据
type UpdateDocumentResponse struct {
	Success bool        `json:"success"` // 是否成功
	Result  interface{} `json:"result"`  // 执行结果
	Message string      `json:"message"` // 响应消息
}

// DeleteDocumentReq 结构体 - 删除文档请求参数
type DeleteDocumentReq struct {
	EsConnect  int                    `json:"es_connect"`  // ES连接ID
	Database   string                 `json:"database"`    // 数据库名称
	Collection string                 `json:"collection"`  // 集合名称
	DocumentID string                 `json:"document_id"` // 文档ID
	Filter     map[string]interface{} `json:"filter"`      // 查询条件
}

// DeleteDocumentResponse 结构体 - 删除文档响应数据
type DeleteDocumentResponse struct {
	Success bool        `json:"success"` // 是否成功
	Result  interface{} `json:"result"`  // 执行结果
	Message string      `json:"message"` // 响应消息
}

// FindDocumentsReq 结构体 - 查询文档请求参数
type FindDocumentsReq struct {
	EsConnect  int                    `json:"es_connect"` // ES连接ID
	Database   string                 `json:"database"`   // 数据库名称
	Collection string                 `json:"collection"` // 集合名称
	Filter     map[string]interface{} `json:"filter"`     // 查询条件
	Projection map[string]interface{} `json:"projection"` // 投影条件
	Sort       map[string]interface{} `json:"sort"`       // 排序条件
	Page       int                    `json:"page"`       // 页码
	Skip       int                    `json:"skip"`       // 跳过数量
}

// FindDocumentsResponse 结构体 - 查询文档响应数据
type FindDocumentsResponse struct {
	Success bool        `json:"success"` // 是否成功
	Result  interface{} `json:"result"`  // 查询结果
	Total   int64       `json:"total"`   // 总记录数
	Message string      `json:"message"` // 响应消息
}

// CountDocumentsReq 结构体 - 统计文档数量请求参数
type CountDocumentsReq struct {
	EsConnect  int                    `json:"es_connect"` // ES连接ID
	Database   string                 `json:"database"`   // 数据库名称
	Collection string                 `json:"collection"` // 集合名称
	Filter     map[string]interface{} `json:"filter"`     // 查询条件
}

// CountDocumentsResponse 结构体 - 统计文档数量响应数据
type CountDocumentsResponse struct {
	Success bool        `json:"success"` // 是否成功
	Result  interface{} `json:"result"`  // 统计结果
	Message string      `json:"message"` // 响应消息
}
