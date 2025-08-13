package utils

import (
	primitive "github.com/1340691923/eve-plugin-sdk-go/ev_api/bson"
)

// ConvertToPrimitiveD 递归转换map[string]interface{}为primitive.D
func ConvertToPrimitiveD(data map[string]interface{}) primitive.D {
	result := primitive.D{}
	for key, value := range data {
		// 递归处理嵌套的map
		if nestedMap, ok := value.(map[string]interface{}); ok {
			result = append(result, primitive.E{Key: key, Value: ConvertToPrimitiveD(nestedMap)})
		} else if nestedSlice, ok := value.([]interface{}); ok {
			// 处理数组
			result = append(result, primitive.E{Key: key, Value: ConvertSliceToPrimitiveA(nestedSlice)})
		} else {
			// 处理基本类型
			result = append(result, primitive.E{Key: key, Value: value})
		}
	}
	return result
}

// ConvertSliceToPrimitiveA 转换[]interface{}为primitive.A
func ConvertSliceToPrimitiveA(data []interface{}) primitive.A {
	result := primitive.A{}
	for _, item := range data {
		if nestedMap, ok := item.(map[string]interface{}); ok {
			result = append(result, ConvertToPrimitiveD(nestedMap))
		} else if nestedSlice, ok := item.([]interface{}); ok {
			result = append(result, ConvertSliceToPrimitiveA(nestedSlice))
		} else {
			result = append(result, item)
		}
	}
	return result
}
