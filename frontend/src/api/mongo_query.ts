// ElasticView插件MongoDB可视化查询 API接口文件 - 定义与MongoDB查询构建相关的HTTP请求
// 使用ElasticView插件SDK的request方法与插件后端进行通信

import {request} from '@elasticview/plugin-sdk' // 导入ElasticView插件SDK的HTTP请求函数

/**
 * FindDocumentsAction API接口 - 使用SDK查询MongoDB文档
 *
 * 功能说明：
 * - 调用插件后端的查询文档接口
 * - 使用SDK的MongoFindDocuments方法进行查询
 *
 * @param data 请求参数对象
 * @param data.es_connect ES连接ID
 * @param data.database 数据库名称
 * @param data.collection 集合名称
 * @param data.filter 查询条件
 * @param data.projection 投影条件
 * @param data.sort 排序条件
 * @param data.page 页码
 * @param data.skip 跳过数量
 * @returns Promise<ApiResponse> 返回API响应，包含查询结果
 */
export function FindDocumentsAction(data: any) {
  return request({
    url: `/api/mongo_query/FindDocuments`,
    method: 'post',
    data
  })
}

/**
 * BuildQueryAction API接口 - 构建MongoDB查询
 *
 * 功能说明：
 * - 调用插件后端的构建查询接口
 * - 根据可视化条件构建并执行MongoDB查询
 *
 * @param data 请求参数对象
 * @param data.es_connect ES连接ID
 * @param data.database 数据库名称
 * @param data.collection 集合名称
 * @param data.filters 查询条件列表
 * @param data.sorts 排序条件列表
 * @param data.projections 投影条件列表
 * @param data.limit 限制数量
 * @returns Promise<ApiResponse> 返回API响应，包含查询结果
 */
export function BuildQueryAction(data: any) {
  return request({
    url: `/api/mongo_query/build_query`,
    method: 'post',
    data
  })
}

/**
 * GetQueryTemplatesAction API接口 - 获取查询模板
 *
 * 功能说明：
 * - 调用插件后端的获取查询模板接口
 * - 获取预定义的MongoDB查询模板
 *
 * @param data 请求参数对象
 * @returns Promise<ApiResponse> 返回API响应，包含查询模板列表
 */
export function GetQueryTemplatesAction(data: any) {
  return request({
    url: `/api/mongo_query/get_query_templates`,
    method: 'post',
    data
  })
}

/**
 * ValidateQueryAction API接口 - 验证查询语法
 *
 * 功能说明：
 * - 调用插件后端的验证查询语法接口
 * - 验证MongoDB查询语法的正确性
 *
 * @param data 请求参数对象
 * @param data.query 查询语句(JSON字符串)
 * @returns Promise<ApiResponse> 返回API响应，包含验证结果
 */
export function ValidateQueryAction(data: any) {
  return request({
    url: `/api/mongo_query/validate_query`,
    method: 'post',
    data
  })
}

/**
 * ListDatabasesAction API接口 - 列出MongoDB数据库
 *
 * 功能说明：
 * - 调用插件后端的列出数据库接口
 * - 获取MongoDB实例中的所有数据库列表
 *
 * @param data 请求参数对象
 * @param data.es_connect ES连接ID
 * @returns Promise<ApiResponse> 返回API响应，包含数据库列表
 */
export function ListDatabasesAction(data: any) {
  return request({
    url: `/api/mongo_query/ListDatabases`,
    method: 'post',
    data
  })
}

/**
 * ListCollectionsAction API接口 - 列出MongoDB集合
 *
 * 功能说明：
 * - 调用插件后端的列出集合接口
 * - 获取指定数据库中的所有集合列表
 *
 * @param data 请求参数对象
 * @param data.es_connect ES连接ID
 * @param data.database 数据库名称
 * @returns Promise<ApiResponse> 返回API响应，包含集合列表
 */
export function ListCollectionsAction(data: any) {
  return request({
    url: `/api/mongo_query/ListCollections`,
    method: 'post',
    data
  })
}

// 获取集合字段
export const GetCollectionFieldsAction = (params: {
  es_connect: number
  database: string
  collection: string
}) => {
  return request({
    url: `/api/mongo_query/get_collection_fields`,
    method: 'post',
    data: params
  })
}

/**
 * GetCollectionIndexesAction API接口 - 获取MongoDB集合索引信息
 *
 * 功能说明：
 * - 调用插件后端的获取集合索引接口
 * - 获取指定集合的所有索引信息
 *
 * @param params 请求参数对象
 * @param params.es_connect ES连接ID
 * @param params.database 数据库名称
 * @param params.collection 集合名称
 * @returns Promise<ApiResponse> 返回API响应，包含索引信息
 */
export const GetCollectionIndexesAction = (params: {
  es_connect: number
  database: string
  collection: string
}) => {
  return request({
    url: `/api/mongo_query/get_collection_indexes`,
    method: 'post',
    data: params
  })
}

/**
 * ExecuteQueryAction API接口 - 执行MongoDB查询
 *
 * 功能说明：
 * - 调用插件后端的执行查询接口
 * - 根据查询条件执行MongoDB查询并返回结果
 *
 * @param data 请求参数对象
 * @param data.es_connect ES连接ID
 * @param data.database 数据库名称
 * @param data.collection 集合名称
 * @param data.filters 查询条件
 * @param data.sorts 排序条件
 * @param data.projections 投影条件
 * @param data.limit 限制数量
 * @returns Promise<ApiResponse> 返回API响应，包含查询结果
 */
export function ExecuteQueryAction(data: any) {
  return request({
    url: `/api/mongo_query/execute_query`,
    method: 'post',
    data
  })
}

/**
 * CreateDatabaseAction API接口 - 创建MongoDB数据库
 *
 * 功能说明：
 * - 调用插件后端的创建数据库接口
 * - 在MongoDB实例中创建新的数据库
 *
 * @param data 请求参数对象
 * @param data.es_connect ES连接ID
 * @param data.name 数据库名称
 * @returns Promise<ApiResponse> 返回API响应，包含创建结果
 */
export function CreateDatabaseAction(data: any) {
  return request({
    url: `/api/mongo_query/create_database`,
    method: 'post',
    data
  })
}

/**
 * CreateCollectionAction API接口 - 创建MongoDB集合
 *
 * 功能说明：
 * - 调用插件后端的创建集合接口
 * - 在指定数据库中创建新的集合
 *
 * @param data 请求参数对象
 * @param data.es_connect ES连接ID
 * @param data.database 数据库名称
 * @param data.name 集合名称
 * @param data.capped 是否为固定集合
 * @param data.size 固定集合大小（字节）
 * @param data.max 固定集合最大文档数
 * @returns Promise<ApiResponse> 返回API响应，包含创建结果
 */
export function CreateCollectionAction(data: any) {
  return request({
    url: `/api/mongo_query/create_collection`,
    method: 'post',
    data
  })
}

/**
 * CreateDocumentAction API接口 - 创建MongoDB文档
 *
 * 功能说明：
 * - 调用插件后端的创建文档接口
 * - 在指定集合中插入新的文档
 *
 * @param data 请求参数对象
 * @param data.es_connect ES连接ID
 * @param data.database 数据库名称
 * @param data.collection 集合名称
 * @param data.document 文档内容
 * @returns Promise<ApiResponse> 返回API响应，包含创建结果
 */
export function CreateDocumentAction(data: any) {
  return request({
    url: `/api/mongo_query/create_document`,
    method: 'post',
    data
  })
}

/**
 * ExportDataAction API接口 - 导出MongoDB数据
 *
 * 功能说明：
 * - 调用插件后端的导出数据接口
 * - 根据查询条件导出MongoDB数据为指定格式
 *
 * @param data 请求参数对象
 * @param data.es_connect ES连接ID
 * @param data.database 数据库名称
 * @param data.collection 集合名称
 * @param data.filters 查询条件
 * @param data.sorts 排序条件
 * @param data.projections 投影条件
 * @param data.format 导出格式 (excel, csv, json)
 * @returns Promise<Blob> 返回文件数据流
 */
export function ExportDataAction(data: any) {
  return request({
    url: `/api/mongo_query/export`,
    method: 'post',
    data,
    responseType: 'blob'
  })
}

/**
 * DeleteDocumentAction API接口 - 删除MongoDB文档
 *
 * 功能说明：
 * - 调用插件后端的删除文档接口
 * - 根据文档ID删除指定的MongoDB文档
 *
 * @param data 请求参数对象
 * @param data.es_connect ES连接ID
 * @param data.database 数据库名称
 * @param data.collection 集合名称
 * @param data.document_id 文档ID
 * @returns Promise<ApiResponse> 返回API响应，包含删除结果
 */
export function DeleteDocumentAction(data: any) {
  return request({
    url: `/api/mongo_query/delete_document`,
    method: 'post',
    data
  })
}

/**
 * BatchDeleteDocumentsAction API接口 - 批量删除MongoDB文档
 *
 * 功能说明：
 * - 调用插件后端的批量删除文档接口
 * - 根据文档ID列表批量删除MongoDB文档
 *
 * @param data 请求参数对象
 * @param data.es_connect ES连接ID
 * @param data.database 数据库名称
 * @param data.collection 集合名称
 * @param data.document_ids 文档ID列表
 * @returns Promise<ApiResponse> 返回API响应，包含删除结果
 */
export function BatchDeleteDocumentsAction(data: any) {
  return request({
    url: `/api/mongo_query/batch_delete_documents`,
    method: 'post',
    data
  })
}

/**
 * CreateIndexAction API接口 - 创建MongoDB索引
 *
 * 功能说明：
 * - 调用插件后端的创建索引接口
 * - 在指定集合中创建新的索引
 *
 * @param data 请求参数对象
 * @param data.es_connect ES连接ID
 * @param data.database 数据库名称
 * @param data.collection 集合名称
 * @param data.name 索引名称
 * @param data.key 索引键（字段和排序方向）
 * @param data.unique 是否为唯一索引
 * @param data.sparse 是否为稀疏索引
 * @param data.background 是否后台创建
 * @returns Promise<ApiResponse> 返回API响应，包含创建结果
 */
export function CreateIndexAction(data: any) {
  return request({
    url: `/api/mongo_query/create_index`,
    method: 'post',
    data
  })
}

/**
 * ExportCollectionAction API接口 - 导出MongoDB集合
 *
 * 功能说明：
 * - 调用插件后端的导出集合接口
 * - 导出指定集合的所有数据为指定格式
 *
 * @param data 请求参数对象
 * @param data.es_connect ES连接ID
 * @param data.database 数据库名称
 * @param data.collection 集合名称
 * @param data.format 导出格式 (json, csv, excel)
 * @returns Promise<Blob> 返回文件数据流
 */
export function ExportCollectionAction(data: any) {
  return request({
    url: `/api/mongo_query/export_collection`,
    method: 'post',
    data,
    responseType: 'blob'
  })
}

/**
 * UpdateDocumentAction API接口 - 更新MongoDB文档
 *
 * 功能说明：
 * - 调用插件后端的更新文档接口
 * - 更新指定文档的内容
 *
 * @param data 请求参数对象
 * @param data.es_connect ES连接ID
 * @param data.database 数据库名称
 * @param data.collection 集合名称
 * @param data.document_id 文档ID
 * @param data.filter 查询条件
 * @param data.update 更新内容
 * @returns Promise<ApiResponse> 返回API响应，包含更新结果
 */
export function UpdateDocumentAction(data: any) {
  return request({
    url: `/api/mongo_query/update_document`,
    method: 'post',
    data
  })
}

/**
 * ImportCollectionAction API接口 - 导入MongoDB集合
 *
 * 功能说明：
 * - 调用插件后端的导入集合接口
 * - 将JSON文档数组导入到指定集合中
 *
 * @param data 请求参数对象
 * @param data.es_connect ES连接ID
 * @param data.database 数据库名称
 * @param data.collection 集合名称
 * @param data.documents 要导入的文档数组
 * @returns Promise<ApiResponse> 返回API响应，包含导入结果
 */
export function ImportCollectionAction(data: any) {
  return request({
    url: `/api/mongo_query/import_collection`,
    method: 'post',
    data
  })
}

/**
 * UpdateIndexAction API接口 - 修改MongoDB索引
 *
 * 功能说明：
 * - 调用插件后端的修改索引接口
 * - 修改指定集合中的索引配置
 *
 * @param data 请求参数对象
 * @param data.es_connect ES连接ID
 * @param data.database 数据库名称
 * @param data.collection 集合名称
 * @param data.oldName 原索引名称
 * @param data.newName 新索引名称
 * @param data.key 索引键（字段和排序方向）
 * @param data.unique 是否为唯一索引
 * @param data.sparse 是否为稀疏索引
 * @param data.background 是否后台创建
 * @returns Promise<ApiResponse> 返回API响应，包含修改结果
 */
export function UpdateIndexAction(data: any) {
  return request({
    url: `/api/mongo_query/update_index`,
    method: 'post',
    data
  })
}

/**
 * DeleteIndexAction API接口 - 删除MongoDB索引
 *
 * 功能说明：
 * - 调用插件后端的删除索引接口
 * - 删除指定集合中的索引
 *
 * @param data 请求参数对象
 * @param data.es_connect ES连接ID
 * @param data.database 数据库名称
 * @param data.collection 集合名称
 * @param data.name 索引名称
 * @returns Promise<ApiResponse> 返回API响应，包含删除结果
 */
export function DeleteIndexAction(data: any) {
  return request({
    url: `/api/mongo_query/delete_index`,
    method: 'post',
    data
  })
}

/**
 * RenameCollectionAction API接口 - 重命名MongoDB集合
 *
 * 功能说明：
 * - 调用插件后端的重命名集合接口
 * - 重命名MongoDB集合，保留所有数据和索引
 *
 * @param data 请求参数对象
 * @param data.es_connect ES连接ID
 * @param data.database 数据库名称
 * @param data.old_collection 原集合名称
 * @param data.new_collection 新集合名称
 * @returns Promise<ApiResponse> 返回API响应
 */
export function RenameCollectionAction(data: any) {
  return request({
    url: `/api/mongo_query/rename_collection`,
    method: 'post',
    data
  })
}

/**
 * DeleteCollectionAction API接口 - 删除MongoDB集合
 *
 * 功能说明：
 * - 调用插件后端的删除集合接口
 * - 删除MongoDB集合及其所有数据
 *
 * @param data 请求参数对象
 * @param data.es_connect ES连接ID
 * @param data.database 数据库名称
 * @param data.collection 集合名称
 * @returns Promise<ApiResponse> 返回API响应
 */
export function DeleteCollectionAction(data: any) {
  return request({
    url: `/api/mongo_query/delete_collection`,
    method: 'post',
    data
  })
}

/**
 * ClearCollectionAction API接口 - 清空MongoDB集合
 *
 * 功能说明：
 * - 调用插件后端的清空集合接口
 * - 删除集合中的所有文档，但保留集合结构、索引和字段定义
 *
 * @param data 请求参数对象
 * @param data.es_connect ES连接ID
 * @param data.database 数据库名称
 * @param data.collection 集合名称
 * @returns Promise<ApiResponse> 返回API响应
 */
export function ClearCollectionAction(data: any) {
  return request({
    url: `/api/mongo_query/clear_collection`,
    method: 'post',
    data
  })
}
