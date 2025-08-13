// ElasticView插件MongoDB指标DTO包 - 定义MongoDB指标查询接口的请求参数结构
package dto

// MongoMetricsReq 结构体 - MongoDB指标查询请求参数
// 用于接收前端传递的MongoDB指标查询参数
type MongoMetricsReq struct {
	EsConnect  int    `json:"es_connect"` // ES连接ID：指定要查询的ElasticSearch连接标识符
	Database   string `json:"database"`   // 数据库名称：指定要查询的MongoDB数据库
	Collection string `json:"collection"` // 集合名称：指定要查询的MongoDB集合
	Query      string `json:"query"`      // 查询条件：MongoDB查询JSON字符串
	Limit      int    `json:"limit"`      // 限制数量：返回结果的最大数量
}

// CreateDatabaseReq 结构体 - 创建数据库请求参数
type CreateDatabaseReq struct {
	EsConnect int    `json:"es_connect"` // ES连接ID
	Database  string `json:"database"`   // 数据库名称
}

// CreateCollectionReq 结构体 - 创建集合请求参数
type CreateCollectionReq struct {
	EsConnect  int    `json:"es_connect"` // ES连接ID
	Database   string `json:"database"`   // 数据库名称
	Collection string `json:"collection"` // 集合名称
	Options    string `json:"options"`    // 创建集合的选项（JSON字符串）
}

// ListDatabasesReq 结构体 - 列出数据库请求参数
type ListDatabasesReq struct {
	EsConnect int `json:"es_connect"` // ES连接ID
}

// ListCollectionsReq 结构体 - 列出集合请求参数
type ListCollectionsReq struct {
	EsConnect int    `json:"es_connect"` // ES连接ID
	Database  string `json:"database"`   // 数据库名称
}

// MongoMetricsResponse 结构体 - MongoDB指标查询响应数据
// 用于返回MongoDB指标查询结果
type MongoMetricsResponse struct {
	TotalCount    int64                    `json:"total_count"`    // 总记录数
	DocumentCount int64                    `json:"document_count"` // 文档数量
	IndexSize     int64                    `json:"index_size"`     // 索引大小（字节）
	DataSize      int64                    `json:"data_size"`      // 数据大小（字节）
	StorageSize   int64                    `json:"storage_size"`   // 存储大小（字节）
	AvgDocSize    float64                  `json:"avg_doc_size"`   // 平均文档大小（字节）
	SampleData    []map[string]interface{} `json:"sample_data"`    // 样本数据
	Indexes       []map[string]interface{} `json:"indexes"`        // 索引信息
}

// CreateDatabaseResponse 结构体 - 创建数据库响应数据
type CreateDatabaseResponse struct {
	Success bool   `json:"success"` // 是否成功
	Message string `json:"message"` // 响应消息
}

// CreateCollectionResponse 结构体 - 创建集合响应数据
type CreateCollectionResponse struct {
	Success bool   `json:"success"` // 是否成功
	Message string `json:"message"` // 响应消息
}

// ListDatabasesResponse 结构体 - 列出数据库响应数据
type ListDatabasesResponse struct {
	Databases []map[string]interface{} `json:"databases"` // 数据库列表
}

// ListCollectionsResponse 结构体 - 列出集合响应数据
type ListCollectionsResponse struct {
	Collections []map[string]interface{} `json:"collections"` // 集合列表
}

// ========== 新增的MongoDB监控指标DTO ==========

// MongoServerStatsReq 结构体 - MongoDB服务器统计请求参数
type MongoServerStatsReq struct {
	EsConnect int `json:"es_connect"` // ES连接ID
}

// MongoServerStatsResponse 结构体 - MongoDB服务器统计响应数据
type MongoServerStatsResponse struct {
	// 数据库性能指标
	Performance struct {
		SlowQueries  int64   `json:"slow_queries"`   // 慢查询数量
		AvgQueryTime float64 `json:"avg_query_time"` // 平均查询时间(ms)
		Operations   struct {
			Queries  int64 `json:"queries"`  // 查询操作数
			Inserts  int64 `json:"inserts"`  // 插入操作数
			Updates  int64 `json:"updates"`  // 更新操作数
			Deletes  int64 `json:"deletes"`  // 删除操作数
			GetMores int64 `json:"getmores"` // getMore操作数
			Commands int64 `json:"commands"` // 命令操作数
		} `json:"operations"`
		Connections struct {
			Current   int64 `json:"current"`   // 当前连接数
			Available int64 `json:"available"` // 可用连接数
			Active    int64 `json:"active"`    // 活跃连接数
		} `json:"connections"`
		Locks struct {
			GlobalLock struct {
				TotalTime     int64 `json:"total_time"`     // 全局锁总时间
				LockTime      int64 `json:"lock_time"`      // 锁等待时间
				CurrentQueue  int64 `json:"current_queue"`  // 当前队列
				ActiveClients int64 `json:"active_clients"` // 活跃客户端
			} `json:"global_lock"`
		} `json:"locks"`
		Indexes struct {
			Accesses  int64   `json:"accesses"`   // 索引访问次数
			Hits      int64   `json:"hits"`       // 索引命中次数
			Misses    int64   `json:"misses"`     // 索引未命中次数
			Resets    int64   `json:"resets"`     // 索引重置次数
			MissRatio float64 `json:"miss_ratio"` // 索引未命中率
		} `json:"indexes"`
	} `json:"performance"`

	// 资源使用指标
	Resources struct {
		Memory struct {
			Resident   int64 `json:"resident"`    // 常驻内存(MB)
			Virtual    int64 `json:"virtual"`     // 虚拟内存(MB)
			Mapped     int64 `json:"mapped"`      // 映射内存(MB)
			PageFaults int64 `json:"page_faults"` // 页面错误数
			HeapUsage  int64 `json:"heap_usage"`  // 堆内存使用(MB)
			HeapMax    int64 `json:"heap_max"`    // 堆内存最大值(MB)
		} `json:"memory"`
		CPU struct {
			UserCPU   float64 `json:"user_cpu"`   // 用户CPU使用率
			SystemCPU float64 `json:"system_cpu"` // 系统CPU使用率
			IOWait    float64 `json:"io_wait"`    // IO等待时间
		} `json:"cpu"`
		Disk struct {
			ReadBytes  int64 `json:"read_bytes"`  // 读取字节数
			WriteBytes int64 `json:"write_bytes"` // 写入字节数
			ReadOps    int64 `json:"read_ops"`    // 读取操作数
			WriteOps   int64 `json:"write_ops"`   // 写入操作数
		} `json:"disk"`
		Network struct {
			BytesIn     int64 `json:"bytes_in"`     // 输入字节数
			BytesOut    int64 `json:"bytes_out"`    // 输出字节数
			NumRequests int64 `json:"num_requests"` // 请求数
		} `json:"network"`
	} `json:"resources"`

	// 复制集指标
	Replication struct {
		IsMaster   bool   `json:"is_master"`   // 是否为主节点
		ReplicaSet string `json:"replica_set"` // 复制集名称
		Members    []struct {
			Name   string `json:"name"`   // 成员名称
			State  int    `json:"state"`  // 成员状态
			Uptime int64  `json:"uptime"` // 运行时间
			Optime int64  `json:"optime"` // 操作时间
			Lag    int64  `json:"lag"`    // 复制延迟
		} `json:"members"`
		Oplog struct {
			Size   int64 `json:"size"`   // Oplog大小
			Used   int64 `json:"used"`   // Oplog已使用
			Window int64 `json:"window"` // Oplog窗口时间
		} `json:"oplog"`
	} `json:"replication"`

	// 分片集群指标
	Sharding struct {
		IsMongos bool `json:"is_mongos"` // 是否为mongos
		IsShard  bool `json:"is_shard"`  // 是否为分片
		IsConfig bool `json:"is_config"` // 是否为配置服务器
		Shards   []struct {
			Name   string `json:"name"`   // 分片名称
			State  int    `json:"state"`  // 分片状态
			Chunks int64  `json:"chunks"` // 数据块数量
		} `json:"shards"`
		Balancer struct {
			Enabled    bool `json:"enabled"`     // 平衡器是否启用
			Active     bool `json:"active"`      // 平衡器是否活跃
			InBalancer bool `json:"in_balancer"` // 是否在平衡中
		} `json:"balancer"`
	} `json:"sharding"`

	// 系统信息
	System struct {
		Version   string `json:"version"`    // MongoDB版本
		Uptime    int64  `json:"uptime"`     // 运行时间(秒)
		Hostname  string `json:"hostname"`   // 主机名
		PID       int    `json:"pid"`        // 进程ID
		StartTime int64  `json:"start_time"` // 启动时间
	} `json:"system"`
}

// MongoDatabaseStatsReq 结构体 - MongoDB数据库统计请求参数
type MongoDatabaseStatsReq struct {
	EsConnect int    `json:"es_connect"` // ES连接ID
	Database  string `json:"database"`   // 数据库名称
}

// MongoDatabaseStatsResponse 结构体 - MongoDB数据库统计响应数据
type MongoDatabaseStatsResponse struct {
	Database    string `json:"database"`      // 数据库名称
	Collections int64  `json:"collections"`   // 集合数量
	Views       int64  `json:"views"`         // 视图数量
	Objects     int64  `json:"objects"`       // 对象数量
	AvgObjSize  int64  `json:"avg_obj_size"`  // 平均对象大小
	DataSize    int64  `json:"data_size"`     // 数据大小
	StorageSize int64  `json:"storage_size"`  // 存储大小
	Indexes     int64  `json:"indexes"`       // 索引数量
	IndexSize   int64  `json:"index_size"`    // 索引大小
	ScaleFactor int64  `json:"scale_factor"`  // 缩放因子
	FsUsedSize  int64  `json:"fs_used_size"`  // 文件系统使用大小
	FsTotalSize int64  `json:"fs_total_size"` // 文件系统总大小
}

// MongoCollectionStatsReq 结构体 - MongoDB集合统计请求参数
type MongoCollectionStatsReq struct {
	EsConnect  int    `json:"es_connect"` // ES连接ID
	Database   string `json:"database"`   // 数据库名称
	Collection string `json:"collection"` // 集合名称
}

// MongoCollectionStatsResponse 结构体 - MongoDB集合统计响应数据
type MongoCollectionStatsResponse struct {
	Collection     string           `json:"collection"`       // 集合名称
	Count          int64            `json:"count"`            // 文档数量
	Size           int64            `json:"size"`             // 数据大小
	AvgObjSize     int64            `json:"avg_obj_size"`     // 平均对象大小
	StorageSize    int64            `json:"storage_size"`     // 存储大小
	Indexes        int64            `json:"indexes"`          // 索引数量
	TotalIndexSize int64            `json:"total_index_size"` // 总索引大小
	IndexSizes     map[string]int64 `json:"index_sizes"`      // 各索引大小
	WiredTiger     struct {
		Metadata struct {
			FormatVersion int `json:"formatVersion"`
		} `json:"metadata"`
		Cache struct {
			BytesCurrentlyInCache int64 `json:"bytes currently in the cache"`
			MaxBytesConfigured    int64 `json:"maximum bytes configured"`
			PagesReadIntoCache    int64 `json:"pages read into cache"`
			PagesWrittenFromCache int64 `json:"pages written from cache"`
		} `json:"cache"`
	} `json:"wired_tiger"`
}
