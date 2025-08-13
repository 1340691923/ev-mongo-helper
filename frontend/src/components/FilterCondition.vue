<!-- MongoDB单个过滤条件组件 -->
<template>
  <div class="filter-condition">
    <div class="condition-content">
      <el-row :gutter="12" align="middle">
        <el-col :span="8">
          <el-select 
            v-model="condition.columnName" 
            placeholder="选择字段" 
            @change="handleColumnChange"
            class="condition-select"
            filterable
          >
            <el-option 
              v-for="col in columns" 
              :key="col.name" 
              :label="getColumnLabel(col)" 
              :value="col.name"
            />
          </el-select>
        </el-col>
        <el-col :span="6">
          <el-select 
            v-model="condition.comparator" 
            placeholder="选择操作符"
            class="condition-select"
            @change="handleComparatorChange"
          >
            <el-option 
              v-for="option in availableComparators" 
              :key="option.value" 
              :label="option.label" 
              :value="option.value"
            />
          </el-select>
        </el-col>
        <el-col :span="10">
          <!-- 日期类型输入框 -->
          <el-date-picker
            v-if="!isSpecialOperator && !isRangeOperator && !isInOperator && isDateField"
            v-model="condition.ftv"
            type="datetime"
            placeholder="选择日期时间"
            format="YYYY-MM-DD HH:mm:ss"
            value-format="YYYY-MM-DD HH:mm:ss"
            class="condition-input"
            style="width: 100%"
            :shortcuts="dateShortcuts"
          />
          <!-- 数字类型输入框 -->
          <el-input-number
            v-else-if="!isSpecialOperator && !isRangeOperator && !isInOperator && isNumberField"
            v-model="condition.ftv"
            placeholder="输入数值"
            class="condition-input"
            :controls="false"
            :precision="10"
            style="width: 100%"
          />
          <!-- 普通输入框 -->
          <el-input 
            v-else-if="!isSpecialOperator && !isRangeOperator && !isInOperator"
            v-model="condition.ftv" 
            placeholder="输入值"
            class="condition-input"
          />
          <!-- 日期类型的包含操作符输入 -->
          <el-select
            v-if="isInOperator && isDateField"
            v-model="condition.ftv"
            multiple
            filterable
            allow-create
            default-first-option
            placeholder="输入日期时间，格式：YYYY-MM-DD HH:mm:ss"
            class="condition-input"
            @change="handleInValueAdd"
            @keyup.enter="handleInDateEnter"
            ref="inDateSelectRef"
          >
            <el-option
              v-for="item in condition.ftv"
              :key="item"
              :label="item"
              :value="item"
            />
          </el-select>
          <!-- 数字类型的包含操作符输入 -->
          <el-select
            v-else-if="isInOperator && isNumberField"
            v-model="condition.ftv"
            multiple
            filterable
            allow-create
            default-first-option
            placeholder="输入数值，按Enter添加"
            class="condition-input"
            @change="handleInValueAdd"
            @keyup.enter="handleInNumberEnter"
            ref="inNumberSelectRef"
          >
            <el-option
              v-for="item in condition.ftv"
              :key="item"
              :label="item"
              :value="item"
            />
          </el-select>
          <!-- 字符串类型的包含操作符输入 -->
          <el-select
            v-else-if="isInOperator"
            v-model="condition.ftv"
            multiple
            filterable
            allow-create
            default-first-option
            placeholder="输入值，按Enter添加"
            class="condition-input"
            @change="handleInValueAdd"
            @keyup.enter="handleInEnter"
            ref="inSelectRef"
          >
            <el-option
              v-for="item in condition.ftv"
              :key="item"
              :label="item"
              :value="item"
            />
          </el-select>
          <!-- 日期范围选择 -->
          <template v-if="isRangeOperator && isDateField">
            <div class="range-input">
              <el-date-picker
                v-model="condition.ftv[0]"
                type="datetime"
                placeholder="开始时间"
                format="YYYY-MM-DD HH:mm:ss"
                value-format="YYYY-MM-DD HH:mm:ss"
                class="range-input-item"
                style="width: 100%"
                :shortcuts="dateRangeShortcuts"
              />
              <span class="range-separator">至</span>
              <el-date-picker
                v-model="condition.ftv[1]"
                type="datetime"
                placeholder="结束时间"
                format="YYYY-MM-DD HH:mm:ss"
                value-format="YYYY-MM-DD HH:mm:ss"
                class="range-input-item"
                style="width: 100%"
                :shortcuts="dateRangeShortcuts"
              />
            </div>
          </template>
          <!-- 数字范围选择 -->
          <template v-else-if="isRangeOperator && isNumberField">
            <div class="range-input">
              <el-input-number v-model="condition.ftv[0]" placeholder="最小值" class="range-input-item" :controls="false" style="width: 100%" />
              <span class="range-separator">至</span>
              <el-input-number v-model="condition.ftv[1]" placeholder="最大值" class="range-input-item" :controls="false" style="width: 100%" />
            </div>
          </template>
          <!-- 字符串范围选择 -->
          <template v-else-if="isRangeOperator">
            <div class="range-input">
              <el-input v-model="condition.ftv[0]" placeholder="最小值" class="range-input-item" />
              <span class="range-separator">至</span>
              <el-input v-model="condition.ftv[1]" placeholder="最大值" class="range-input-item" />
            </div>
          </template>
        </el-col>
      </el-row>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, nextTick } from 'vue'

const props = defineProps<{
  condition: {
    columnName: string
    comparator: string
    ftv: any
  }
  columns: Array<any>
}>()

const emit = defineEmits<{
  (e: 'update:condition', value: any): void
}>()

// 格式化日期为本地时间字符串
const formatLocalDateTime = (date) => {
  const year = date.getFullYear()
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const day = String(date.getDate()).padStart(2, '0')
  const hours = String(date.getHours()).padStart(2, '0')
  const minutes = String(date.getMinutes()).padStart(2, '0')
  const seconds = String(date.getSeconds()).padStart(2, '0')
  return `${year}-${month}-${day} ${hours}:${minutes}:${seconds}`
}

// 日期快捷选项
const dateShortcuts = [
  {
    text: '今天',
    value: () => {
      const now = new Date()
      return formatLocalDateTime(now)
    }
  },
  {
    text: '昨天',
    value: () => {
      const yesterday = new Date()
      yesterday.setDate(yesterday.getDate() - 1)
      return formatLocalDateTime(yesterday)
    }
  },
  {
    text: '一周前',
    value: () => {
      const weekAgo = new Date()
      weekAgo.setDate(weekAgo.getDate() - 7)
      return formatLocalDateTime(weekAgo)
    }
  },
  {
    text: '一个月前',
    value: () => {
      const monthAgo = new Date()
      monthAgo.setMonth(monthAgo.getMonth() - 1)
      return formatLocalDateTime(monthAgo)
    }
  },
  {
    text: '三个月前',
    value: () => {
      const threeMonthsAgo = new Date()
      threeMonthsAgo.setMonth(threeMonthsAgo.getMonth() - 3)
      return formatLocalDateTime(threeMonthsAgo)
    }
  },
  {
    text: '一年前',
    value: () => {
      const yearAgo = new Date()
      yearAgo.setFullYear(yearAgo.getFullYear() - 1)
      return formatLocalDateTime(yearAgo)
    }
  }
]

// 日期范围快捷选项
const dateRangeShortcuts = [
  {
    text: '最近一天',
    value: () => {
      const end = new Date()
      const start = new Date()
      start.setDate(start.getDate() - 1)
      return [formatLocalDateTime(start), formatLocalDateTime(end)]
    }
  },
  {
    text: '最近一周',
    value: () => {
      const end = new Date()
      const start = new Date()
      start.setDate(start.getDate() - 7)
      return [formatLocalDateTime(start), formatLocalDateTime(end)]
    }
  },
  {
    text: '最近一个月',
    value: () => {
      const end = new Date()
      const start = new Date()
      start.setMonth(start.getMonth() - 1)
      return [formatLocalDateTime(start), formatLocalDateTime(end)]
    }
  },
  {
    text: '最近三个月',
    value: () => {
      const end = new Date()
      const start = new Date()
      start.setMonth(start.getMonth() - 3)
      return [formatLocalDateTime(start), formatLocalDateTime(end)]
    }
  },
  {
    text: '最近一年',
    value: () => {
      const end = new Date()
      const start = new Date()
      start.setFullYear(start.getFullYear() - 1)
      return [formatLocalDateTime(start), formatLocalDateTime(end)]
    }
  },
  {
    text: '本月',
    value: () => {
      const now = new Date()
      const start = new Date(now.getFullYear(), now.getMonth(), 1)
      const end = new Date()
      return [formatLocalDateTime(start), formatLocalDateTime(end)]
    }
  },
  {
    text: '上月',
    value: () => {
      const now = new Date()
      const start = new Date(now.getFullYear(), now.getMonth() - 1, 1)
      const end = new Date(now.getFullYear(), now.getMonth(), 0)
      return [formatLocalDateTime(start), formatLocalDateTime(end)]
    }
  },
  {
    text: '本季度',
    value: () => {
      const now = new Date()
      const quarter = Math.floor(now.getMonth() / 3)
      const start = new Date(now.getFullYear(), quarter * 3, 1)
      const end = new Date()
      return [formatLocalDateTime(start), formatLocalDateTime(end)]
    }
  },
  {
    text: '上季度',
    value: () => {
      const now = new Date()
      const quarter = Math.floor(now.getMonth() / 3)
      const start = new Date(now.getFullYear(), (quarter - 1) * 3, 1)
      const end = new Date(now.getFullYear(), quarter * 3, 0)
      return [formatLocalDateTime(start), formatLocalDateTime(end)]
    }
  }
]

// 获取列标签
const getColumnLabel = (col) => {
  return col.label || col.name || col
}

// 获取当前选中字段的类型
const getCurrentFieldType = computed(() => {
  if (!props.condition.columnName) return 'string'
  
  const selectedColumn = props.columns.find(col => col.name === props.condition.columnName)
  if (!selectedColumn) return 'string'
  
  // 根据字段类型返回对应的MongoDB数据类型
  const fieldType = selectedColumn.type || 'string'
  
  // 映射字段类型到MongoDB数据类型
  const typeMapping = {
    'string': 'string',
    'number': 'number',
    'integer': 'number',
    'double': 'number',
    'decimal': 'number',
    'boolean': 'boolean',
    'date': 'date',
    'objectid': 'objectid',
    'array': 'array',
    'object': 'object',
    'null': 'null',
    'binary': 'binary',
    'regex': 'regex'
  }
  
  return typeMapping[fieldType] || 'string'
})

// 判断是否为数字字段
const isNumberField = computed(() => {
  const fieldType = getCurrentFieldType.value
  return fieldType === 'number' || fieldType === 'integer' || fieldType === 'double' || fieldType === 'decimal'
})

// 判断是否为日期字段
const isDateField = computed(() => {
  const fieldType = getCurrentFieldType.value
  return fieldType === 'date' || fieldType === 'datetime'
})

// 根据字段类型获取可用的操作符
const getComparatorsByType = (fieldType: string) => {
  const comparators = {
    // 字符串类型
    string: [
      { label: '等于', value: 'eq' },
      { label: '不等于', value: 'ne' },
      { label: '包含', value: 'in' },
      { label: '不包含', value: 'nin' },
      { label: '正则', value: 'regex' },
      { label: '存在', value: 'exists' },
      { label: '不存在', value: 'not_exists' },
      { label: '模糊查询', value: 'like' },
      { label: '模糊查询(开头)', value: 'likeStart' },
      { label: '模糊查询(结尾)', value: 'likeEnd' }
    ],
    // 数字类型
    number: [
      { label: '等于', value: 'eq' },
      { label: '不等于', value: 'ne' },
      { label: '大于', value: 'gt' },
      { label: '大于等于', value: 'gte' },
      { label: '小于', value: 'lt' },
      { label: '小于等于', value: 'lte' },
      { label: '包含', value: 'in' },
      { label: '不包含', value: 'nin' },
      { label: '存在', value: 'exists' },
      { label: '不存在', value: 'not_exists' }
    ],
    // 布尔类型
    boolean: [
      { label: '等于', value: 'eq' },
      { label: '不等于', value: 'ne' },
      { label: '存在', value: 'exists' },
      { label: '不存在', value: 'not_exists' }
    ],
    // 日期类型
    date: [
      { label: '等于', value: 'eq' },
      { label: '不等于', value: 'ne' },
      { label: '大于', value: 'gt' },
      { label: '大于等于', value: 'gte' },
      { label: '小于', value: 'lt' },
      { label: '小于等于', value: 'lte' },
      { label: '存在', value: 'exists' },
      { label: '不存在', value: 'not_exists' }
    ],
    // ObjectId类型
    objectid: [
      { label: '等于', value: 'eq' },
      { label: '不等于', value: 'ne' },
      { label: '包含', value: 'in' },
      { label: '不包含', value: 'nin' },
      { label: '存在', value: 'exists' },
      { label: '不存在', value: 'not_exists' }
    ],
    // 数组类型
    array: [
      { label: '等于', value: 'eq' },
      { label: '不等于', value: 'ne' },
      { label: '包含', value: 'in' },
      { label: '不包含', value: 'nin' },
      { label: '存在', value: 'exists' },
      { label: '不存在', value: 'not_exists' }
    ],
    // 对象类型
    object: [
      { label: '等于', value: 'eq' },
      { label: '不等于', value: 'ne' },
      { label: '存在', value: 'exists' },
      { label: '不存在', value: 'not_exists' }
    ],
    // Null类型
    null: [
      { label: '等于', value: 'eq' },
      { label: '不等于', value: 'ne' },
      { label: '存在', value: 'exists' },
      { label: '不存在', value: 'not_exists' }
    ],
    // 二进制类型
    binary: [
      { label: '等于', value: 'eq' },
      { label: '不等于', value: 'ne' },
      { label: '存在', value: 'exists' },
      { label: '不存在', value: 'not_exists' }
    ],
    // 正则表达式类型
    regex: [
      { label: '等于', value: 'eq' },
      { label: '不等于', value: 'ne' },
      { label: '存在', value: 'exists' },
      { label: '不存在', value: 'not_exists' }
    ]
  }
  
  return comparators[fieldType] || comparators.string
}

// 可用的操作符选项
const availableComparators = computed(() => {
  return getComparatorsByType(getCurrentFieldType.value)
})

// 判断是否为特殊操作符（不需要值的操作符）
const isSpecialOperator = computed(() => {
  return ['exists', 'not_exists'].includes(props.condition.comparator)
})

// 判断是否为范围操作符
const isRangeOperator = computed(() => {
  return ['range'].includes(props.condition.comparator)
})

// 判断是否为包含操作符
const isInOperator = computed(() => {
  return ['in', 'nin'].includes(props.condition.comparator)
})

// 处理字段变更
const handleColumnChange = () => {
  // 重置操作符为第一个可用选项
  if (availableComparators.value.length > 0) {
    props.condition.comparator = availableComparators.value[0].value
  }
  
  // 重置值
  if (isRangeOperator.value) {
    props.condition.ftv = ['', '']
  } else if (isInOperator.value) {
    props.condition.ftv = []
  } else {
    props.condition.ftv = ''
  }
  
  emit('update:condition', { ...props.condition })
}

// 处理操作符变更
const handleComparatorChange = () => {
  // 根据操作符类型重置值
  if (isSpecialOperator.value) {
    props.condition.ftv = ''
  } else if (isRangeOperator.value) {
    props.condition.ftv = ['', '']
  } else if (isInOperator.value) {
    props.condition.ftv = []
  } else {
    props.condition.ftv = ''
  }
  
  emit('update:condition', { ...props.condition })
}

// 处理包含操作符的值添加
const handleInValueAdd = () => {
  // 如果是数字字段，确保数组中的值都是数字类型
  if (isNumberField.value && Array.isArray(props.condition.ftv)) {
    props.condition.ftv = props.condition.ftv.map(item => {
      if (typeof item === 'string') {
        const numValue = parseFloat(item)
        return isNaN(numValue) ? item : numValue
      }
      return item
    })
  }
  // 如果是日期字段，确保数组中的值都是有效的日期格式
  if (isDateField.value && Array.isArray(props.condition.ftv)) {
    props.condition.ftv = props.condition.ftv.map(item => {
      if (typeof item === 'string') {
        // 验证日期格式 YYYY-MM-DD HH:mm:ss
        const dateRegex = /^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}$/
        if (dateRegex.test(item)) {
          return item
        } else {
          // 尝试解析其他日期格式
          const date = new Date(item)
          if (!isNaN(date.getTime())) {
            // 使用本地时间格式化，避免时区问题
            const year = date.getFullYear()
            const month = String(date.getMonth() + 1).padStart(2, '0')
            const day = String(date.getDate()).padStart(2, '0')
            const hours = String(date.getHours()).padStart(2, '0')
            const minutes = String(date.getMinutes()).padStart(2, '0')
            const seconds = String(date.getSeconds()).padStart(2, '0')
            return `${year}-${month}-${day} ${hours}:${minutes}:${seconds}`
          }
        }
      }
      return item
    })
  }
  emit('update:condition', { ...props.condition })
}

// 处理包含操作符的Enter键
const handleInEnter = () => {
  emit('update:condition', { ...props.condition })
}

// 处理数字类型包含操作符的Enter键
const handleInNumberEnter = () => {
  // 确保数组中的值都是数字类型
  if (Array.isArray(props.condition.ftv)) {
    props.condition.ftv = props.condition.ftv.map(item => {
      if (typeof item === 'string') {
        const numValue = parseFloat(item)
        return isNaN(numValue) ? item : numValue
      }
      return item
    })
  }
  emit('update:condition', { ...props.condition })
}

// 处理日期类型包含操作符的Enter键
const handleInDateEnter = () => {
  // 确保数组中的值都是有效的日期格式
  if (Array.isArray(props.condition.ftv)) {
    props.condition.ftv = props.condition.ftv.map(item => {
      if (typeof item === 'string') {
        // 验证日期格式 YYYY-MM-DD HH:mm:ss
        const dateRegex = /^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}$/
        if (dateRegex.test(item)) {
          return item
        } else {
          // 尝试解析其他日期格式
          const date = new Date(item)
          if (!isNaN(date.getTime())) {
            // 使用本地时间格式化，避免时区问题
            const year = date.getFullYear()
            const month = String(date.getMonth() + 1).padStart(2, '0')
            const day = String(date.getDate()).padStart(2, '0')
            const hours = String(date.getHours()).padStart(2, '0')
            const minutes = String(date.getMinutes()).padStart(2, '0')
            const seconds = String(date.getSeconds()).padStart(2, '0')
            return `${year}-${month}-${day} ${hours}:${minutes}:${seconds}`
          }
        }
      }
      return item
    })
  }
  emit('update:condition', { ...props.condition })
}

// 监听条件变化
const watchCondition = () => {
  emit('update:condition', { ...props.condition })
}
</script>

<style scoped>
.filter-condition {
  width: 100%;
}

.condition-content {
  width: 100%;
}

.condition-select,
.condition-input {
  width: 100%;
}

.range-input {
  display: flex;
  align-items: center;
  gap: 8px;
}

.range-input-item {
  flex: 1;
}

.range-separator {
  color: #909399;
  font-size: 12px;
}
</style> 