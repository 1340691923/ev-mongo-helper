package api

import (
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"

	primitive "github.com/1340691923/eve-plugin-sdk-go/ev_api/bson"
	"github.com/gin-gonic/gin"

	"ev-plugin/backend/dto"
	"ev-plugin/backend/utils"

	"github.com/1340691923/eve-plugin-sdk-go/backend/logger"
	"github.com/1340691923/eve-plugin-sdk-go/ev_api"
	"github.com/1340691923/eve-plugin-sdk-go/util"
)

// MongoQueryController 结构体 - MongoDB可视化查询控制器
// 用于处理MongoDB可视化查询相关的HTTP请求
type MongoQueryController struct {
	*BaseController // 继承基础控制器
}

// NewMongoQueryController 函数 - 创建MongoDB可视化查询控制器实例
// 返回MongoQueryController指针，用于处理MongoDB可视化查询请求
func NewMongoQueryController(baseController *BaseController) *MongoQueryController {
	return &MongoQueryController{
		BaseController: baseController,
	}
}

// processFilterValue 处理筛选值，特别是_id字段的ObjectId转换和数字类型转换
func processFilterValue(field string, value interface{}, operator string, fieldType string) interface{} {
	// 处理_id字段的特殊情况
	if field == "_id" {
		logger.DefaultLogger.Debug("检测到_id字段筛选", "value:", value, "operator:", operator)

		// 将字符串值包装在ObjectId()函数中
		if strValue, ok := value.(string); ok {
			// 检查是否是有效的ObjectId格式（24位十六进制字符串）
			if len(strValue) == 24 {
				// 使用ObjectId()函数包装
				return map[string]interface{}{
					"$oid": strValue,
				}
			}
		}
	}

	// 处理数字类型的转换
	if fieldType == "number" || fieldType == "integer" || fieldType == "double" || fieldType == "decimal" {
		logger.DefaultLogger.Debug("检测到数字字段筛选", "field:", field, "value:", value, "operator:", operator, "fieldType:", fieldType)

		// 对于数字类型，尝试将字符串值转换为float64
		if strValue, ok := value.(string); ok {
			if numValue, err := strconv.ParseFloat(strValue, 64); err == nil {
				logger.DefaultLogger.Debug("字符串转换为数字成功", "original:", strValue, "converted:", numValue)
				return numValue
			} else {
				logger.DefaultLogger.Error("字符串转换为数字失败", "value:", strValue, "error:", err)
			}
		}

		// 如果已经是数字类型，直接返回
		if _, ok := value.(float64); ok {
			return value
		}
		if _, ok := value.(int); ok {
			return float64(value.(int))
		}
		if _, ok := value.(int64); ok {
			return float64(value.(int64))
		}
	}

	// 处理日期类型的转换
	if fieldType == "date" || fieldType == "datetime" {
		logger.DefaultLogger.Debug("检测到日期字段筛选", "field:", field, "value:", value, "operator:", operator, "fieldType:", fieldType)

		// 对于日期类型，尝试将字符串值转换为time.Time
		if strValue, ok := value.(string); ok {
			// 尝试解析日期字符串格式 YYYY-MM-DD HH:mm:ss
			if t, err := time.Parse("2006-01-02 15:04:05", strValue); err == nil {
				logger.DefaultLogger.Debug("字符串转换为日期成功", "original:", strValue, "converted:", t)
				return t
			} else {
				logger.DefaultLogger.Error("字符串转换为日期失败", "value:", strValue, "error:", err)
			}
		}

		// 如果已经是时间类型，直接返回
		if _, ok := value.(time.Time); ok {
			return value
		}
	}

	return value
}

// BuildQueryAction HTTP处理方法 - 构建MongoDB查询
func (this *MongoQueryController) BuildQueryAction(ctx *gin.Context) {
	req := new(dto.BuildQueryReq)
	err := ctx.BindJSON(req)
	if err != nil {
		this.Error(ctx, err)
		return
	}

	logger.DefaultLogger.Debug("构建MongoDB查询", "conn_id:", req.EsConnect, "database:", req.Database, "collection:", req.Collection)

	api := ev_api.NewEvWrapApi(req.EsConnect, util.GetEvUserID(ctx))

	// 构建查询命令
	queryCommand := primitive.D{
		primitive.E{Key: "find", Value: req.Collection},
		primitive.E{Key: "limit", Value: req.Limit},
	}

	// 添加查询条件
	if len(req.Filters) > 0 {
		filter := make(map[string]interface{})
		for _, filterItem := range req.Filters {
			// 确保字段名和值都不为空
			if filterItem.Field == "" || filterItem.Value == nil {
				continue
			}

			// 处理筛选值，特别是_id字段的ObjectId转换和数字类型转换
			processedValue := processFilterValue(filterItem.Field, filterItem.Value, filterItem.Operator, filterItem.FieldType)

			switch filterItem.Operator {
			case "eq":
				filter[filterItem.Field] = processedValue
			case "ne":
				filter[filterItem.Field] = map[string]interface{}{"$ne": processedValue}
			case "gt":
				filter[filterItem.Field] = map[string]interface{}{"$gt": processedValue}
			case "gte":
				filter[filterItem.Field] = map[string]interface{}{"$gte": processedValue}
			case "lt":
				filter[filterItem.Field] = map[string]interface{}{"$lt": processedValue}
			case "lte":
				filter[filterItem.Field] = map[string]interface{}{"$lte": processedValue}
			case "in":
				filter[filterItem.Field] = map[string]interface{}{"$in": processedValue}
			case "nin":
				filter[filterItem.Field] = map[string]interface{}{"$nin": processedValue}
			case "regex":
				filter[filterItem.Field] = map[string]interface{}{"$regex": processedValue}
			case "exists":
				filter[filterItem.Field] = map[string]interface{}{"$exists": true}
			case "not_exists":
				filter[filterItem.Field] = map[string]interface{}{"$exists": false}
			case "like":
				if strValue, ok := processedValue.(string); ok {
					filter[filterItem.Field] = map[string]interface{}{"$regex": strValue, "$options": "i"}
				}
			case "likeStart":
				if strValue, ok := processedValue.(string); ok {
					filter[filterItem.Field] = map[string]interface{}{"$regex": "^" + strValue, "$options": "i"}
				}
			case "likeEnd":
				if strValue, ok := processedValue.(string); ok {
					filter[filterItem.Field] = map[string]interface{}{"$regex": strValue + "$", "$options": "i"}
				}
			}
		}
		// 只有当filter不为空时才添加到查询命令中
		if len(filter) > 0 {
			queryCommand = append(queryCommand, primitive.E{Key: "filter", Value: filter})
			logger.DefaultLogger.Debug("构建的filter", "filter:", filter)
			logger.DefaultLogger.Debug("完整的查询命令", "queryCommand:", queryCommand)
		}
	}

	// 添加排序
	if len(req.Sorts) > 0 {
		sort := make(map[string]interface{})
		for _, sortItem := range req.Sorts {
			direction := 1
			if sortItem.Direction == "desc" {
				direction = -1
			}
			sort[sortItem.Field] = direction
		}
		queryCommand = append(queryCommand, primitive.E{Key: "sort", Value: sort})
	}

	// 添加投影
	if len(req.Projections) > 0 {
		projection := primitive.D{}
		for _, projItem := range req.Projections {
			include := 1
			if !projItem.Include {
				include = 0
			}
			projection = append(projection, primitive.E{Key: projItem.Field, Value: include})
		}
		queryCommand = append(queryCommand, primitive.E{Key: "projection", Value: projection})
	}

	// 执行查询
	result, err := api.ExecMongoCommand(ctx, req.Database, queryCommand, 30*time.Second)
	if err != nil {
		logger.DefaultLogger.Error("执行查询失败", "error:", err.Error())
		this.Error(ctx, err)
		return
	}

	// 获取总数
	var total int64 = 0

	// 构建count查询条件（与find查询相同的过滤条件）
	var countFilter primitive.D
	if len(req.Filters) > 0 {
		filter := make(map[string]interface{})
		for _, filterItem := range req.Filters {
			// 确保字段名和值都不为空
			if filterItem.Field == "" || filterItem.Value == nil {
				continue
			}

			// 处理筛选值，特别是_id字段的ObjectId转换和数字类型转换
			processedValue := processFilterValue(filterItem.Field, filterItem.Value, filterItem.Operator, filterItem.FieldType)

			switch filterItem.Operator {
			case "eq":
				filter[filterItem.Field] = processedValue
			case "ne":
				filter[filterItem.Field] = map[string]interface{}{"$ne": processedValue}
			case "gt":
				filter[filterItem.Field] = map[string]interface{}{"$gt": processedValue}
			case "gte":
				filter[filterItem.Field] = map[string]interface{}{"$gte": processedValue}
			case "lt":
				filter[filterItem.Field] = map[string]interface{}{"$lt": processedValue}
			case "lte":
				filter[filterItem.Field] = map[string]interface{}{"$lte": processedValue}
			case "in":
				filter[filterItem.Field] = map[string]interface{}{"$in": processedValue}
			case "nin":
				filter[filterItem.Field] = map[string]interface{}{"$nin": processedValue}
			case "regex":
				filter[filterItem.Field] = map[string]interface{}{"$regex": processedValue}
			case "exists":
				filter[filterItem.Field] = map[string]interface{}{"$exists": true}
			case "not_exists":
				filter[filterItem.Field] = map[string]interface{}{"$exists": false}
			case "like":
				if strValue, ok := processedValue.(string); ok {
					filter[filterItem.Field] = map[string]interface{}{"$regex": strValue, "$options": "i"}
				}
			case "likeStart":
				if strValue, ok := processedValue.(string); ok {
					filter[filterItem.Field] = map[string]interface{}{"$regex": "^" + strValue, "$options": "i"}
				}
			case "likeEnd":
				if strValue, ok := processedValue.(string); ok {
					filter[filterItem.Field] = map[string]interface{}{"$regex": strValue + "$", "$options": "i"}
				}
			}
		}
		// 只有当filter不为空时才添加到count命令中
		if len(filter) > 0 {
			countFilter = utils.ConvertToPrimitiveD(filter)
		}
	}

	// 直接使用count命令（兼容性更好）
	countCommand := primitive.D{
		primitive.E{Key: "count", Value: req.Collection},
	}

	// 如果有过滤条件，添加到count命令中
	if len(countFilter) > 0 {
		countCommand = append(countCommand, primitive.E{Key: "query", Value: countFilter})
	}

	logger.DefaultLogger.Debug("执行count命令", "command:", countCommand)

	countResult, err := api.ExecMongoCommand(ctx, req.Database, countCommand, 30*time.Second)
	if err == nil {
		logger.DefaultLogger.Debug("count命令返回结果", "result:", countResult)

		// 尝试多种可能的字段名
		if n, ok := countResult["n"].(float64); ok {
			total = int64(n)
			logger.DefaultLogger.Debug("从n字段获取总数", "total:", total)
		} else if n, ok := countResult["n"].(int64); ok {
			total = n
			logger.DefaultLogger.Debug("从n字段获取总数", "total:", total)
		} else if n, ok := countResult["n"].(int); ok {
			total = int64(n)
			logger.DefaultLogger.Debug("从n字段获取总数", "total:", total)
		} else if count, ok := countResult["count"].(float64); ok {
			total = int64(count)
			logger.DefaultLogger.Debug("从count字段获取总数", "total:", total)
		} else if count, ok := countResult["count"].(int64); ok {
			total = count
			logger.DefaultLogger.Debug("从count字段获取总数", "total:", total)
		} else if count, ok := countResult["count"].(int); ok {
			total = int64(count)
			logger.DefaultLogger.Debug("从count字段获取总数", "total:", total)
		} else {
			// 打印所有字段，帮助调试
			logger.DefaultLogger.Debug("count结果的所有字段:")
			for key, value := range countResult {
				logger.DefaultLogger.Debug("字段:", key, "值:", value, "类型:", fmt.Sprintf("%T", value))
			}
		}
		logger.DefaultLogger.Debug("获取总数成功", "total:", total)
	} else {
		logger.DefaultLogger.Error("获取总数失败", "error:", err.Error())
		// 如果获取总数失败，使用当前结果数量作为估算
		if cursor, ok := result["cursor"].(map[string]interface{}); ok {
			if firstBatch, ok := cursor["firstBatch"].([]interface{}); ok {
				total = int64(len(firstBatch))
				logger.DefaultLogger.Debug("使用结果数量作为总数", "total:", total)
			}
		}
	}

	response := &dto.BuildQueryResponse{
		Success: true,
		Result:  result,
		Query:   queryCommand,
		Total:   total,
		Message: "查询构建并执行成功",
	}

	this.Success(ctx, "查询构建并执行成功", response)
}

// GetQueryTemplatesAction HTTP处理方法 - 获取查询模板
func (this *MongoQueryController) GetQueryTemplatesAction(ctx *gin.Context) {
	templates := []dto.QueryTemplate{
		{
			Name:        "查找所有文档",
			Description: "获取集合中的所有文档",
			Query:       `{"find": "collection_name", "limit": 10}`,
		},
		{
			Name:        "按条件查找",
			Description: "根据字段值查找文档",
			Query:       `{"find": "collection_name", "filter": {"field": "value"}, "limit": 10}`,
		},
		{
			Name:        "范围查询",
			Description: "查找字段值在指定范围内的文档",
			Query:       `{"find": "collection_name", "filter": {"field": {"$gte": 10, "$lte": 100}}, "limit": 10}`,
		},
		{
			Name:        "排序查询",
			Description: "按字段排序查找文档",
			Query:       `{"find": "collection_name", "sort": {"field": 1}, "limit": 10}`,
		},
		{
			Name:        "投影查询",
			Description: "只返回指定字段",
			Query:       `{"find": "collection_name", "projection": {"field1": 1, "field2": 1, "_id": 0}, "limit": 10}`,
		},
		{
			Name:        "聚合查询",
			Description: "使用聚合管道查询",
			Query:       `{"aggregate": "collection_name", "pipeline": [{"$match": {"field": "value"}}, {"$group": {"_id": "$groupField", "count": {"$sum": 1}}}]}`,
		},
	}

	response := &dto.GetQueryTemplatesResponse{
		Success:   true,
		Templates: templates,
		Message:   "获取查询模板成功",
	}

	this.Success(ctx, "获取查询模板成功", response)
}

// ValidateQueryAction HTTP处理方法 - 验证查询语法
func (this *MongoQueryController) ValidateQueryAction(ctx *gin.Context) {
	req := new(dto.ValidateQueryReq)
	err := ctx.BindJSON(req)
	if err != nil {
		this.Error(ctx, err)
		return
	}

	logger.DefaultLogger.Debug("验证查询语法", "query:", req.Query)

	// 尝试解析查询
	var queryMap map[string]interface{}
	err = json.Unmarshal([]byte(req.Query), &queryMap)
	if err != nil {
		response := &dto.ValidateQueryResponse{
			Success: false,
			Valid:   false,
			Error:   "查询语法错误: " + err.Error(),
			Message: "查询语法验证失败",
		}
		this.Success(ctx, "查询语法验证失败", response)
		return
	}

	// 尝试转换为primitive.D格式进行验证
	utils.ConvertToPrimitiveD(queryMap)

	response := &dto.ValidateQueryResponse{
		Success: true,
		Valid:   true,
		Error:   "",
		Message: "查询语法验证成功",
	}

	this.Success(ctx, "查询语法验证成功", response)
}

// ExecuteQueryAction HTTP处理方法 - 执行MongoDB查询
func (this *MongoQueryController) ExecuteQueryAction(ctx *gin.Context) {
	req := new(dto.ExecuteQueryRequest)
	err := ctx.BindJSON(req)
	if err != nil {
		this.Error(ctx, err)
		return
	}

	logger.DefaultLogger.Debug("执行MongoDB查询", "conn_id:", req.EsConnect, "database:", req.Database, "collection:", req.Collection)

	api := ev_api.NewEvWrapApi(req.EsConnect, util.GetEvUserID(ctx))

	// 计算skip值
	skip := 0
	if req.Page > 1 {
		skip = (req.Page - 1) * req.Limit
	}

	// 构建查询条件
	var filter primitive.D
	if req.Filters != nil && len(req.Filters) > 0 {
		filter = utils.ConvertToPrimitiveD(req.Filters)
	}

	// 构建查询命令
	queryCommand := primitive.D{
		primitive.E{Key: "find", Value: req.Collection},
		primitive.E{Key: "limit", Value: req.Limit},
	}

	// 添加skip
	if skip > 0 {
		queryCommand = append(queryCommand, primitive.E{Key: "skip", Value: skip})
	}

	// 添加查询条件
	if len(filter) > 0 {
		queryCommand = append(queryCommand, primitive.E{Key: "filter", Value: filter})
	}

	// 添加排序
	if len(req.Sorts) > 0 {
		sort := make(map[string]interface{})
		for _, sortItem := range req.Sorts {
			direction := 1
			if sortItem.Direction == "desc" {
				direction = -1
			}
			sort[sortItem.Field] = direction
		}
		queryCommand = append(queryCommand, primitive.E{Key: "sort", Value: sort})
	}

	// 添加投影
	if len(req.Projections) > 0 {
		projection := primitive.D{}
		for _, projItem := range req.Projections {
			include := 1
			if !projItem.Include {
				include = 0
			}
			projection = append(projection, primitive.E{Key: projItem.Field, Value: include})
		}
		queryCommand = append(queryCommand, primitive.E{Key: "projection", Value: projection})
	}

	// 执行查询
	result, err := api.ExecMongoCommand(ctx, req.Database, queryCommand, 30*time.Second)
	if err != nil {
		logger.DefaultLogger.Error("执行查询失败", "error:", err.Error())
		this.Error(ctx, err)
		return
	}

	// 获取总数
	var total int64 = 0

	// 直接使用count命令（兼容性更好）
	countCommand := primitive.D{
		primitive.E{Key: "count", Value: req.Collection},
	}

	// 如果有过滤条件，添加到count命令中
	if len(filter) > 0 {
		countCommand = append(countCommand, primitive.E{Key: "query", Value: filter})
	}

	logger.DefaultLogger.Debug("执行count命令", "command:", countCommand)

	countResult, err := api.ExecMongoCommand(ctx, req.Database, countCommand, 30*time.Second)
	if err == nil {
		logger.DefaultLogger.Debug("count命令返回结果", "result:", countResult)

		// 尝试多种可能的字段名
		if n, ok := countResult["n"].(float64); ok {
			total = int64(n)
			logger.DefaultLogger.Debug("从n字段获取总数", "total:", total)
		} else if n, ok := countResult["n"].(int64); ok {
			total = n
			logger.DefaultLogger.Debug("从n字段获取总数", "total:", total)
		} else if n, ok := countResult["n"].(int); ok {
			total = int64(n)
			logger.DefaultLogger.Debug("从n字段获取总数", "total:", total)
		} else if count, ok := countResult["count"].(float64); ok {
			total = int64(count)
			logger.DefaultLogger.Debug("从count字段获取总数", "total:", total)
		} else if count, ok := countResult["count"].(int64); ok {
			total = count
			logger.DefaultLogger.Debug("从count字段获取总数", "total:", total)
		} else if count, ok := countResult["count"].(int); ok {
			total = int64(count)
			logger.DefaultLogger.Debug("从count字段获取总数", "total:", total)
		} else {
			// 打印所有字段，帮助调试
			logger.DefaultLogger.Debug("count结果的所有字段:")
			for key, value := range countResult {
				logger.DefaultLogger.Debug("字段:", key, "值:", value, "类型:", fmt.Sprintf("%T", value))
			}
		}
		logger.DefaultLogger.Debug("获取总数成功", "total:", total)
	} else {
		logger.DefaultLogger.Error("获取总数失败", "error:", err.Error())
		// 如果获取总数失败，使用当前结果数量作为估算
		if cursor, ok := result["cursor"].(map[string]interface{}); ok {
			if firstBatch, ok := cursor["firstBatch"].([]interface{}); ok {
				total = int64(len(firstBatch))
				logger.DefaultLogger.Debug("使用结果数量作为总数", "total:", total)
			}
		}
	}

	response := &dto.ExecuteQueryResponse{
		Success: true,
		Result:  result,
		Total:   total,
		Page:    req.Page,
		Limit:   req.Limit,
		Message: "查询执行成功",
	}

	this.Success(ctx, "查询执行成功", response)
}

// GetCollectionFieldsAction 获取集合字段
func (this *MongoQueryController) GetCollectionFieldsAction(ctx *gin.Context) {
	var req dto.GetCollectionFieldsRequest
	err := ctx.BindJSON(&req)
	if err != nil {
		this.Error(ctx, err)
		return
	}

	logger.DefaultLogger.Debug("获取集合字段请求", "req:", req)

	// 使用find命令获取集合字段信息，限制返回数量以加快速度
	command := primitive.D{
		primitive.E{Key: "find", Value: req.Collection},
		primitive.E{Key: "limit", Value: 50}, // 限制返回50条文档
	}

	api := ev_api.NewEvWrapApi(req.EsConnect, util.GetEvUserID(ctx))
	result, err := api.ExecMongoCommand(ctx, req.Database, command, 30*time.Second)
	if err != nil {
		logger.DefaultLogger.Error("执行MongoDB命令失败", "error:", err.Error())
		this.Error(ctx, err)
		return
	}

	// 解析结果，提取字段信息
	fields := make(map[string]string)
	logger.DefaultLogger.Debug("MongoDB查询结果", "result:", result)

	if cursor, ok := result["cursor"].(map[string]interface{}); ok {
		logger.DefaultLogger.Debug("找到cursor", "cursor:", cursor)
		if firstBatch, ok := cursor["firstBatch"].([]interface{}); ok {
			logger.DefaultLogger.Debug("找到firstBatch", "count:", len(firstBatch))
			for _, doc := range firstBatch {
				if docMap, ok := doc.(map[string]interface{}); ok {
					logger.DefaultLogger.Debug("处理文档", "doc:", docMap)
					for fieldName, fieldValue := range docMap {
						if _, exists := fields[fieldName]; !exists {
							// 推断字段类型
							fieldType := inferFieldType(fieldValue)
							fields[fieldName] = fieldType
							logger.DefaultLogger.Debug("发现字段", "name:", fieldName, "value:", fieldValue, "type:", fieldType)
						}
					}
				}
			}
		}
	}

	// 转换为字段列表
	var fieldList []map[string]string
	for name, fieldType := range fields {
		fieldList = append(fieldList, map[string]string{
			"name": name,
			"type": fieldType,
		})
	}

	// 如果没有找到字段，至少添加一个默认字段
	if len(fieldList) == 0 {
		logger.DefaultLogger.Debug("集合中没有找到字段，添加默认字段")
		fieldList = append(fieldList, map[string]string{
			"name": "_id",
			"type": "objectId",
		})
	}

	// 直接返回字段列表，符合前端期望的格式
	this.Success(ctx, "获取集合字段成功", map[string]interface{}{
		"fields": fieldList,
	})
}

// GetCollectionIndexesAction HTTP处理方法 - 获取集合索引信息
func (this *MongoQueryController) GetCollectionIndexesAction(ctx *gin.Context) {
	var req dto.GetCollectionIndexesRequest
	err := ctx.BindJSON(&req)
	if err != nil {
		this.Error(ctx, err)
		return
	}

	logger.DefaultLogger.Debug("获取集合索引请求", "req:", req)

	// 使用listIndexes命令获取集合索引信息
	command := primitive.D{
		primitive.E{Key: "listIndexes", Value: req.Collection},
	}

	api := ev_api.NewEvWrapApi(req.EsConnect, util.GetEvUserID(ctx))
	result, err := api.ExecMongoCommand(ctx, req.Database, command, 30*time.Second)
	if err != nil {
		logger.DefaultLogger.Error("执行MongoDB命令失败", "error:", err.Error())
		this.Error(ctx, err)
		return
	}

	// 解析结果，提取索引信息
	var indexes []map[string]interface{}
	logger.DefaultLogger.Debug("MongoDB索引查询结果", "result:", result)

	if cursor, ok := result["cursor"].(map[string]interface{}); ok {
		logger.DefaultLogger.Debug("找到索引cursor", "cursor:", cursor)
		if firstBatch, ok := cursor["firstBatch"].([]interface{}); ok {
			logger.DefaultLogger.Debug("找到索引firstBatch", "count:", len(firstBatch))
			for _, index := range firstBatch {
				if indexMap, ok := index.(map[string]interface{}); ok {
					// 格式化索引信息
					formattedIndex := map[string]interface{}{
						"name":       indexMap["name"],
						"key":        indexMap["key"],
						"unique":     indexMap["unique"],
						"sparse":     indexMap["sparse"],
						"background": indexMap["background"],
					}
					indexes = append(indexes, formattedIndex)
					logger.DefaultLogger.Debug("发现索引", "name:", indexMap["name"], "key:", indexMap["key"])
				}
			}
		}
	}

	// 如果没有找到索引，至少添加一个默认索引
	if len(indexes) == 0 {
		logger.DefaultLogger.Debug("集合中没有找到索引，添加默认索引")
		indexes = append(indexes, map[string]interface{}{
			"name":   "_id_",
			"key":    map[string]interface{}{"_id": 1},
			"unique": true,
		})
	}

	// 直接返回索引列表，符合前端期望的格式
	this.Success(ctx, "获取集合索引成功", map[string]interface{}{
		"indexes": indexes,
	})
}

// DeleteDocumentAction HTTP处理方法 - 删除MongoDB文档
func (this *MongoQueryController) DeleteDocumentAction(ctx *gin.Context) {
	req := new(dto.DeleteDocumentRequest)
	err := ctx.BindJSON(req)
	if err != nil {
		this.Error(ctx, err)
		return
	}

	logger.DefaultLogger.Debug("删除MongoDB文档", "conn_id:", req.EsConnect, "database:", req.Database, "collection:", req.Collection, "document_id:", req.DocumentId)

	api := ev_api.NewEvWrapApi(req.EsConnect, util.GetEvUserID(ctx))

	// 执行删除命令
	result, err := api.MongoDeleteDocument(ctx, req.Database, req.Collection, req.DocumentId, nil)
	if err != nil {
		logger.DefaultLogger.Error("删除文档失败", "error:", err.Error())
		this.Error(ctx, err)
		return
	}

	logger.DefaultLogger.Debug("删除文档结果", "result:", result)

	this.Success(ctx, "删除文档成功", result)
}

// BatchDeleteDocumentsAction HTTP处理方法 - 批量删除MongoDB文档
func (this *MongoQueryController) BatchDeleteDocumentsAction(ctx *gin.Context) {
	req := new(dto.BatchDeleteDocumentsRequest)
	err := ctx.BindJSON(req)
	if err != nil {
		this.Error(ctx, err)
		return
	}

	logger.DefaultLogger.Debug("批量删除MongoDB文档", "conn_id:", req.EsConnect, "database:", req.Database, "collection:", req.Collection, "document_ids_count:", len(req.DocumentIds))

	api := ev_api.NewEvWrapApi(req.EsConnect, util.GetEvUserID(ctx))

	// 构建批量删除命令
	deletes := make([]map[string]interface{}, 0, len(req.DocumentIds))
	for _, documentId := range req.DocumentIds {
		deletes = append(deletes, map[string]interface{}{
			"q": map[string]interface{}{
				"_id": map[string]interface{}{
					"$oid": documentId,
				},
			},
			"limit": 1,
		})
	}

	deleteCommand := primitive.D{
		primitive.E{Key: "delete", Value: req.Collection},
		primitive.E{Key: "deletes", Value: deletes},
	}

	// 执行批量删除命令
	result, err := api.ExecMongoCommand(ctx, req.Database, deleteCommand, 30*time.Second)
	if err != nil {
		logger.DefaultLogger.Error("批量删除文档失败", "error:", err.Error())
		this.Error(ctx, err)
		return
	}

	logger.DefaultLogger.Debug("批量删除文档结果", "result:", result)

	// 检查删除结果
	if writeResult, ok := result["writeErrors"]; ok && writeResult != nil {
		this.Error(ctx, fmt.Errorf("批量删除文档失败: %v", writeResult))
		return
	}

	this.Success(ctx, "批量删除文档成功", result)
}

// inferFieldType 推断字段类型
func inferFieldType(value interface{}) string {
	// 处理 nil 值
	if value == nil {
		return "null"
	}

	// 使用反射来获取真实的类型
	switch v := value.(type) {
	case string:
		// 检查是否是ObjectId格式（24位十六进制字符串）
		if len(v) == 24 {
			// 验证是否为有效的十六进制字符串
			if matched, _ := regexp.MatchString("^[0-9a-fA-F]{24}$", v); matched {
				return "objectId"
			}
		}
		// 检查是否是日期时间格式
		if len(v) > 10 && (strings.Contains(v, "T") || strings.Contains(v, "-")) {
			// 尝试解析为时间
			if _, err := time.Parse(time.RFC3339, v); err == nil {
				return "date"
			}
			if _, err := time.Parse("2006-01-02T15:04:05.000Z", v); err == nil {
				return "date"
			}
		}
		return "string"
	case int, int8, int16, int32, int64:
		return "number"
	case uint, uint8, uint16, uint32, uint64:
		return "number"
	case float32, float64:
		return "number"
	case bool:
		return "boolean"
	case []interface{}:
		return "array"
	case map[string]interface{}:
		// 检查是否是ObjectId对象
		if oid, ok := v["$oid"]; ok {
			if strOid, ok := oid.(string); ok && len(strOid) == 24 {
				return "objectId"
			}
		}
		return "object"
	case time.Time:
		return "date"
	default:
		// 使用反射获取类型信息
		val := reflect.ValueOf(value)
		if val.Kind() == reflect.Ptr {
			val = val.Elem()
		}

		switch val.Kind() {
		case reflect.String:
			return "string"
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			return "number"
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			return "number"
		case reflect.Float32, reflect.Float64:
			return "number"
		case reflect.Bool:
			return "boolean"
		case reflect.Slice, reflect.Array:
			return "array"
		case reflect.Map:
			return "object"
		case reflect.Struct:
			// 检查是否是时间类型
			if val.Type().String() == "time.Time" {
				return "date"
			}
			return "object"
		default:
			// 尝试转换为字符串来判断
			str := fmt.Sprintf("%v", v)
			if str == "true" || str == "false" {
				return "boolean"
			}
			if _, err := strconv.Atoi(str); err == nil {
				return "number"
			}
			if _, err := strconv.ParseFloat(str, 64); err == nil {
				return "number"
			}
			return "string"
		}
	}
}

// ExportDataAction HTTP处理方法 - 导出MongoDB数据
func (this *MongoQueryController) ExportDataAction(ctx *gin.Context) {
	req := new(dto.ExportDataRequest)
	err := ctx.BindJSON(req)
	if err != nil {
		this.Error(ctx, err)
		return
	}

	logger.DefaultLogger.Debug("导出MongoDB数据", "conn_id:", req.EsConnect, "database:", req.Database, "collection:", req.Collection, "format:", req.Format)

	api := ev_api.NewEvWrapApi(req.EsConnect, util.GetEvUserID(ctx))

	// 构建查询命令（不分页，获取所有数据）
	queryCommand := primitive.D{
		primitive.E{Key: "find", Value: req.Collection},
	}

	// 添加查询条件
	if len(req.Filters) > 0 {
		filter := make(map[string]interface{})
		for _, filterItem := range req.Filters {
			// 确保字段名和值都不为空
			if filterItem.Field == "" || filterItem.Value == nil {
				continue
			}

			switch filterItem.Operator {
			case "eq":
				filter[filterItem.Field] = filterItem.Value
			case "ne":
				filter[filterItem.Field] = map[string]interface{}{"$ne": filterItem.Value}
			case "gt":
				filter[filterItem.Field] = map[string]interface{}{"$gt": filterItem.Value}
			case "gte":
				filter[filterItem.Field] = map[string]interface{}{"$gte": filterItem.Value}
			case "lt":
				filter[filterItem.Field] = map[string]interface{}{"$lt": filterItem.Value}
			case "lte":
				filter[filterItem.Field] = map[string]interface{}{"$lte": filterItem.Value}
			case "in":
				filter[filterItem.Field] = map[string]interface{}{"$in": filterItem.Value}
			case "nin":
				filter[filterItem.Field] = map[string]interface{}{"$nin": filterItem.Value}
			case "regex":
				filter[filterItem.Field] = map[string]interface{}{"$regex": filterItem.Value}
			case "exists":
				filter[filterItem.Field] = map[string]interface{}{"$exists": true}
			case "not_exists":
				filter[filterItem.Field] = map[string]interface{}{"$exists": false}
			case "like":
				if strValue, ok := filterItem.Value.(string); ok {
					filter[filterItem.Field] = map[string]interface{}{"$regex": strValue, "$options": "i"}
				}
			case "likeStart":
				if strValue, ok := filterItem.Value.(string); ok {
					filter[filterItem.Field] = map[string]interface{}{"$regex": "^" + strValue, "$options": "i"}
				}
			case "likeEnd":
				if strValue, ok := filterItem.Value.(string); ok {
					filter[filterItem.Field] = map[string]interface{}{"$regex": strValue + "$", "$options": "i"}
				}
			}
		}
		// 只有当filter不为空时才添加到查询命令中
		if len(filter) > 0 {
			queryCommand = append(queryCommand, primitive.E{Key: "filter", Value: filter})
		}
	}

	// 添加排序
	if len(req.Sorts) > 0 {
		sort := make(map[string]interface{})
		for _, sortItem := range req.Sorts {
			direction := 1
			if sortItem.Direction == "desc" {
				direction = -1
			}
			sort[sortItem.Field] = direction
		}
		queryCommand = append(queryCommand, primitive.E{Key: "sort", Value: sort})
	}

	// 添加投影
	if len(req.Projections) > 0 {
		projection := primitive.D{}
		for _, projItem := range req.Projections {
			include := 1
			if !projItem.Include {
				include = 0
			}
			projection = append(projection, primitive.E{Key: projItem.Field, Value: include})
		}
		queryCommand = append(queryCommand, primitive.E{Key: "projection", Value: projection})
	}

	// 执行查询获取所有数据
	result, err := api.ExecMongoCommand(ctx, req.Database, queryCommand, 60*time.Second) // 增加超时时间
	if err != nil {
		logger.DefaultLogger.Error("执行导出查询失败", "error:", err.Error())
		this.Error(ctx, err)
		return
	}

	// 解析查询结果
	var documents []map[string]interface{}
	if cursor, ok := result["cursor"].(map[string]interface{}); ok {
		if firstBatch, ok := cursor["firstBatch"].([]interface{}); ok {
			for _, doc := range firstBatch {
				if docMap, ok := doc.(map[string]interface{}); ok {
					documents = append(documents, docMap)
				}
			}
		}
	}

	// 根据格式生成文件
	var fileData []byte
	var filename string
	var contentType string

	switch req.Format {
	case "csv":
		fileData, filename, contentType = generateCSVFile(documents, req.Collection)
	case "json":
		fileData, filename, contentType = generateJSONFile(documents, req.Collection)
	default:
		fileData, filename, contentType = generateJSONFile(documents, req.Collection)
	}

	// 设置响应头
	ctx.Header("Content-Type", contentType)
	ctx.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	ctx.Header("Content-Length", fmt.Sprintf("%d", len(fileData)))

	// 返回文件数据
	ctx.Data(200, contentType, fileData)
}

// formatTimeValue 格式化时间值
func formatTimeValue(value interface{}) string {
	if value == nil {
		return ""
	}

	// 检查是否为字符串类型的时间格式
	if strValue, ok := value.(string); ok {
		// 检查是否为ISO 8601时间格式
		isoTimeRegex := regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d{3})?[+-]\d{2}:\d{2}$`)
		if isoTimeRegex.MatchString(strValue) {
			// 解析时间并格式化为本地时间
			if t, err := time.Parse(time.RFC3339, strValue); err == nil {
				return t.Format("2006-01-02 15:04:05")
			}
		}
		return strValue
	}

	return fmt.Sprintf("%v", value)
}

// generateCSVFile 生成CSV文件
func generateCSVFile(documents []map[string]interface{}, collectionName string) ([]byte, string, string) {
	if len(documents) == 0 {
		return []byte(""), fmt.Sprintf("%s_export_%s.csv", collectionName, time.Now().Format("20060102_150405")), "text/csv"
	}

	// 获取所有字段名
	fieldNames := make([]string, 0)
	fieldSet := make(map[string]bool)

	for _, doc := range documents {
		for fieldName := range doc {
			if !fieldSet[fieldName] {
				fieldSet[fieldName] = true
				fieldNames = append(fieldNames, fieldName)
			}
		}
	}

	// 生成CSV内容
	var csvContent strings.Builder

	// 写入表头
	for i, fieldName := range fieldNames {
		if i > 0 {
			csvContent.WriteString(",")
		}
		csvContent.WriteString(fmt.Sprintf("\"%s\"", fieldName))
	}
	csvContent.WriteString("\n")

	// 写入数据行
	for _, doc := range documents {
		for i, fieldName := range fieldNames {
			if i > 0 {
				csvContent.WriteString(",")
			}
			value := doc[fieldName]
			if value == nil {
				csvContent.WriteString("\"\"")
			} else {
				// 格式化时间值
				formattedValue := formatTimeValue(value)
				// 转义特殊字符
				formattedValue = strings.ReplaceAll(formattedValue, "\"", "\"\"")
				csvContent.WriteString(fmt.Sprintf("\"%s\"", formattedValue))
			}
		}
		csvContent.WriteString("\n")
	}

	filename := fmt.Sprintf("%s_export_%s.csv", collectionName, time.Now().Format("20060102_150405"))
	return []byte(csvContent.String()), filename, "text/csv"
}

// formatDocumentForJSON 格式化文档中的时间字段
func formatDocumentForJSON(doc map[string]interface{}) map[string]interface{} {
	formatted := make(map[string]interface{})
	for key, value := range doc {
		if strValue, ok := value.(string); ok {
			// 检查是否为ISO 8601时间格式
			isoTimeRegex := regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d{3})?[+-]\d{2}:\d{2}$`)
			if isoTimeRegex.MatchString(strValue) {
				// 解析时间并格式化为本地时间
				if t, err := time.Parse(time.RFC3339, strValue); err == nil {
					formatted[key] = t.Format("2006-01-02 15:04:05")
				} else {
					formatted[key] = strValue
				}
			} else {
				formatted[key] = strValue
			}
		} else {
			formatted[key] = value
		}
	}
	return formatted
}

// generateJSONFile 生成JSON文件
func generateJSONFile(documents []map[string]interface{}, collectionName string) ([]byte, string, string) {
	// 格式化文档中的时间字段
	formattedDocuments := make([]map[string]interface{}, len(documents))
	for i, doc := range documents {
		formattedDocuments[i] = formatDocumentForJSON(doc)
	}

	jsonData, err := json.MarshalIndent(formattedDocuments, "", "  ")
	if err != nil {
		logger.DefaultLogger.Error("生成JSON文件失败", "error:", err.Error())
		return []byte("[]"), fmt.Sprintf("%s_export_%s.json", collectionName, time.Now().Format("20060102_150405")), "application/json"
	}

	filename := fmt.Sprintf("%s_export_%s.json", collectionName, time.Now().Format("20060102_150405"))
	return jsonData, filename, "application/json"
}

// CreateDatabaseAction HTTP处理方法 - 创建MongoDB数据库
func (this *MongoQueryController) CreateDatabaseAction(ctx *gin.Context) {
	req := new(dto.CreateDatabaseRequest)
	err := ctx.BindJSON(req)
	if err != nil {
		this.Error(ctx, err)
		return
	}

	logger.DefaultLogger.Debug("创建MongoDB数据库", "conn_id:", req.EsConnect, "name:", req.Name)

	api := ev_api.NewEvWrapApi(req.EsConnect, util.GetEvUserID(ctx))

	// 创建数据库（通过创建集合来创建数据库）
	createCollectionCommand := primitive.D{
		primitive.E{Key: "create", Value: "temp_collection"},
	}

	_, err = api.ExecMongoCommand(ctx, req.Name, createCollectionCommand, 30*time.Second)
	if err != nil {
		logger.DefaultLogger.Error("创建数据库失败", "error:", err.Error())
		this.Error(ctx, err)
		return
	}

	// 删除临时集合
	dropCollectionCommand := primitive.D{
		primitive.E{Key: "drop", Value: "temp_collection"},
	}

	_, err = api.ExecMongoCommand(ctx, req.Name, dropCollectionCommand, 30*time.Second)
	if err != nil {
		logger.DefaultLogger.Warn("删除临时集合失败", "error:", err.Error())
		// 不返回错误，因为数据库已经创建成功
	}

	this.Success(ctx, "数据库创建成功", map[string]interface{}{
		"id":      req.Name,
		"success": true,
	})
}

// CreateCollectionAction HTTP处理方法 - 创建MongoDB集合
func (this *MongoQueryController) CreateCollectionAction(ctx *gin.Context) {
	req := new(dto.CreateCollectionRequest)
	err := ctx.BindJSON(req)
	if err != nil {
		this.Error(ctx, err)
		return
	}

	logger.DefaultLogger.Debug("创建MongoDB集合", "conn_id:", req.EsConnect, "database:", req.Database, "name:", req.Name)

	api := ev_api.NewEvWrapApi(req.EsConnect, util.GetEvUserID(ctx))

	// 构建创建集合命令
	createCommand := primitive.D{
		primitive.E{Key: "create", Value: req.Name},
	}

	// 如果是固定集合，添加相关选项
	if req.Capped {
		options := primitive.D{}
		if req.Size > 0 {
			options = append(options, primitive.E{Key: "capped", Value: true})
			options = append(options, primitive.E{Key: "size", Value: req.Size})
		}
		if req.Max > 0 {
			options = append(options, primitive.E{Key: "max", Value: req.Max})
		}
		if len(options) > 0 {
			createCommand = append(createCommand, primitive.E{Key: "options", Value: options})
		}
	}

	_, err = api.ExecMongoCommand(ctx, req.Database, createCommand, 30*time.Second)
	if err != nil {
		logger.DefaultLogger.Error("创建集合失败", "error:", err.Error())
		this.Error(ctx, err)
		return
	}

	this.Success(ctx, "集合创建成功", map[string]interface{}{
		"id":      req.Name,
		"success": true,
	})
}

// CreateDocumentAction HTTP处理方法 - 创建MongoDB文档
func (this *MongoQueryController) CreateDocumentAction(ctx *gin.Context) {
	req := new(dto.CreateDocumentRequest)
	err := ctx.BindJSON(req)
	if err != nil {
		this.Error(ctx, err)
		return
	}

	logger.DefaultLogger.Debug("创建MongoDB文档", "conn_id:", req.EsConnect, "database:", req.Database, "collection:", req.Collection)

	api := ev_api.NewEvWrapApi(req.EsConnect, util.GetEvUserID(ctx))

	result, err := api.MongoInsertDocument(ctx, req.Database, req.Collection, req.Document)
	if err != nil {
		logger.DefaultLogger.Error("创建文档失败", "error:", err.Error())
		this.Error(ctx, err)
		return
	}

	this.Success(ctx, "文档创建成功", map[string]interface{}{
		"id":      result,
		"success": true,
	})
}

// ExportCollectionAction HTTP处理方法 - 导出MongoDB集合
func (this *MongoQueryController) ExportCollectionAction(ctx *gin.Context) {
	req := new(dto.ExportCollectionReq)
	err := ctx.BindJSON(req)
	if err != nil {
		logger.DefaultLogger.Error("绑定JSON请求失败", "error:", err.Error())
		this.Error(ctx, err)
		return
	}

	logger.DefaultLogger.Debug("导出MongoDB集合", "conn_id:", req.EsConnect, "database:", req.Database, "collection:", req.Collection)

	api := ev_api.NewEvWrapApi(req.EsConnect, util.GetEvUserID(ctx))

	// 执行查询获取集合数据 - 限制导出数量以避免内存问题
	logger.DefaultLogger.Debug("开始查询集合数据", "database:", req.Database, "collection:", req.Collection)

	// 使用空的查询参数，避免排序字段问题
	var emptyFilter primitive.M
	var emptyProjection primitive.M
	var emptySort primitive.D

	logger.DefaultLogger.Debug("调用MongoFindDocuments", "database:", req.Database, "collection:", req.Collection)

	// 尝试使用最简单的查询方式
	result, err := api.MongoFindDocuments(ctx, req.Database, req.Collection, emptyProjection, emptyFilter, emptySort, 0, 0)
	if err != nil {
		logger.DefaultLogger.Error("查询集合数据失败，尝试备用方法", "error:", err, "database:", req.Database, "collection:", req.Collection)

		// 备用方法：使用nil参数
		logger.DefaultLogger.Debug("尝试备用查询方法")
		result, err = api.MongoFindDocuments(ctx, req.Database, req.Collection, nil, nil, nil, 0, 0)
		if err != nil {
			logger.DefaultLogger.Error("备用查询方法也失败", "error:", err, "database:", req.Database, "collection:", req.Collection)
			this.Error(ctx, fmt.Errorf("查询集合数据失败: %v", err))
			return
		}
	}

	logger.DefaultLogger.Debug("查询集合数据成功", "document_count:", len(result), "result_type:", fmt.Sprintf("%T", result))

	// 检查结果是否为空
	if result == nil {
		logger.DefaultLogger.Warn("查询结果为空，返回空数组")
		result = []primitive.M{}
	}

	// 转换文档格式 - 保持原始BSON格式，不进行时间格式化
	var docs []map[string]interface{}
	logger.DefaultLogger.Debug("开始转换文档格式", "result_length:", len(result))

	for i, doc := range result {
		// 将bson.M转换为map[string]interface{}
		docMap := map[string]interface{}(doc)
		docs = append(docs, docMap)
		logger.DefaultLogger.Debug("转换文档", "index:", i, "doc_keys:", len(docMap))
	}

	logger.DefaultLogger.Debug("准备生成JSON", "docs_count:", len(docs))

	// 生成纯JSON格式的BSON文档数组
	jsonData, err := json.MarshalIndent(docs, "", "  ")
	if err != nil {
		logger.DefaultLogger.Error("生成JSON文件失败", "error:", err.Error())
		this.Error(ctx, fmt.Errorf("生成JSON文件失败: %v", err))
		return
	}

	logger.DefaultLogger.Debug("JSON生成成功", "json_size:", len(jsonData), "json_preview:", string(jsonData[:min(200, len(jsonData))]))

	filename := fmt.Sprintf("%s_%s_export_%s.json", req.Database, req.Collection, time.Now().Format("20060102_150405"))
	contentType := "application/json"

	logger.DefaultLogger.Debug("设置响应头", "filename:", filename, "content_type:", contentType, "content_length:", len(jsonData))

	// 设置响应头
	ctx.Header("Content-Type", contentType)
	ctx.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	ctx.Header("Content-Length", fmt.Sprintf("%d", len(jsonData)))

	// 返回文件数据
	logger.DefaultLogger.Debug("返回文件数据", "data_size:", len(jsonData))
	ctx.Data(200, contentType, jsonData)
}

// min 辅助函数
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// ImportCollectionAction HTTP处理方法 - 导入MongoDB集合
func (this *MongoQueryController) ImportCollectionAction(ctx *gin.Context) {
	req := new(dto.ImportCollectionReq)
	err := ctx.BindJSON(req)
	if err != nil {
		this.Error(ctx, err)
		return
	}

	logger.DefaultLogger.Debug("导入MongoDB集合", "conn_id:", req.EsConnect, "database:", req.Database, "collection:", req.Collection, "documents_count:", len(req.Documents))

	api := ev_api.NewEvWrapApi(req.EsConnect, util.GetEvUserID(ctx))

	// 使用SDK的MongoInsertDocument方法逐个插入文档
	var insertedCount int64 = 0
	var errors []string

	for i, doc := range req.Documents {
		// 使用SDK的MongoInsertDocument API
		result, err := api.MongoInsertDocument(ctx, req.Database, req.Collection, doc)
		if err != nil {
			errorMsg := fmt.Sprintf("文档 %d 插入失败: %v", i+1, err.Error())
			errors = append(errors, errorMsg)
			logger.DefaultLogger.Error("插入文档失败", "index:", i, "error:", err.Error())
		} else {
			insertedCount++
			logger.DefaultLogger.Debug("文档插入成功", "index:", i, "result:", result)
		}
	}

	// 构建响应
	response := map[string]interface{}{
		"success":        len(errors) == 0,
		"inserted_count": insertedCount,
		"total_count":    len(req.Documents),
		"errors":         errors,
	}

	if len(errors) == 0 {
		this.Success(ctx, "集合导入成功", response)
	} else {
		this.Success(ctx, "集合导入完成，但存在部分错误", response)
	}
}

// RenameCollectionAction HTTP处理方法 - 重命名MongoDB集合
func (this *MongoQueryController) RenameCollectionAction(ctx *gin.Context) {
	req := new(dto.RenameCollectionReq)
	err := ctx.BindJSON(req)
	if err != nil {
		this.Error(ctx, err)
		return
	}

	logger.DefaultLogger.Debug("重命名MongoDB集合", "conn_id:", req.EsConnect, "database:", req.Database, "old_collection:", req.OldCollection, "new_collection:", req.NewCollection)

	api := ev_api.NewEvWrapApi(req.EsConnect, util.GetEvUserID(ctx))

	// 构建重命名集合命令
	renameCommand := primitive.D{
		primitive.E{Key: "renameCollection", Value: req.Database + "." + req.OldCollection},
		primitive.E{Key: "to", Value: req.Database + "." + req.NewCollection},
		primitive.E{Key: "dropTarget", Value: false}, // 如果目标集合存在，不删除
	}

	// 执行重命名集合命令 - 必须在admin数据库下执行
	result, err := api.ExecMongoCommand(ctx, "admin", renameCommand, 30*time.Second)
	if err != nil {
		logger.DefaultLogger.Error("重命名集合失败", "error:", err)
		this.Error(ctx, fmt.Errorf("重命名集合失败: %v", err))
		return
	}

	logger.DefaultLogger.Debug("重命名集合成功", "result:", result)

	// 返回成功响应
	this.Success(ctx, "集合重命名成功", map[string]interface{}{
		"old_collection": req.OldCollection,
		"new_collection": req.NewCollection,
	})
}

// DeleteCollectionAction HTTP处理方法 - 删除MongoDB集合
func (this *MongoQueryController) DeleteCollectionAction(ctx *gin.Context) {
	req := new(dto.DeleteCollectionReq)
	err := ctx.BindJSON(req)
	if err != nil {
		this.Error(ctx, err)
		return
	}

	logger.DefaultLogger.Debug("删除MongoDB集合", "conn_id:", req.EsConnect, "database:", req.Database, "collection:", req.Collection)

	api := ev_api.NewEvWrapApi(req.EsConnect, util.GetEvUserID(ctx))

	// 构建删除集合命令
	dropCommand := primitive.D{
		primitive.E{Key: "drop", Value: req.Collection},
	}

	// 执行删除集合命令
	result, err := api.ExecMongoCommand(ctx, req.Database, dropCommand, 30*time.Second)
	if err != nil {
		logger.DefaultLogger.Error("删除集合失败", "error:", err)
		this.Error(ctx, fmt.Errorf("删除集合失败: %v", err))
		return
	}

	logger.DefaultLogger.Debug("删除集合成功", "result:", result)

	// 返回成功响应
	this.Success(ctx, "集合删除成功", map[string]interface{}{
		"collection": req.Collection,
	})
}

// ClearCollectionAction HTTP处理方法 - 清空MongoDB集合
func (this *MongoQueryController) ClearCollectionAction(ctx *gin.Context) {
	req := new(dto.ClearCollectionReq)
	err := ctx.BindJSON(req)
	if err != nil {
		this.Error(ctx, err)
		return
	}

	logger.DefaultLogger.Debug("清空MongoDB集合", "conn_id:", req.EsConnect, "database:", req.Database, "collection:", req.Collection)

	api := ev_api.NewEvWrapApi(req.EsConnect, util.GetEvUserID(ctx))

	// 构建清空集合命令 - 删除所有文档但保留集合结构
	deleteCommand := primitive.D{
		primitive.E{Key: "delete", Value: req.Collection},
		primitive.E{Key: "deletes", Value: []map[string]interface{}{
			{
				"q":     map[string]interface{}{}, // 空查询条件，删除所有文档
				"limit": 0,                        // 0表示删除所有匹配的文档
			},
		}},
	}

	// 执行清空集合命令
	result, err := api.ExecMongoCommand(ctx, req.Database, deleteCommand, 30*time.Second)
	if err != nil {
		logger.DefaultLogger.Error("清空集合失败", "error:", err)
		this.Error(ctx, fmt.Errorf("清空集合失败: %v", err))
		return
	}

	logger.DefaultLogger.Debug("清空集合成功", "result:", result)

	// 返回成功响应
	this.Success(ctx, "集合清空成功", map[string]interface{}{
		"collection": req.Collection,
	})
}

// UpdateIndexAction HTTP处理方法 - 修改MongoDB索引
func (this *MongoQueryController) UpdateIndexAction(ctx *gin.Context) {
	req := new(dto.UpdateIndexRequest)
	err := ctx.BindJSON(req)
	if err != nil {
		this.Error(ctx, err)
		return
	}

	logger.DefaultLogger.Debug("修改MongoDB索引", "conn_id:", req.EsConnect, "database:", req.Database, "collection:", req.Collection, "old_name:", req.OldName, "new_name:", req.NewName)

	api := ev_api.NewEvWrapApi(req.EsConnect, util.GetEvUserID(ctx))

	// 先删除旧索引
	dropIndexCommand := primitive.D{
		primitive.E{Key: "dropIndexes", Value: req.Collection},
		primitive.E{Key: "index", Value: req.OldName},
	}

	_, err = api.ExecMongoCommand(ctx, req.Database, dropIndexCommand, 30*time.Second)
	if err != nil {
		logger.DefaultLogger.Error("删除旧索引失败", "error:", err.Error())
		this.Error(ctx, err)
		return
	}

	// 创建新索引
	createIndexCommand := primitive.D{
		primitive.E{Key: "createIndexes", Value: req.Collection},
		primitive.E{Key: "indexes", Value: []map[string]interface{}{
			{
				"key":        req.Key,
				"name":       req.NewName,
				"unique":     req.Unique,
				"sparse":     req.Sparse,
				"background": req.Background,
			},
		}},
	}

	_, err = api.ExecMongoCommand(ctx, req.Database, createIndexCommand, 30*time.Second)
	if err != nil {
		logger.DefaultLogger.Error("创建新索引失败", "error:", err.Error())
		this.Error(ctx, err)
		return
	}

	response := &dto.UpdateIndexResponse{
		Success: true,
		Message: "索引修改成功",
		Result: map[string]interface{}{
			"oldName": req.OldName,
			"newName": req.NewName,
		},
	}

	this.Success(ctx, "索引修改成功", response)
}

// CreateIndexAction HTTP处理方法 - 新建MongoDB索引
func (this *MongoQueryController) CreateIndexAction(ctx *gin.Context) {
	req := new(dto.CreateIndexRequest)
	err := ctx.BindJSON(req)
	if err != nil {
		this.Error(ctx, err)
		return
	}

	logger.DefaultLogger.Debug("新建MongoDB索引", "conn_id:", req.EsConnect, "database:", req.Database, "collection:", req.Collection, "key:", req.Key, "name:", req.Name)

	api := ev_api.NewEvWrapApi(req.EsConnect, util.GetEvUserID(ctx))

	// 创建新索引
	createIndexCommand := primitive.D{
		primitive.E{Key: "createIndexes", Value: req.Collection},
		primitive.E{Key: "indexes", Value: []map[string]interface{}{
			{
				"key":        req.Key,
				"name":       req.Name,
				"unique":     req.Unique,
				"sparse":     req.Sparse,
				"background": req.Background,
			},
		}},
	}

	_, err = api.ExecMongoCommand(ctx, req.Database, createIndexCommand, 30*time.Second)
	if err != nil {
		logger.DefaultLogger.Error("创建新索引失败", "error:", err.Error())
		this.Error(ctx, err)
		return
	}

	this.Success(ctx, "索引创建成功", nil)
}

// DeleteIndexAction HTTP处理方法 - 删除MongoDB索引
func (this *MongoQueryController) DeleteIndexAction(ctx *gin.Context) {
	req := new(dto.DeleteIndexRequest)
	err := ctx.BindJSON(req)
	if err != nil {
		this.Error(ctx, err)
		return
	}

	logger.DefaultLogger.Debug("删除MongoDB索引", "conn_id:", req.EsConnect, "database:", req.Database, "collection:", req.Collection, "name:", req.Name)

	api := ev_api.NewEvWrapApi(req.EsConnect, util.GetEvUserID(ctx))

	// 构建删除索引命令
	dropIndexCommand := primitive.D{
		primitive.E{Key: "dropIndexes", Value: req.Collection},
		primitive.E{Key: "index", Value: req.Name},
	}

	// 执行删除索引命令
	result, err := api.ExecMongoCommand(ctx, req.Database, dropIndexCommand, 30*time.Second)
	if err != nil {
		logger.DefaultLogger.Error("删除索引失败", "error:", err.Error())
		this.Error(ctx, err)
		return
	}

	logger.DefaultLogger.Debug("删除索引成功", "result:", result)

	// 返回成功响应
	this.Success(ctx, "索引删除成功", map[string]interface{}{
		"index": req.Name,
	})
}

// MongoDB表格操作API - 查询文档
func (this *MongoQueryController) FindDocumentsAction(ctx *gin.Context) {
	req := new(dto.FindDocumentsReq)
	err := ctx.BindJSON(req)
	if err != nil {
		this.Error(ctx, err)
		return
	}

	logger.DefaultLogger.Debug("查询文档", "conn_id:", req.EsConnect, "database:", req.Database, "collection:", req.Collection, "filter:", req.Filter, "projection:", req.Projection, "sort:", req.Sort, "page:", req.Page, "skip:", req.Skip)

	api := ev_api.NewEvWrapApi(req.EsConnect, util.GetEvUserID(ctx))

	// 使用SDK的MongoFindDocuments API
	sort := utils.ConvertToPrimitiveD(req.Sort)

	result, err := api.MongoFindDocuments(ctx, req.Database, req.Collection, req.Projection, req.Filter, sort, int64(req.Skip), int64(req.Page))
	if err != nil {
		logger.DefaultLogger.Error("查询文档失败", "error:", err.Error())
		this.Error(ctx, err)
		return
	}

	// 获取总数
	var total int64 = 0
	countResult, err := api.MongoCountDocuments(ctx, req.Database, req.Collection, req.Filter)
	if err == nil {
		// countResult已经是int64类型，直接使用
		total = countResult
		logger.DefaultLogger.Debug("获取总数成功", "total:", total)
	} else {
		logger.DefaultLogger.Error("获取总数失败", "error:", err.Error())
		// 如果获取总数失败，使用当前结果数量作为估算
		total = int64(len(result))
	}

	response := &dto.FindDocumentsResponse{
		Success: true,
		Result:  result,
		Total:   total,
		Message: "文档查询成功",
	}

	this.Success(ctx, "文档查询成功", response)
}

// ListCollectionsAction HTTP处理方法 - 处理列出集合请求
func (this *MongoQueryController) ListCollectionsAction(ctx *gin.Context) {
	req := new(dto.ListCollectionsReq)
	err := ctx.BindJSON(req)
	if err != nil {
		this.Error(ctx, err)
		return
	}

	logger.DefaultLogger.Debug("列出MongoDB集合", "conn_id:", req.EsConnect, "database:", req.Database)

	api := ev_api.NewEvWrapApi(req.EsConnect, util.GetEvUserID(ctx))

	// 执行listCollections命令
	result, err := api.ExecMongoCommand(ctx, req.Database, primitive.D{
		{"listCollections", 1},
	}, 30*time.Second)

	if err != nil {
		this.Error(ctx, err)
		return
	}

	response := &dto.ListCollectionsResponse{}

	// 解析集合列表
	if cursor, ok := result["cursor"].(map[string]interface{}); ok {
		if firstBatch, ok := cursor["firstBatch"].([]interface{}); ok {
			for _, collection := range firstBatch {
				if collectionMap, ok := collection.(map[string]interface{}); ok {
					response.Collections = append(response.Collections, map[string]interface{}(collectionMap))
				}
			}
		}
	}

	this.Success(ctx, "获取集合列表成功", response)
}

// ListDatabasesAction HTTP处理方法 - 处理列出数据库请求
func (this *MongoQueryController) ListDatabasesAction(ctx *gin.Context) {
	req := new(dto.ListDatabasesReq)
	err := ctx.BindJSON(req)
	if err != nil {
		this.Error(ctx, err)
		return
	}

	logger.DefaultLogger.Debug("列出MongoDB数据库", "conn_id:", req.EsConnect)

	api := ev_api.NewEvWrapApi(req.EsConnect, util.GetEvUserID(ctx))

	response := &dto.ListDatabasesResponse{}

	// 尝试执行listDatabases命令
	var result interface{}
	var execErr error

	// 尝试在test数据库中执行
	result, execErr = api.ExecMongoCommand(ctx, "test", primitive.D{
		primitive.E{Key: "listDatabases", Value: 1},
	}, 30*time.Second)

	if execErr != nil {
		logger.DefaultLogger.Warn("在test数据库中执行listDatabases失败", "error:", execErr.Error())

		// 尝试在admin数据库中执行
		result, execErr = api.ExecMongoCommand(ctx, "admin", primitive.D{
			primitive.E{Key: "listDatabases", Value: 1},
		}, 30*time.Second)

		if execErr != nil {
			logger.DefaultLogger.Error("在admin数据库中也执行失败", "error:", execErr.Error())

			// 如果listDatabases命令失败，尝试手动检查一些常见的数据库
			logger.DefaultLogger.Info("尝试手动检查常见数据库")
			commonDatabases := []string{"test", "admin", "local", "config"}

			for _, dbName := range commonDatabases {
				// 尝试在每个数据库中执行一个简单的命令来检查是否存在
				_, checkErr := api.ExecMongoCommand(ctx, dbName, primitive.D{
					primitive.E{Key: "ping", Value: 1},
				}, 10*time.Second)

				if checkErr == nil {
					response.Databases = append(response.Databases, map[string]interface{}{
						"name":       dbName,
						"sizeOnDisk": float64(0),
						"empty":      false,
					})
					logger.DefaultLogger.Debug("发现数据库", "name:", dbName)
				}
			}

			if len(response.Databases) > 0 {
				logger.DefaultLogger.Info("手动检查发现数据库", "count:", len(response.Databases))
				this.Success(ctx, "获取数据库列表成功", response)
				return
			}

			this.Error(ctx, execErr)
			return
		}
	}

	// 添加调试日志
	logger.DefaultLogger.Debug("listDatabases命令执行结果", "result:", result)

	// 尝试解析结果 - 支持多种类型
	if resultMap, ok := result.(map[string]interface{}); ok {
		logger.DefaultLogger.Debug("结果转换为map[string]interface{}成功", "keys:", getMapKeys(resultMap))
		parseDatabasesFromMap(resultMap, response)
	} else if resultPrimitive, ok := result.(primitive.M); ok {
		logger.DefaultLogger.Debug("结果转换为primitive.M成功", "keys:", getMapKeys(map[string]interface{}(resultPrimitive)))
		parseDatabasesFromMap(map[string]interface{}(resultPrimitive), response)
	} else {
		logger.DefaultLogger.Warn("结果类型不支持", "actual_type:", fmt.Sprintf("%T", result))
	}

	logger.DefaultLogger.Debug("最终数据库列表", "count:", len(response.Databases))

	this.Success(ctx, "获取数据库列表成功", response)
}

// MongoDB表格操作API - 更新文档
func (this *MongoQueryController) UpdateDocumentAction(ctx *gin.Context) {
	req := new(dto.UpdateDocumentReq)
	err := ctx.BindJSON(req)
	if err != nil {
		this.Error(ctx, err)
		return
	}

	logger.DefaultLogger.Debug("更新文档", "conn_id:", req.EsConnect, "database:", req.Database, "collection:", req.Collection, "filter:", req.Filter, "update:", req.Update)

	api := ev_api.NewEvWrapApi(req.EsConnect, util.GetEvUserID(ctx))

	// 使用SDK的MongoUpdateDocument API
	matchedCount, modifiedCount, upsertedCount, upsertedID, err := api.MongoUpdateDocument(ctx, req.Database, req.Collection, req.DocumentID, req.Filter, req.Update)
	if err != nil {
		logger.DefaultLogger.Error("更新文档失败", "error:", err.Error())
		this.Error(ctx, err)
		return
	}

	response := &dto.UpdateDocumentResponse{
		Success: true,
		Result: map[string]interface{}{
			"matchedCount":  matchedCount,
			"modifiedCount": modifiedCount,
			"upsertedCount": upsertedCount,
			"upsertedID":    upsertedID,
		},
		Message: "文档更新成功",
	}

	this.Success(ctx, "文档更新成功", response)
}

// parseDatabasesFromMap 辅助函数 - 从map中解析数据库列表
func parseDatabasesFromMap(resultMap map[string]interface{}, response *dto.ListDatabasesResponse) {
	// 尝试获取databases字段
	if databases, ok := resultMap["databases"].([]interface{}); ok {
		logger.DefaultLogger.Debug("找到databases字段([]interface{})", "count:", len(databases))
		for _, db := range databases {
			if dbMap, ok := db.(map[string]interface{}); ok {
				response.Databases = append(response.Databases, dbMap)
				logger.DefaultLogger.Debug("添加数据库", "name:", dbMap["name"])
			}
		}
	} else if databases, ok := resultMap["databases"].(primitive.A); ok {
		logger.DefaultLogger.Debug("找到databases字段(primitive.A)", "count:", len(databases))
		for _, db := range databases {
			if dbMap, ok := db.(primitive.M); ok {
				response.Databases = append(response.Databases, map[string]interface{}(dbMap))
				logger.DefaultLogger.Debug("添加数据库", "name:", dbMap["name"])
			}
		}
	} else {
		logger.DefaultLogger.Warn("未找到databases字段或类型不匹配", "available_keys:", getMapKeys(resultMap))
		// 尝试其他可能的字段名
		for key, value := range resultMap {
			logger.DefaultLogger.Debug("检查字段", "key:", key, "value_type:", fmt.Sprintf("%T", value))
		}
	}
}

// getMapKeys 辅助函数 - 获取map的所有键
func getMapKeys(m map[string]interface{}) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}
