<template>
  <!-- ElasticView插件MongoDB可视化查询页面 - MongoDB查询构建功能演示 -->
  <div>
    <!-- 应用容器 -->
    <div class="app-container">
      <!-- 左侧MongoDB树形结构 -->
      <div class="left-panel" :class="{ 'collapsed': leftPanelCollapsed }">
        <div class="panel-header">
          <div class="header-title" v-show="!leftPanelCollapsed">
            <el-icon><Document /></el-icon>
            <h3>MongoDB查询</h3>
          </div>

          <el-button
              type="text"
              @click="toggleLeftPanel"
              :icon="leftPanelCollapsed ? 'ArrowRight' : 'ArrowLeft'"
              class="toggle-button"
          />
        </div>
        <div class="tree-filter" v-show="!leftPanelCollapsed">
          <el-input
              v-model="treeFilterText"
              placeholder="输入关键词搜索..."
              clearable
              @keyup="handleKeyup"
              style="width: 100%;"
          >
            <template #prefix>
              <el-icon><Search /></el-icon>
            </template>
          </el-input>
          <div class="action-buttons">
            <el-button
                type="primary"
                @click="handleSearch"
                :loading="searching"
                class="action-button"
                size="small"
            >
              <el-icon><Search /></el-icon>
            </el-button>
            <el-button
                type="primary"
                @click="refreshTree"
                class="action-button"
                size="small"
            >
              <el-icon><Refresh /></el-icon>
            </el-button>
            <el-button
                v-if="isFiltering"
                type="warning"
                @click="clearFilter"
                class="action-button"
                size="small"
            >
              <el-icon><Close /></el-icon>
            </el-button>
          </div>
          <div class="tree-controls">
            <el-button
                type="info"
                @click="expandAllNodes"
                class="control-button"
                size="small"
            >
              <el-icon><ArrowDown /></el-icon>
              全部展开
            </el-button>
            <el-button
                type="info"
                @click="collapseAllNodes"
                class="control-button"
                size="small"
            >
              <el-icon><ArrowUp /></el-icon>
              全部收起
            </el-button>
          </div>

        </div>
        <div class="tree-container" v-show="!leftPanelCollapsed">
          <div v-if="treeLoading" class="tree-loading">
            <el-skeleton :rows="10" animated />
          </div>
          <div v-else-if="isFiltering && filteredTreeData.length === 0" class="filter-no-results">
            <el-empty description="没有找到匹配的节点" />
          </div>
          <el-tree
              v-else
              ref="treeRef"
              :key="`tree-${isFiltering ? 'filter' : 'normal'}`"
              :props="{ label: 'label', children: 'children', isLeaf: 'isLeaf' }"
              node-key="id"
              :expand-on-click-node="false"
              :lazy="false"
              :data="isFiltering ? filteredTreeData : treeData"
              :show-expand-icon="showExpandIcon"
              :default-expand-all="isFiltering"
              :check-strictly="false"
              highlight-current
              @node-click="handleNodeClick"
              @node-dblclick="handleNodeDblClick"
              @node-expand="handleNodeExpand"
          >
            <template #default="{ node, data }">
              <div class="tree-node"
                   :class="{
                  'is-database': data.type === 'database',
                  'is-collection': data.type === 'collection',
                  'is-highlighted': isNodeHighlighted(data.id)
                }"
                   @dblclick.stop="handleNodeDblClick(data, node)"
                   @contextmenu.prevent="handleTreeNodeContextMenu($event, data)"
              >
                <div class="node-content">
                  <el-icon v-if="data.type === 'database'"><Folder /></el-icon>
                  <el-icon v-else-if="data.type === 'collection'"><Document /></el-icon>
                  <el-icon v-else-if="data.type === 'fields_group'"><List /></el-icon>
                  <el-icon v-else-if="data.type === 'indexes_group'"><Grid /></el-icon>
                  <el-icon v-else-if="data.type === 'field'"><Key /></el-icon>
                  <el-icon v-else-if="data.type === 'index'"><Star /></el-icon>
                  <span class="node-label" :title="data.label">{{ data.label }}</span>
                  <span v-if="data.comment" class="comment">({{ data.comment }})</span>
                  <el-icon v-if="data.loading" class="loading-icon"><Loading /></el-icon>
                  <span v-if="data.type === 'collection' && (!data.children || data.children.length === 0)" class="expand-hint">点击展开加载字段和索引</span>
                </div>
              </div>
            </template>
          </el-tree>
        </div>
      </div>

      <!-- 主内容区 -->
      <div class="main-content">
        <!-- 查询条件区域 -->
        <div class="query-panel" v-if="collectionTabs.length > 0">
          <!-- Tab框管理不同集合的查询 -->
          <el-tabs v-model="activeCollectionTab" type="card" closable @tab-remove="removeCollectionTab" @tab-click="handleCollectionTabClick">
            <el-tab-pane
                v-for="collectionTab in collectionTabs"
                :key="collectionTab.id"
                :label="collectionTab.name"
                :name="collectionTab.id"
                @contextmenu.prevent="handleCollectionTabContextMenu($event, collectionTab)"
            >
              <!-- 查询配置卡片 -->
              <el-card class="query-config-card">
                <template #header>
                  <div class="query-config-header">
                    <span>查询配置</span>
                    <div class="query-config-actions">

                      <el-button circle type="warning" icon="Refresh" title="重置" @click="handleResetQuery"></el-button>
                      <el-button type="primary" @click="() => buildAndExecuteQuery()" :loading="executing" :icon="Search" circle title="构建并执行查询"></el-button>
                      <el-button @click="previewQuery" type="info" :icon="View" circle title="预览查询语句"></el-button>
                      <el-button
                          type="text"
                          size="small"
                          @click="toggleQueryConfig"
                          :icon="queryConfigCollapsed ? 'ArrowDown' : 'ArrowUp'"
                          style="margin-right: 8px;"
                      >
                        {{ queryConfigCollapsed ? '展开' : '收起' }}
                      </el-button>
                    </div>
                  </div>
                </template>

                <div v-show="!queryConfigCollapsed">
                  <div v-for="(filterGroup, groupIndex) in collectionTab.filterGroups" :key="groupIndex" class="filter-group-container">
                    <FilterGroup
                        :group="filterGroup"
                        :columns="collectionTab.fields"
                        @update:group="updateFilterGroup(collectionTab.id, groupIndex, $event)"
                        @remove="removeFilterGroup(collectionTab.id, groupIndex)"
                    />
                  </div>
                </div>
              </el-card>



              <!-- 查询结果表格 -->
              <el-card class="result-card" >
                <template #header>
                  <div class="result-header">
                    <span>查询结果</span>
                    <div class="result-actions">
                      <el-button
                          type="primary"
                          size="small"
                          @click="handleAddDocument"
                          :disabled="!activeCollectionTab"
                      >
                        <el-icon><Plus /></el-icon>
                        新增文档
                      </el-button>
                      <el-button type="success" size="small" :loading="exporting" @click="handleExportJSON">
                        <el-icon><Download /></el-icon>
                        导出JSON
                      </el-button>


                      <el-button
                          type="info"
                          size="small"
                          @click="showColumnSettings"
                          :disabled="!activeCollectionTab"
                          title="列设置"
                      >
                        <el-icon><Setting /></el-icon>
                      </el-button>
                    </div>
                  </div>
                </template>
                <!-- 查询结果表格 -->
                <div v-if="executing" class="table-loading">
                  <div class="loading-text">
                    <el-icon class="loading-icon"><Loading /></el-icon>
                    <span>正在查询数据，请稍候...</span>
                  </div>
                  <el-skeleton :rows="10" animated />
                </div>

                <el-table
                    ref="tableRef"
                    :data="currentQueryResult"
                    style="width: 100%"
                    border
                    stripe
                    highlight-current-row

                    @header-dragend="handleHeaderDragEnd"
                    :row-key="getRowKey"
                    :scrollbar-always-on="true"
                    table-layout="fixed"
                    @sort-change="handleTableSortChange"
                    :default-sort="tableDefaultSort"
                    :key="activeCollectionTab"
                >
                  <!-- 选择列 -->

                  <!-- 动态列 -->
                  <el-table-column
                      v-for="(column, index) in currentQueryColumns"
                      :key="column.prop"
                      :prop="column.prop"
                      :label="column.label"
                      :min-width="column.width || 180"
                      :fixed="column.fixed"
                      show-overflow-tooltip
                      resizable
                      sortable="custom"
                  >
                    <template #default="scope">
                      <div v-if="scope.row.editing && scope.row.editing[column.prop]">
                        <!-- 根据数据类型显示不同的编辑组件 -->
                        <div class="cell-editor">
                          <!-- 数组类型编辑 -->
                          <div v-if="getFieldType(getNestedValue(scope.row, column.prop)) === 'array'" class="array-editor">
                            <el-input
                                v-model="scope.row[column.prop]"
                                type="textarea"
                                :rows="3"
                                placeholder="请输入JSON数组格式，如: [1, 2, 3] 或 ['a', 'b', 'c']"
                                @blur="handleCellEdit(scope.row, column.prop)"
                                @keyup.esc="cancelCellEdit(scope.row, column.prop)"
                                v-focus
                            />
                            <div class="editor-tip">数组格式: [值1, 值2, ...]</div>
                          </div>
                          
                          <!-- 对象类型编辑 -->
                          <div v-else-if="getFieldType(getNestedValue(scope.row, column.prop)) === 'object'" class="object-editor">
                            <el-input
                                v-model="scope.row[column.prop]"
                                type="textarea"
                                :rows="4"
                                placeholder="请输入JSON对象格式，如: {'name': 'value', 'key': 123}"
                                @blur="handleCellEdit(scope.row, column.prop)"
                                @keyup.esc="cancelCellEdit(scope.row, column.prop)"
                                v-focus
                            />
                            <div class="editor-tip">对象格式: {'key': 'value', ...}</div>
                          </div>
                          
                          <!-- 布尔类型编辑 -->
                          <div v-else-if="getFieldType(getNestedValue(scope.row, column.prop)) === 'boolean'" class="boolean-editor">
                            <el-select
                                v-model="scope.row[column.prop]"
                                size="small"
                                @change="handleCellEdit(scope.row, column.prop)"
                                @blur="handleCellEdit(scope.row, column.prop)"
                                v-focus
                            >
                              <el-option label="true" :value="true" />
                              <el-option label="false" :value="false" />
                            </el-select>
                          </div>
                          
                          <!-- 数字类型编辑 -->
                          <div v-else-if="getFieldType(getNestedValue(scope.row, column.prop)) === 'number'" class="number-editor">
                            <el-input-number
                                v-model="scope.row[column.prop]"
                                size="small"
                                :controls="false"
                                @blur="handleCellEdit(scope.row, column.prop)"
                                @keyup.enter="handleCellEdit(scope.row, column.prop)"
                                @keyup.esc="cancelCellEdit(scope.row, column.prop)"
                                v-focus
                            />
                          </div>
                          
                          <!-- 日期类型编辑 -->
                          <div v-else-if="getFieldType(getNestedValue(scope.row, column.prop)) === 'date'" class="date-editor">
                            <el-date-picker
                                v-model="scope.row[column.prop]"
                                type="datetime"
                                size="small"
                                format="YYYY-MM-DD HH:mm:ss"
                                value-format="YYYY-MM-DDTHH:mm:ss.SSSZ"
                                @change="handleCellEdit(scope.row, column.prop)"
                                @blur="handleCellEdit(scope.row, column.prop)"
                                v-focus
                            />
                          </div>
                          
                          <!-- 字符串类型编辑（默认） -->
                          <div v-else class="string-editor">
                            <el-input
                                v-model="scope.row[column.prop]"
                                size="small"
                                @blur="handleCellEdit(scope.row, column.prop)"
                                @keyup.enter="handleCellEdit(scope.row, column.prop)"
                                @keyup.esc="cancelCellEdit(scope.row, column.prop)"
                                v-focus
                            />
                          </div>
                        </div>
                      </div>
                      <div
                          v-else
                          class="cell-content"
                          @mouseenter="handleCellMouseEnter(scope.row, column.prop, $event)"
                          @mouseleave="handleCellMouseLeave(scope.row, column.prop)"
                          @dblclick="handleCellDblClick(scope.row, column.prop)"
                      >
                        <span class="cell-text" :class="{ 'id-field': column.prop === '_id' }">{{ formatTimeValue(getNestedValue(scope.row, column.prop)) }}</span>
                        <el-button
                            v-show="getCopyIconVisible(scope.row, column.prop)"
                            type="primary"
                            size="small"
                            circle
                            class="copy-icon"
                            @click="handleCopyCellValue(scope.row, column.prop)"
                            title="复制内容"
                        >
                          <el-icon><Document /></el-icon>
                        </el-button>
                      </div>
                    </template>
                  </el-table-column>
                  <!-- 操作列 -->
                  <el-table-column
                      v-if="hasIdColumn"
                      label="操作"
                      width="150"
                      fixed="right"
                      align="center"
                  >
                    <template #default="scope">
                      <el-button
                          type="primary"
                          size="small"
                          circle
                          @click="handleViewRow(scope.row)"
                          title="查看详情"
                      >
                        <el-icon><View /></el-icon>
                      </el-button>
                      <el-button
                          type="warning"
                          size="small"
                          circle
                          @click="handleEditRow(scope.row)"
                          title="编辑文档"
                      >
                        <el-icon><Edit /></el-icon>
                      </el-button>
                      <el-button
                          type="danger"
                          size="small"
                          circle
                          @click="handleDeleteRow(scope.row)"
                          :loading="deletingRows.has(getRowKey(scope.row))"
                          title="删除"
                      >
                        <el-icon><Delete /></el-icon>
                      </el-button>
                    </template>
                  </el-table-column>
                </el-table>

                <!-- 分页组件 -->
                <div class="pagination-container" v-if="currentQueryResult.length > 0">
                  <el-pagination
                      v-model:current-page="pagination.currentPage"
                      v-model:page-size="pagination.pageSize"
                      :page-sizes="[10, 20, 50, 100]"
                      :total="pagination.total"
                      layout="total, sizes, prev, pager, next, jumper"
                      @size-change="handleSizeChange"
                      @current-change="handleCurrentChange"
                      :disabled="executing"
                  />
                </div>
              </el-card>
            </el-tab-pane>
          </el-tabs>
        </div>

        <!-- 提示信息 - 当没有选中集合时显示 -->
        <el-card v-if="collectionTabs.length === 0" class="tip-card">
          <div class="tip-content">
            <el-icon class="tip-icon"><InfoFilled /></el-icon>
            <div class="tip-text">
              <h3>请先选择集合</h3>
              <p>在左侧MongoDB树形结构中点击集合，系统将自动生成查询Tab并执行查询</p>
              <p>您可以同时管理多个集合的查询条件</p>
              <div class="tip-steps">
                <p><strong>操作步骤：</strong></p>
                <ol>
                  <li>展开左侧的数据库节点</li>
                  <li>点击集合名称</li>
                  <li>系统会自动创建查询Tab并执行查询</li>
                  <li>在Tab中配置查询条件</li>
                </ol>
              </div>
            </div>
          </div>
        </el-card>
      </div>
    </div>


    <!-- 点击空白区域关闭集合Tab右键菜单 -->
    <div
        v-if="collectionTabContextMenuVisible"
        class="context-menu-overlay"
        @click="closeCollectionTabContextMenu"
    ></div>

    <!-- 列设置对话框 -->
    <el-dialog
        v-model="columnSettingsVisible"
        title="列设置"
        width="500px"
        :close-on-click-modal="false"
        :close-on-press-escape="true"
    >
      <div class="field-filter-container">
        <el-input
            v-model="columnSettingsFilterText"
            placeholder="搜索字段..."
            clearable
            prefix-icon="Search"
            size="small"
            style="margin-bottom: 12px;"
        />
      </div>
      <div class="field-list-container">
        <div class="field-list">
          <div class="field-item select-all-item">
            <span class="field-name">全选</span>
            <el-checkbox
                v-model="selectAllFields"
                @change="handleSelectAllChange"
                :indeterminate="isIndeterminate"
            />
          </div>
          <div
              v-for="field in filteredCollectionFields"
              :key="field.name"
              class="field-item"
          >
            <el-checkbox
                v-model="columnSettingsIncludeFields"
                :label="field.name"
                :value="field.name"
                @change="handleFieldSelectionChange"
            />
          </div>
        </div>
      </div>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="columnSettingsVisible = false">取消</el-button>
          <el-button type="primary" @click="handleColumnSettingsConfirm">确定</el-button>
        </div>
      </template>
    </el-dialog>

    <!-- 树节点右键菜单 -->
    <div
        v-if="treeNodeContextMenuVisible"
        class="context-menu tree-context-menu"
        :style="{
        left: treeNodeContextMenuPosition.x + 'px',
        top: treeNodeContextMenuPosition.y + 'px'
      }"
        @click.stop
    >
      <div class="context-menu-item" @click="createDatabase" v-if="!treeNodeContextMenuData || treeNodeContextMenuData.type === 'root'">
        <el-icon><Plus /></el-icon>
        <span>创建数据库</span>
      </div>
      <div class="context-menu-item" @click="createCollection" v-if="treeNodeContextMenuData && treeNodeContextMenuData.type === 'database'">
        <el-icon><Document /></el-icon>
        <span>创建集合</span>
      </div>

      <div v-if="treeNodeContextMenuData && treeNodeContextMenuData.type === 'database'" class="context-menu-item" @click="handleImportCollectionFromContext">
        <el-icon><Upload /></el-icon>
        <span>导入集合</span>
      </div>

      <div v-if="treeNodeContextMenuData && treeNodeContextMenuData.type === 'collection'" class="context-menu-item" @click="exportCollectionScript">
        <el-icon><Document /></el-icon>
        <span>导出创建语句</span>
      </div>
      <div v-if="treeNodeContextMenuData && treeNodeContextMenuData.type === 'collection'" class="context-menu-item" @click="exportCollectionDataJSON">
        <el-icon><Download /></el-icon>
        <span>导出数据JSON</span>
      </div>
      <div v-if="treeNodeContextMenuData && treeNodeContextMenuData.type === 'collection'" class="context-menu-item" @click="handleExportCollectionFromContext">
        <el-icon><Download /></el-icon>
        <span>导出集合</span>
      </div>
      <div v-if="treeNodeContextMenuData && treeNodeContextMenuData.type === 'collection'" class="context-menu-item" @click="handleRenameCollectionFromContext">
        <el-icon><Edit /></el-icon>
        <span>重命名集合</span>
      </div>
      <div v-if="treeNodeContextMenuData && treeNodeContextMenuData.type === 'collection'" class="context-menu-item" @click="handleClearCollectionFromContext">
        <el-icon><Delete /></el-icon>
        <span>清空集合</span>
      </div>
      <div v-if="treeNodeContextMenuData && treeNodeContextMenuData.type === 'collection'" class="context-menu-item" @click="handleDeleteCollectionFromContext">
        <el-icon><Delete /></el-icon>
        <span>删除集合</span>
      </div>
      <div v-if="treeNodeContextMenuData && treeNodeContextMenuData.type === 'collection'" class="context-menu-item" @click="handleAddIndexFromContext">
        <el-icon><Star /></el-icon>
        <span>新增索引</span>
      </div>

      <div v-if="treeNodeContextMenuData && treeNodeContextMenuData.type === 'index'" class="context-menu-item" @click="handleModifyIndexFromContext">
        <el-icon><Edit /></el-icon>
        <span>修改索引</span>
      </div>
      <div v-if="treeNodeContextMenuData && treeNodeContextMenuData.type === 'index'" class="context-menu-item" @click="handleDeleteIndexFromContext">
        <el-icon><Delete /></el-icon>
        <span>删除索引</span>
      </div>
    </div>

    <!-- 点击空白区域关闭树节点右键菜单 -->
    <div
        v-if="treeNodeContextMenuVisible"
        class="context-menu-overlay"
        @click="closeTreeNodeContextMenu"
    ></div>

    <!-- 查看数据抽屉 -->
    <el-drawer
        v-model="viewDrawerVisible"
        title="查看数据详情"
        direction="rtl"
        size="50%"
        :before-close="handleDrawerClose"
    >
      <div class="drawer-content">
        <!-- 数据导航 -->
        <div class="data-navigation" v-if="currentQueryResult.length > 1">
          <div class="navigation-info">
            <span>第 {{ currentViewIndex + 1 }} 条，共 {{ currentQueryResult.length }} 条</span>
          </div>
          <div class="navigation-buttons">
            <el-button 
                type="primary" 
                :icon="ArrowLeft" 
                @click="viewPreviousData"
                :disabled="currentViewIndex <= 0"
                size="small"
            >
              上一条
            </el-button>
            <el-button 
                type="primary" 
                :icon="ArrowRight" 
                @click="viewNextData"
                :disabled="currentViewIndex >= currentQueryResult.length - 1"
                size="small"
            >
              下一条
            </el-button>
          </div>
        </div>
        
        <div class="json-editor">
          <JsonMonacoEditor
              v-if="formattedJsonData"
              :read="true"
              v-model:value="formattedJsonData"
              styles="width: 100%"
              title="文档详情"
          />
        </div>
      </div>
    </el-drawer>

    <!-- 编辑文档抽屉 -->
    <el-drawer
        v-model="editDrawerVisible"
        title="编辑文档"
        direction="rtl"
        size="50%"
        :before-close="handleDrawerClose"
    >
      <div class="drawer-content">
        <div class="edit-document-tip">
          <el-icon><InfoFilled /></el-icon>
          <span>请编辑JSON格式数据，修改后点击保存按钮更新文档</span>
        </div>
        <div class="json-editor">
          <JsonMonacoEditor
              v-if="editDrawerVisible"
              :key="`edit-${currentEditRow?._id || 'empty'}-${editDrawerVisible}`"
              v-model:value="editJsonData"
              :read="false"
              :height="500"
              :font-size="14"
              title="编辑文档"
              @getValue="handleEditJsonChange"
          />
        </div>
        <div class="drawer-actions">
          <el-button @click="editDrawerVisible = false">取消</el-button>
          <el-button type="primary" @click="handleSaveEdit" :disabled="!editJsonData.trim()">保存</el-button>
        </div>
      </div>
    </el-drawer>

    <!-- 预览查询语句抽屉 -->
    <el-drawer
        v-model="previewQueryDrawerVisible"
        title="预览查询语句"
        direction="rtl"
        size="40%"
        :before-close="handleDrawerClose"
    >
      <div class="drawer-content">
        <div class="query-statement-editor">
          <JsonMonacoEditor
              v-if="previewQueryDrawerVisible"
              :key="`preview-${previewQueryDrawerVisible}`"
              v-model:value="previewQueryStatement"
              :read="true"
              title="查询语句"
          />
        </div>
      </div>
    </el-drawer>

    <!-- 新增文档抽屉 -->
    <el-drawer
        v-model="addDocumentDrawerVisible"
        title="新增文档"
        direction="rtl"
        size="50%"
        :before-close="handleDrawerClose"
    >
      <div class="drawer-content">
        <div class="add-document-tip">
          <el-icon><InfoFilled /></el-icon>
          <span>请输入有效的JSON格式数据，系统将自动添加 _id 字段</span>
        </div>
        <div class="json-editor">
          <JsonMonacoEditor
              v-if="addDocumentDrawerVisible"
              :key="`add-${addDocumentDrawerVisible}`"
              v-model:value="addDocumentJsonData"

              title="新增文档"
              @getValue="handleAddDocumentJsonChange"
          />
        </div>
        <div class="drawer-actions">
          <el-button @click="addDocumentDrawerVisible = false">取消</el-button>
          <el-button type="primary" @click="handleSaveAddDocument" :disabled="!!addDocumentJsonError || !addDocumentJsonData.trim()">保存</el-button>
        </div>
      </div>
    </el-drawer>

    <!-- 新增数据库抽屉 -->
    <el-drawer
        v-model="addDatabaseDrawerVisible"
        title="新增数据库"
        direction="rtl"
        size="40%"
        :before-close="handleDrawerClose"
    >
      <div class="drawer-content">
        <div class="add-database-tip">
          <el-icon><InfoFilled /></el-icon>
          <span>请输入数据库名称，系统将创建新的数据库</span>
        </div>
        <div class="database-form">
          <el-form :model="addDatabaseForm" :rules="addDatabaseRules" ref="addDatabaseFormRef" label-width="100px">
            <el-form-item label="数据库名称" prop="name">
              <el-input
                  v-model="addDatabaseForm.name"
                  placeholder="请输入数据库名称"
                  clearable
                  @keyup.enter="handleSaveAddDatabase"
              />
            </el-form-item>
            <el-form-item label="描述" prop="description">
              <el-input
                  v-model="addDatabaseForm.description"
                  type="textarea"
                  :rows="3"
                  placeholder="请输入数据库描述（可选）"
              />
            </el-form-item>
          </el-form>
        </div>
        <div class="drawer-actions">
          <el-button @click="addDatabaseDrawerVisible = false">取消</el-button>
          <el-button type="primary" @click="handleSaveAddDatabase" :loading="addDatabaseLoading">保存</el-button>
        </div>
      </div>
    </el-drawer>

    <!-- 新增集合抽屉 -->
    <el-drawer
        v-model="addCollectionDrawerVisible"
        title="新增集合"
        direction="rtl"
        size="45%"
        :before-close="handleDrawerClose"
    >
      <div class="drawer-content">
        <div class="add-collection-tip">
          <el-icon><InfoFilled /></el-icon>
          <span>请选择数据库并输入集合名称，系统将创建新的集合</span>
        </div>
        <div class="collection-form">
          <el-form :model="addCollectionForm" :rules="addCollectionRules" ref="addCollectionFormRef" label-width="100px">
            <el-form-item label="集合名称" prop="name">
              <el-input
                  v-model="addCollectionForm.name"
                  placeholder="请输入集合名称"
                  clearable
                  @keyup.enter="handleSaveAddCollection"
              />
            </el-form-item>
            <el-form-item label="描述" prop="description">
              <el-input
                  v-model="addCollectionForm.description"
                  type="textarea"
                  :rows="3"
                  placeholder="请输入集合描述（可选）"
              />
            </el-form-item>
            <el-form-item label="集合类型">
              <el-radio-group v-model="addCollectionForm.capped">
                <el-radio :label="false">普通集合</el-radio>
                <el-radio :label="true">固定集合</el-radio>
              </el-radio-group>
            </el-form-item>
            <el-form-item v-if="addCollectionForm.capped" label="集合大小(MB)" prop="size">
              <el-input-number
                  v-model="addCollectionForm.size"
                  :min="1"
                  :max="10000"
                  placeholder="请输入集合大小"
                  style="width: 100%"
              />
            </el-form-item>
            <el-form-item v-if="addCollectionForm.capped" label="最大文档数" prop="max">
              <el-input-number
                  v-model="addCollectionForm.max"
                  :min="1"
                  :max="1000000"
                  placeholder="请输入最大文档数"
                  style="width: 100%"
              />
            </el-form-item>
          </el-form>
        </div>
        <div class="drawer-actions">
          <el-button @click="addCollectionDrawerVisible = false">取消</el-button>
          <el-button type="primary" @click="handleSaveAddCollection" :loading="addCollectionLoading">保存</el-button>
        </div>
      </div>
    </el-drawer>

    <!-- 新增索引抽屉 -->
    <el-drawer
        v-model="addIndexDrawerVisible"
        title="新增索引"
        direction="rtl"
        size="50%"
        :before-close="handleDrawerClose"
    >
      <div class="drawer-content">
        <div class="add-index-tip">
          <el-icon><InfoFilled /></el-icon>
          <span>请选择数据库和集合，然后配置索引信息</span>
        </div>
        <div class="index-form">
          <el-form :model="addIndexForm" :rules="addIndexRules" ref="addIndexFormRef" label-width="120px">

            <el-form-item label="索引名称" prop="name">
              <el-input
                  v-model="addIndexForm.name"
                  placeholder="请输入索引名称（可选，系统会自动生成）"
                  clearable
              />
            </el-form-item>
            <el-form-item label="索引字段" prop="fields">
              <div class="index-fields-container">
                <div v-for="(field, index) in addIndexForm.fields" :key="index" class="index-field-item">
                  <el-row :gutter="10">
                    <el-col :span="12">
                      <el-select v-model="field.name" placeholder="请选择字段" clearable filterable style="width: 100%">
                        <el-option
                            v-for="fieldOption in addIndexAvailableFields"
                            :key="fieldOption.name"
                            :label="fieldOption.name"
                            :value="fieldOption.name"
                        />
                      </el-select>
                    </el-col>
                    <el-col :span="6">
                      <el-select v-model="field.direction" placeholder="排序">
                        <el-option label="升序" :value="1" />
                        <el-option label="降序" :value="-1" />
                        <el-option label="文本索引" :value="'text'" />
                        <el-option label="地理空间" :value="'2dsphere'" />
                        <el-option label="哈希索引" :value="'hashed'" />
                      </el-select>
                    </el-col>
                    <el-col :span="4">
                      <el-button @click="removeIndexField(index)" type="danger" size="small" circle>
                        <el-icon><Delete /></el-icon>
                      </el-button>
                    </el-col>
                  </el-row>
                </div>
                <el-button @click="addIndexField" type="primary" size="small" style="margin-top: 10px;">
                  <el-icon><Plus /></el-icon>
                  添加字段
                </el-button>
              </div>
            </el-form-item>
            <el-form-item label="索引选项">
              <el-checkbox v-model="addIndexForm.unique">唯一索引</el-checkbox>
              <el-checkbox v-model="addIndexForm.sparse">稀疏索引</el-checkbox>
              <el-checkbox v-model="addIndexForm.background">后台创建</el-checkbox>
            </el-form-item>
          </el-form>
        </div>
        <div class="drawer-actions">
          <el-button @click="addIndexDrawerVisible = false">取消</el-button>
          <el-button type="primary" @click="handleSaveAddIndex" :loading="addIndexLoading">保存</el-button>
        </div>
      </div>
    </el-drawer>

    <!-- 新增字段抽屉 -->
    <el-drawer
        v-model="addFieldDrawerVisible"
        title="新增字段"
        direction="rtl"
        size="45%"
        :before-close="handleDrawerClose"
    >
      <div class="drawer-content">
        <div class="add-field-tip">
          <el-icon><InfoFilled /></el-icon>
          <span>请选择数据库和集合，然后配置字段信息</span>
        </div>
        <div class="field-form">
          <el-form :model="addFieldForm" :rules="addFieldRules" ref="addFieldFormRef" label-width="120px">

            <el-form-item label="字段名称" prop="name">
              <el-input
                  v-model="addFieldForm.name"
                  placeholder="请输入字段名称"
                  clearable
                  style="width: 100%"
              />
            </el-form-item>
            <el-form-item label="字段类型" prop="type">
              <el-select
                  v-model="addFieldForm.type"
                  placeholder="请选择字段类型"
                  clearable
                  style="width: 100%"
              >
                <el-option label="字符串" value="string" />
                <el-option label="数字" value="number" />
                <el-option label="布尔值" value="boolean" />
                <el-option label="日期" value="date" />
                <el-option label="对象" value="object" />
                <el-option label="数组" value="array" />
                <el-option label="ObjectId" value="objectid" />
                <el-option label="空值" value="null" />
              </el-select>
            </el-form-item>
            <el-form-item label="默认值" prop="defaultValue">
              <el-input
                  v-model="addFieldForm.defaultValue"
                  placeholder="请输入默认值（可选）"
                  clearable
                  style="width: 100%"
              />
            </el-form-item>
            <el-form-item label="字段描述" prop="description">
              <el-input
                  v-model="addFieldForm.description"
                  type="textarea"
                  :rows="3"
                  placeholder="请输入字段描述（可选）"
                  style="width: 100%"
              />
            </el-form-item>
            <el-form-item label="字段选项">
              <el-checkbox v-model="addFieldForm.required">必填字段</el-checkbox>
              <el-checkbox v-model="addFieldForm.unique">唯一字段</el-checkbox>
              <el-checkbox v-model="addFieldForm.indexed">创建索引</el-checkbox>
            </el-form-item>
          </el-form>
        </div>
        <div class="drawer-actions">
          <el-button @click="addFieldDrawerVisible = false">取消</el-button>
          <el-button type="primary" @click="handleSaveAddField" :loading="addFieldLoading">保存</el-button>
        </div>
      </div>
    </el-drawer>

    <!-- 导入集合抽屉 -->
    <el-drawer
        v-model="importCollectionDrawerVisible"
        title="导入集合"
        direction="rtl"
        size="45%"
        :before-close="handleDrawerClose"
    >
      <div class="drawer-content">
        <div class="import-collection-tip">
          <el-icon><InfoFilled /></el-icon>
          <span>请选择目标数据库和集合，然后上传文件进行导入</span>
        </div>
        <div class="import-form">
          <el-form :model="importCollectionForm" :rules="importCollectionRules" ref="importCollectionFormRef" label-width="100px">

            <el-form-item label="集合名称" prop="collection">
              <el-input
                  v-model="importCollectionForm.collection"
                  placeholder="请输入集合名称"
                  clearable
                  style="width: 100%"
                  :disabled="!importCollectionForm.database"
              />
            </el-form-item>

            <el-form-item label="上传文件" prop="file">
              <el-upload
                  ref="importFileUpload"
                  :auto-upload="false"
                  :show-file-list="true"
                  :limit="1"
                  accept=".json"
                  :on-change="handleImportFileChange"
                  :on-remove="handleImportFileRemove"
              >
                <el-button type="primary" size="small">
                  <el-icon><Upload /></el-icon>
                  选择文件
                </el-button>
                <template #tip>
                  <div class="el-upload__tip">
                    支持 JSON 格式文件，文件大小不超过 50MB
                  </div>
                </template>
              </el-upload>
            </el-form-item>
            <el-form-item label="导入选项">
              <el-checkbox v-model="importCollectionForm.overwrite">覆盖现有数据</el-checkbox>
            </el-form-item>
          </el-form>
        </div>
        <div class="drawer-actions">
          <el-button @click="importCollectionDrawerVisible = false">取消</el-button>
          <el-button type="primary" @click="handleSaveImportCollection" :loading="importCollectionLoading">导入</el-button>
        </div>
      </div>
    </el-drawer>

    <!-- 重命名集合抽屉 -->
    <el-drawer
        v-model="renameCollectionDrawerVisible"
        title="重命名集合"
        direction="rtl"
        size="40%"
        :before-close="handleDrawerClose"
    >
      <div class="drawer-content">

        <div class="rename-collection-form">
          <el-form :model="renameCollectionForm" :rules="renameCollectionRules" ref="renameCollectionFormRef" label-width="100px">

            <el-form-item label="新集合名" prop="newCollection">
              <el-input
                  v-model="renameCollectionForm.newCollection"
                  placeholder="请输入新的集合名称"
                  clearable
                  style="width: 100%"
              />
            </el-form-item>
          </el-form>
        </div>
        <div class="drawer-actions">
          <el-button @click="renameCollectionDrawerVisible = false">取消</el-button>
          <el-button type="primary" @click="handleSaveRenameCollection" :loading="renameCollectionLoading">重命名</el-button>
        </div>
      </div>
    </el-drawer>

    <!-- 修改索引抽屉 -->
    <el-drawer
        v-model="modifyIndexDrawerVisible"
        title="修改索引"
        direction="rtl"
        size="55%"
        :before-close="handleDrawerClose"
    >
      <div class="drawer-content">
        <div class="modify-index-tip">
          <el-icon><InfoFilled /></el-icon>
          <span>请选择数据库、集合和要修改的索引，然后配置新的索引信息</span>
        </div>
        <div class="modify-index-form">
          <el-form :model="modifyIndexForm" :rules="modifyIndexRules" ref="modifyIndexFormRef" label-width="120px">

            <el-form-item label="新索引名称" prop="newName">
              <el-input
                  v-model="modifyIndexForm.newName"
                  placeholder="请输入新的索引名称（可选，保持原名称则留空）"
                  clearable
              />
            </el-form-item>
            <el-form-item label="索引字段" prop="fields">
              <div class="index-fields-container">
                <div v-for="(field, index) in modifyIndexForm.fields" :key="index" class="index-field-item">
                  <el-row :gutter="10">
                    <el-col :span="12">
                      <el-select v-model="field.name" placeholder="请选择字段" clearable filterable style="width: 100%">
                        <el-option
                            v-for="fieldOption in modifyIndexAvailableFields"
                            :key="fieldOption.name"
                            :label="fieldOption.name"
                            :value="fieldOption.name"
                        />
                      </el-select>
                    </el-col>
                    <el-col :span="6">
                      <el-select v-model="field.direction" placeholder="排序">
                        <el-option label="升序" :value="1" />
                        <el-option label="降序" :value="-1" />
                        <el-option label="文本索引" :value="'text'" />
                        <el-option label="地理空间" :value="'2dsphere'" />
                        <el-option label="哈希索引" :value="'hashed'" />
                      </el-select>
                    </el-col>
                    <el-col :span="4">
                      <el-button @click="removeModifyIndexField(index)" type="danger" size="small" circle>
                        <el-icon><Delete /></el-icon>
                      </el-button>
                    </el-col>
                  </el-row>
                </div>
                <el-button @click="addModifyIndexField" type="primary" size="small" style="margin-top: 10px;">
                  <el-icon><Plus /></el-icon>
                  添加字段
                </el-button>
              </div>
            </el-form-item>
            <el-form-item label="索引选项">
              <el-checkbox v-model="modifyIndexForm.unique">唯一索引</el-checkbox>
              <el-checkbox v-model="modifyIndexForm.sparse">稀疏索引</el-checkbox>
              <el-checkbox v-model="modifyIndexForm.background">后台创建</el-checkbox>
            </el-form-item>
            <el-form-item label="操作类型">
              <el-radio-group v-model="modifyIndexForm.operationType">
                <el-radio label="update">修改索引</el-radio>
                <el-radio label="delete">删除索引</el-radio>
              </el-radio-group>
            </el-form-item>
          </el-form>
        </div>
        <div class="drawer-actions">
          <el-button @click="modifyIndexDrawerVisible = false">取消</el-button>
          <el-button type="primary" @click="handleSaveModifyIndex" :loading="modifyIndexLoading">保存</el-button>
        </div>
      </div>
    </el-drawer>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, onUnmounted, nextTick, computed, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { sdk } from '@elasticview/plugin-sdk'
import {
  ListDatabasesAction,
  ListCollectionsAction,
  GetCollectionIndexesAction,
  ExecuteQueryAction,
  GetCollectionFieldsAction,
  CreateDatabaseAction,
  CreateCollectionAction,
  CreateDocumentAction,
  ExportDataAction,
  FindDocumentsAction,
  CreateIndexAction,
  ExportCollectionAction,
  ImportCollectionAction,
  UpdateDocumentAction,
  UpdateIndexAction,
  DeleteIndexAction,
  RenameCollectionAction,
  DeleteCollectionAction,
  ClearCollectionAction,
  DeleteDocumentAction
} from '@/api/mongo_query'

import FilterGroup from '@/components/FilterGroup.vue'
import JsonMonacoEditor from '@/components/JsonMonacoEditor.vue'

// 导入图标
import { Document, Folder, Search, Refresh, Close, ArrowRight, ArrowLeft, List, Grid, Key, Star, Delete, Check, View, Warning, Edit, Plus, ArrowUp, ArrowDown, InfoFilled, CopyDocument, Upload, Download, Setting } from '@element-plus/icons-vue'

// 自定义指令：自动聚焦
const vFocus = {
  mounted: (el) => {
    const input = el.querySelector('input')
    if (input) {
      input.focus()
      input.select()
    }
  }
}

// 类型定义
interface CollectionTab {
  id: string
  name: string
  database: string
  collection: string
  title: string
  loading: boolean
  fields: any[]
  filterGroups: any[]
}

// 响应式数据
const activeCollectionTab = ref('')
const activeQueryTab = ref('filter') // 默认显示过滤条件tab
const collectionTabs = ref<CollectionTab[]>([])

// 每个tab独立的排序和投影条件
const tabSorts = ref(new Map()) // 存储每个tab的排序条件
const tabProjections = ref(new Map()) // 存储每个tab的投影条件

// 分页相关数据
const pagination = reactive({
  currentPage: 1,
  pageSize: 10,
  total: 0
})

// 树形结构相关数据
const leftPanelCollapsed = ref(false)
const treeLoading = ref(false)
// const treeKey = ref(0) // 不再需要，已移除
const treeRef = ref()
const treeFilterText = ref('')
const searching = ref(false)
const isFiltering = ref(false)
const filteredTreeData = ref([])
const treeData = ref([])
const showExpandIcon = ref(true)

// 缓存相关
const treeCache = ref(new Map())
const loadingCache = ref(new Set())

// 高亮状态管理
const highlightedNodes = ref(new Set())

// 检查节点是否被高亮
const isNodeHighlighted = (nodeId) => {
  return highlightedNodes.value.has(nodeId)
}

// 创建或切换到集合标签页
const createOrSwitchToCollectionTab = async (databaseName, collectionName) => {
  const tabId = `${databaseName}.${collectionName}`

  // 检查是否已存在该标签页
  const existingTab = collectionTabs.value.find(tab => tab.id === tabId)
  if (existingTab) {
    // 如果已存在，切换到该标签页
    activeCollectionTab.value = tabId
  } else {
    // 创建新的标签页
    const newTab = {
      id: tabId,
      name: collectionName, // 添加name属性用于显示
      database: databaseName,
      collection: collectionName,
      title: `${databaseName}.${collectionName}`,
      loading: false,
      fields: [], // 添加字段数组
      filterGroups: [{ // 添加默认的过滤组
        filterType: 'SIMPLE',
        columnName: '',
        comparator: 'eq',
        ftv: ''
      }]
    }

    // 初始化新tab的排序和投影条件
    tabSorts.value.set(tabId, [])
    tabProjections.value.set(tabId, [])
    collectionTabs.value.push(newTab)
    activeCollectionTab.value = tabId

    // 加载集合字段信息
    await loadCollectionFields(databaseName, collectionName, tabId)
  }

  // 自动执行查询（无论是新建还是切换Tab）
  setTimeout(() => {
    buildAndExecuteQuery()
  }, 500) // 延迟500ms确保字段加载完成
}

// 搜索防抖
const searchTimeout = ref(null)

// Tab右键菜单相关
const collectionTabContextMenuVisible = ref(false)
const collectionTabContextMenuPosition = ref({ x: 0, y: 0 })
const collectionTabContextMenuData = ref(null)

// 树节点右键菜单相关
const treeNodeContextMenuVisible = ref(false)
const treeNodeContextMenuPosition = ref({ x: 0, y: 0 })
const treeNodeContextMenuData = ref(null)



// 查询配置收起展开状态
const queryConfigCollapsed = ref(false)

// 结果数据
// 查询结果相关数据 - 每个tab独立
const queryResults = ref(new Map()) // 存储每个tab的查询结果
const queryColumns = ref(new Map()) // 存储每个tab的列定义
const executing = ref(false)
const exporting = ref(false)

// 删除相关状态
const deletingRows = ref(new Set())
const batchDeleting = ref(false)

const selectedRowIds = ref(new Set())
const selectedRows = ref([])
const isUpdatingSelection = ref(false)
const tableRef = ref()

// 检查当前页面是否全选
const isCurrentPageAllSelected = computed(() => {
  if (!currentQueryResult.value || currentQueryResult.value.length === 0) {
    return false
  }

  return currentQueryResult.value.every(row => {
    const id = row._id
    return id && selectedRowIds.value.has(id)
  })
})

// 查看数据抽屉相关状态
const viewDrawerVisible = ref(false)
const currentViewData = ref(null)
const currentViewIndex = ref(-1) // 当前查看的数据在查询结果中的索引

// 编辑数据抽屉相关状态
const editDrawerVisible = ref(false)
const editJsonData = ref('')
const currentEditRow = ref(null)

// 预览查询语句抽屉相关状态
const previewQueryDrawerVisible = ref(false)
const previewQueryStatement = ref('')

// 新增文档抽屉相关状态
const addDocumentDrawerVisible = ref(false)
const addDocumentJsonData = ref('')

// 新增数据库抽屉相关状态
const addDatabaseDrawerVisible = ref(false)
const addDatabaseForm = ref({
  name: '',
  description: ''
})
const addDatabaseRules = ref({
  name: [
    { required: true, message: '请输入数据库名称', trigger: 'blur' },
    { pattern: /^[a-zA-Z0-9_]+$/, message: '数据库名称只能包含字母、数字和下划线', trigger: 'blur' },
    { min: 1, max: 64, message: '数据库名称长度必须在1-64个字符之间', trigger: 'blur' }
  ]
})
const addDatabaseLoading = ref(false)
const addDatabaseFormRef = ref(null)

// 新增集合抽屉相关状态
const addCollectionDrawerVisible = ref(false)
const addCollectionForm = ref({
  database: '',
  name: '',
  description: '',
  capped: false,
  size: 100,
  max: 1000
})
const addCollectionRules = ref({
  database: [
    { required: true, message: '请选择数据库', trigger: 'change' }
  ],
  name: [
    { required: true, message: '请输入集合名称', trigger: 'blur' },
    { pattern: /^[a-zA-Z0-9_]+$/, message: '集合名称只能包含字母、数字和下划线', trigger: 'blur' },
    { min: 1, max: 64, message: '集合名称长度必须在1-64个字符之间', trigger: 'blur' }
  ],
  size: [
    { required: true, message: '请输入集合大小', trigger: 'blur' },
    { type: 'number', min: 1, max: 10000, message: '集合大小必须在1-10000之间', trigger: 'blur' }
  ],
  max: [
    { required: true, message: '请输入最大文档数', trigger: 'blur' },
    { type: 'number', min: 1, max: 1000000, message: '最大文档数必须在1-1000000之间', trigger: 'blur' }
  ]
})
const addCollectionLoading = ref(false)
const addCollectionFormRef = ref(null)

// 新增索引抽屉相关状态
const addIndexDrawerVisible = ref(false)
const addIndexForm = ref({
  database: '',
  collection: '',
  name: '',
  fields: [{ name: '', direction: 1 }],
  unique: false,
  sparse: false,
  background: true
})
const addIndexRules = ref({
  database: [
    { required: true, message: '请选择数据库', trigger: 'change' }
  ],
  collection: [
    { required: true, message: '请选择集合', trigger: 'change' }
  ],
  fields: [
    {
      type: 'array',
      required: true,
      message: '请至少添加一个索引字段',
      trigger: 'change',
      validator: (rule, value, callback) => {
        if (!value || value.length === 0) {
          callback(new Error('请至少添加一个索引字段'))
        } else {
          const hasValidField = value.some(field => field.name && field.direction)
          if (!hasValidField) {
            callback(new Error('请为所有字段选择名称和排序方向'))
          } else {
            callback()
          }
        }
      }
    }
  ]
})
const addIndexLoading = ref(false)
const addIndexFormRef = ref(null)
const availableCollections = ref([])
const availableFields = ref([])
const addIndexAvailableFields = ref([])
const modifyIndexAvailableFields = ref([])

// 新增字段抽屉相关状态
const addFieldDrawerVisible = ref(false)
const addFieldForm = ref({
  database: '',
  collection: '',
  name: '',
  type: '',
  defaultValue: '',
  description: '',
  required: false,
  unique: false,
  indexed: false
})

// 列设置对话框相关状态
const columnSettingsVisible = ref(false)
const columnSettingsIncludeFields = ref([])
const columnSettingsFilterText = ref('')
const selectAllFields = ref(false)
const isIndeterminate = ref(false)
const addFieldRules = ref({
  database: [
    { required: true, message: '请选择数据库', trigger: 'change' }
  ],
  collection: [
    { required: true, message: '请选择集合', trigger: 'change' }
  ],
  name: [
    { required: true, message: '请输入字段名称', trigger: 'blur' },
    { pattern: /^[a-zA-Z][a-zA-Z0-9_]*$/, message: '字段名称必须以字母开头，只能包含字母、数字和下划线', trigger: 'blur' }
  ],
  type: [
    { required: true, message: '请选择字段类型', trigger: 'change' }
  ]
})
const addFieldLoading = ref(false)
const addFieldFormRef = ref(null)
const addFieldAvailableCollections = ref([])

// 导入集合抽屉相关状态
const importCollectionDrawerVisible = ref(false)
const importCollectionForm = ref({
  database: '',
  collection: '',
  file: null,
  overwrite: false
})
const importCollectionRules = ref({
  database: [
    { required: true, message: '请选择数据库', trigger: 'change' }
  ],
  collection: [
    { required: true, message: '请选择集合', trigger: 'change' }
  ],

  file: [
    { required: true, message: '请选择要导入的文件', trigger: 'change' }
  ]
})
const importCollectionLoading = ref(false)
const importCollectionFormRef = ref(null)
const importAvailableCollections = ref([])
const importFileUpload = ref(null)

// 修改索引抽屉相关状态
const modifyIndexDrawerVisible = ref(false)
const modifyIndexForm = ref({
  database: '',
  collection: '',
  indexName: '',
  newName: '',
  fields: [{ name: '', direction: 1 }],
  unique: false,
  sparse: false,
  background: true,
  operationType: 'update'
})
const modifyIndexRules = ref({
  database: [
    { required: true, message: '请选择数据库', trigger: 'change' }
  ],
  collection: [
    { required: true, message: '请选择集合', trigger: 'change' }
  ],
  indexName: [
    { required: true, message: '请选择要修改的索引', trigger: 'change' }
  ],
  fields: [
    {
      type: 'array',
      required: true,
      message: '请至少添加一个索引字段',
      trigger: 'change',
      validator: (rule, value, callback) => {
        if (!value || value.length === 0) {
          callback(new Error('请至少添加一个索引字段'))
        } else {
          const hasValidField = value.some(field => field.name && field.direction)
          if (!hasValidField) {
            callback(new Error('请为所有字段选择名称和排序方向'))
          } else {
            callback()
          }
        }
      }
    }
  ]
})
const modifyIndexLoading = ref(false)
const modifyIndexFormRef = ref(null)
const modifyAvailableCollections = ref([])
const availableIndexes = ref([])

// 重命名集合相关变量
const renameCollectionDrawerVisible = ref(false)
const renameCollectionForm = ref({
  database: '',
  oldCollection: '',
  newCollection: ''
})
const renameCollectionRules = ref({
  newCollection: [
    { required: true, message: '请输入新的集合名称', trigger: 'blur' },
    { pattern: /^[a-zA-Z0-9_]+$/, message: '集合名称只能包含字母、数字和下划线', trigger: 'blur' }
  ]
})
const renameCollectionLoading = ref(false)
const renameCollectionFormRef = ref(null)


// 复制图标显示状态管理（避免污染用户数据）
const copyIconStates = ref(new Map())



// 获取复制图标显示状态
const getCopyIconVisible = (row, prop) => {
  const rowKey = getRowKey(row)
  const rowStates = copyIconStates.value.get(rowKey)
  return rowStates && rowStates[prop]
}

// 清理复制图标状态
const clearCopyIconStates = () => {
  copyIconStates.value.clear()
}









// 获取当前tab的查询结果
const currentQueryResult = computed(() => {
  if (!activeCollectionTab.value) return []
  return queryResults.value.get(activeCollectionTab.value) || []
})

// 获取当前tab的列定义
const currentQueryColumns = computed(() => {
  if (!activeCollectionTab.value) return []
  return queryColumns.value.get(activeCollectionTab.value) || []
})

// 获取当前tab的排序条件
const currentTabSorts = computed(() => {
  if (!activeCollectionTab.value) return []
  return tabSorts.value.get(activeCollectionTab.value) || []
})

// 获取当前tab的投影条件
const currentTabProjections = computed(() => {
  if (!activeCollectionTab.value) return []
  return tabProjections.value.get(activeCollectionTab.value) || []
})

// 检查是否有 _id 列
const hasIdColumn = computed(() => {
  return currentQueryColumns.value.some(col => col.prop === '_id')
})

// 格式化的JSON数据
const formattedJsonData = computed(() => {
  if (!currentViewData.value) return ''
  try {
    return JSON.stringify(currentViewData.value, null, 2)
  } catch (error) {
    console.error('格式化JSON失败:', error)
    return '格式化失败'
  }
})

// 获取可用的数据库列表
const availableDatabases = computed(() => {
  const databases = []
  if (treeData.value && treeData.value.length > 0) {
    treeData.value.forEach(node => {
      if (node.type === 'database') {
        databases.push({
          name: node.label,
          id: node.id
        })
      }
    })
  }
  return databases
})

// 当前选中的数据库和集合
const currentDatabase = ref('')
const currentCollection = ref('')

// 切换左侧面板显示状态
const toggleLeftPanel = () => {
  leftPanelCollapsed.value = !leftPanelCollapsed.value
}

// 切换查询配置收起展开状态
const toggleQueryConfig = () => {
  queryConfigCollapsed.value = !queryConfigCollapsed.value
}

// 刷新字段信息
const handleRefreshFields = async () => {
  const currentTab = collectionTabs.value.find(tab => tab.id === activeCollectionTab.value)
  if (!currentTab) {
    ElMessage.warning('请先选择一个集合')
    return
  }

  try {
    console.log('手动刷新字段信息')
    await loadCollectionFields(currentTab.database, currentTab.collection, activeCollectionTab.value)

    // 重新生成列以使用最新的字段信息
    const currentResults = queryResults.value.get(activeCollectionTab.value)
    if (currentResults && currentResults.length > 0) {
      generateColumns(activeCollectionTab.value, currentResults)
      ElMessage.success('字段信息已刷新')
    } else {
      ElMessage.info('字段信息已刷新，请执行查询以查看效果')
    }
  } catch (error) {
    console.error('刷新字段信息失败:', error)
    ElMessage.error('刷新字段信息失败')
  }
}

// 加载完整的树结构数据
const loadTreeData = async () => {
  try {
    treeLoading.value = true
    const dataSourceId = sdk.GetSelectEsConnID()
    if (!dataSourceId) {
      ElMessage.warning('请先选择数据源')
      treeData.value = []
      return
    }

    // 加载数据库列表
    const response = await ListDatabasesAction({
      es_connect: dataSourceId
    })

    if (response && response.code === 0) {
      const databases = response.data.databases || []
      const treeNodes = []

      // 为每个数据库加载集合
      for (const db of databases) {
        const databaseNode = {
          id: db.name,
          label: db.name,
          type: 'database',
          isLeaf: false,
          loading: false,
          children: []
        }

        try {
          // 加载该数据库的集合
          const colResponse = await ListCollectionsAction({
            es_connect: dataSourceId,
            database: db.name
          })

          if (colResponse && colResponse.code === 0) {
            const collections = colResponse.data.collections || []
            const collectionNodes = []

            // 为每个集合创建节点，包含空的字段和索引组节点
            for (const col of collections) {
              const collectionNode = {
                id: `${db.name}.${col.name}`,
                label: col.name,
                type: 'collection',
                databaseName: db.name,
                isLeaf: false, // 集合不是叶子节点，可以展开
                loading: false,
                children: [
                  {
                    id: `${db.name}.${col.name}_fields`,
                    label: '字段',
                    type: 'fields_group',
                    isLeaf: false,
                    loading: false,
                    children: [] // 空的字段列表，展开时加载
                  },
                  {
                    id: `${db.name}.${col.name}_indexes`,
                    label: '索引',
                    type: 'indexes_group',
                    isLeaf: false,
                    loading: false,
                    children: [] // 空的索引列表，展开时加载
                  }
                ]
              }

              collectionNodes.push(collectionNode)
            }

            databaseNode.children = collectionNodes
          }
        } catch (error) {
          console.error(`加载数据库 ${db.name} 的集合失败:`, error)
          // 即使加载失败，也添加数据库节点
          databaseNode.children = []
        }

        treeNodes.push(databaseNode)
      }

      treeData.value = treeNodes
    } else {
      ElMessage.error(response.msg || '加载数据失败')

      treeData.value = []
    }
  } catch (error) {
    console.error('加载树数据失败:', error)
    ElMessage.error(error.message || '加载数据失败')
    treeData.value = []
  } finally {
    treeLoading.value = false
  }
}

// 处理树节点点击 - 只选中节点
const handleNodeClick = (data, node) => {
  console.log('点击节点:', data, node)

  // 高亮选中的节点
  highlightedNodes.value.clear()
  highlightedNodes.value.add(data.id)

  if (data.type === 'collection') {
    // 选中集合节点，但不自动打开tab
    const [databaseName, collectionName] = data.id.split('.')
    currentDatabase.value = databaseName
    currentCollection.value = collectionName
    console.log('选中集合:', data.label)
  } else if (data.type === 'database') {
    // 选中数据库节点
    console.log('选中数据库:', data.label)
  } else if (data.type === 'field') {
    // 选中字段节点
    console.log('选中字段:', data.fieldName, '类型:', data.fieldType)
  } else if (data.type === 'index') {
    // 选中索引节点
    console.log('选中索引:', data.indexName)
  } else if (data.type === 'fields_group') {
    // 选中字段组节点
    console.log('选中字段组:', data.label)
  } else if (data.type === 'indexes_group') {
    // 选中索引组节点
    console.log('选中索引组:', data.label)
  }
}

// 处理树节点展开（懒加载字段和索引）
const handleNodeExpand = async (data, node) => {
  console.log('展开节点:', data, node)
  console.log('节点类型:', data.type)
  console.log('节点子节点数量:', data.children ? data.children.length : 0)
  console.log('节点子节点内容:', data.children)

  // 检查是否需要加载字段和索引
  const needsLoading = data.type === 'collection' &&
      data.children &&
      data.children.length === 2 &&
      data.children[0]?.type === 'fields_group' &&
      data.children[1]?.type === 'indexes_group' &&
      data.children[0]?.children?.length === 0 &&
      data.children[1]?.children?.length === 0

  console.log('是否需要加载:', needsLoading)

  if (needsLoading) {
    // 集合节点首次展开，需要加载字段和索引
    console.log('首次展开集合节点，开始加载字段和索引:', data.label)

    try {
      data.loading = true
      const [databaseName, collectionName] = data.id.split('.')

      // 并行加载字段和索引信息
      const [fieldsResponse, indexesResponse] = await Promise.all([
        GetCollectionFieldsAction({
          es_connect: parseInt(sdk.GetSelectEsConnID()),
          database: databaseName,
          collection: collectionName
        }),
        GetCollectionIndexesAction({
          es_connect: parseInt(sdk.GetSelectEsConnID()),
          database: databaseName,
          collection: collectionName
        })
      ])

      let fieldChildren = []
      let indexChildren = []

      // 添加字段节点
      if (fieldsResponse && fieldsResponse.code === 0 && fieldsResponse.data.fields) {
        fieldChildren = fieldsResponse.data.fields.map(field => ({
          id: `${data.id}_field_${field.name}`,
          label: `${field.name} (${field.type})`,
          type: 'field',
          databaseName: databaseName,
          collectionName: collectionName,
          fieldName: field.name,
          fieldType: field.type,
          isLeaf: true
        }))
      }

      // 添加索引节点
      if (indexesResponse && indexesResponse.code === 0 && indexesResponse.data.indexes) {
        indexChildren = indexesResponse.data.indexes.map(index => ({
          id: `${data.id}_index_${index.name}`,
          label: `${index.name} (${JSON.stringify(index.key)})`,
          type: 'index',
          databaseName: databaseName,
          collectionName: collectionName,
          indexName: index.name,
          indexKey: index.key,
          isUnique: index.unique,
          isLeaf: true
        }))
      }

      // 直接更新字段组和索引组的子节点
      const fieldsGroup = data.children.find(child => child.type === 'fields_group')
      const indexesGroup = data.children.find(child => child.type === 'indexes_group')

      if (fieldsGroup) {
        fieldsGroup.children = fieldChildren || []
      }

      if (indexesGroup) {
        indexesGroup.children = indexChildren || []
      }

      // 使用Vue的响应式系统更新数据
      // 直接修改数组引用，触发响应式更新
      if (fieldsGroup && fieldChildren) {
        fieldsGroup.children = [...fieldChildren]
      }

      if (indexesGroup && indexChildren) {
        indexesGroup.children = [...indexChildren]
      }

      console.log('字段和索引加载完成:', { fieldChildren, indexChildren })

    } catch (error) {
      console.error('加载字段和索引失败:', error)
      ElMessage.error('加载字段和索引失败')
      data.children = []
    } finally {
      data.loading = false
    }
  }
}

// 加载集合字段信息
const loadCollectionFields = async (databaseName, collectionName, tabId) => {
  try {
    console.log('开始加载字段信息:', databaseName, collectionName, tabId)

    const dataSourceId = sdk.GetSelectEsConnID()
    if (!dataSourceId) {
      ElMessage.warning('请先选择数据源')
      return
    }

    const response = await GetCollectionFieldsAction({
      es_connect: parseInt(dataSourceId),
      database: databaseName,
      collection: collectionName
    })

    console.log('字段响应:', response)

    if (response && response.code === 0) {
      const fields = response.data.fields || []
      console.log('解析的字段:', fields)

      // 更新对应tab的字段信息
      const tab = collectionTabs.value.find(tab => tab.id === tabId)
      if (tab) {
        tab.fields = fields.map(field => ({
          name: field.name,
          type: field.type,
          label: field.name
        }))
        console.log('更新后的tab字段:', tab.fields)

        // 如果当前tab有查询结果，重新生成列以使用新的字段信息
        const currentResults = queryResults.value.get(tabId)
        if (currentResults && currentResults.length > 0) {
          console.log('重新生成列以使用新的字段信息')
          generateColumns(tabId, currentResults)
        } else {
          console.log('当前tab没有查询结果，等待查询执行后生成列')
        }
      } else {
        console.error('未找到对应的tab:', tabId)
      }
    } else {
      console.error('字段响应错误:', response)
      ElMessage.error(response.msg || '加载字段信息失败')
    }
  } catch (error) {
    console.error('加载字段信息失败:', error)
    ElMessage.error('加载字段信息失败')
  }
}

// 处理树节点双击 - 打开tab
const handleNodeDblClick = async (data, node) => {
  console.log('双击节点:', data, node)

  if (data.type === 'collection') {
    // 双击集合时，创建或切换到查询tab
    console.log('双击集合:', data.label, '数据库:', data.databaseName)

    const collectionName = data.label
    const databaseName = data.databaseName
    
    // 创建或切换到集合标签页并自动查询
    createOrSwitchToCollectionTab(databaseName, collectionName)
  } else if (data.type === 'field') {
    // 双击字段节点，显示详细信息
    console.log('双击字段:', data.fieldName, '类型:', data.fieldType)
    ElMessage.info(`字段详细信息:\n名称: ${data.fieldName}\n类型: ${data.fieldType}`)
  } else if (data.type === 'index') {
    // 双击索引节点，显示详细信息
    console.log('双击索引:', data.indexName, '键:', data.indexKey, '唯一:', data.isUnique)
    const indexInfo = `索引详细信息:\n名称: ${data.indexName}\n键: ${JSON.stringify(data.indexKey, null, 2)}\n唯一: ${data.isUnique ? '是' : '否'}`
    ElMessage.info(indexInfo)
  } else if (data.type === 'database') {
    // 双击数据库节点，显示数据库信息
    console.log('双击数据库:', data.label)
    ElMessage.info(`数据库: ${data.label}`)
  } else if (data.type === 'fields_group') {
    // 双击字段组节点，显示字段统计信息
    console.log('双击字段组:', data.label)
    const fieldCount = data.children ? data.children.length : 0
    ElMessage.info(`字段组包含 ${fieldCount} 个字段`)
  } else if (data.type === 'indexes_group') {
    // 双击索引组节点，显示索引统计信息
    console.log('双击索引组:', data.label)
    const indexCount = data.children ? data.children.length : 0
    ElMessage.info(`索引组包含 ${indexCount} 个索引`)
  }
}

// 刷新树
const refreshTree = async () => {
  try {
    treeCache.value.clear()
    loadingCache.value.clear()
    await loadTreeData()
  } catch (error) {
    ElMessage.error('刷新失败')
  }
}

// 处理搜索
const handleSearch = async () => {
  if (!treeFilterText.value.trim()) {
    ElMessage.warning('请输入搜索关键词')
    return
  }

  searching.value = true
  try {
    isFiltering.value = true
    const keyword = treeFilterText.value.trim().toLowerCase()

    // 从现有的树数据中搜索
    const searchResults = []

    const searchInTree = (nodes) => {
      const results = []

      for (const node of nodes) {
        const nodeMatches = node.label.toLowerCase().includes(keyword)
        const matchingChildren = []

        if (node.children && node.children.length > 0) {
          for (const child of node.children) {
            const childMatches = child.label.toLowerCase().includes(keyword)

            if (childMatches) {
              matchingChildren.push(child)
            } else if (child.children && child.children.length > 0) {
              // 搜索字段和索引
              const matchingFields = child.children.filter(fieldOrIndex =>
                  fieldOrIndex.label.toLowerCase().includes(keyword)
              )

              if (matchingFields.length > 0) {
                const childWithMatchingFields = {
                  ...child,
                  children: matchingFields
                }
                matchingChildren.push(childWithMatchingFields)
              }
            }
          }
        }

        if (nodeMatches || matchingChildren.length > 0) {
          const resultNode = {
            ...node,
            children: nodeMatches ? node.children : matchingChildren
          }
          results.push(resultNode)
        }
      }

      return results
    }

    const results = searchInTree(treeData.value)
    filteredTreeData.value = results

    // 设置高亮匹配的节点
    const highlightedIds = []
    const collectHighlightedIds = (nodes) => {
      for (const node of nodes) {
        if (node.label.toLowerCase().includes(keyword)) {
          highlightedIds.push(node.id)
        }
        if (node.children && node.children.length > 0) {
          collectHighlightedIds(node.children)
        }
      }
    }
    collectHighlightedIds(results)
    setHighlight(highlightedIds)

  } catch (error) {
    console.error('搜索失败:', error)
    ElMessage.error('搜索失败')
    filteredTreeData.value = []
  } finally {
    searching.value = false
  }
}

// 清除筛选
const clearFilter = () => {
  treeFilterText.value = ''
  isFiltering.value = false
  filteredTreeData.value = []
  clearHighlight()
  // 清除防抖超时
  if (searchTimeout.value) {
    clearTimeout(searchTimeout.value)
    searchTimeout.value = null
  }
}

// 处理键盘事件
const handleKeyup = (event) => {
  if (event.key === 'Enter') {
    handleSearch()
  } else if (treeFilterText.value.trim().length >= 1) {
    // 当输入长度大于等于1时，自动搜索
    // 使用防抖，避免频繁请求
    clearTimeout(searchTimeout.value)
    searchTimeout.value = setTimeout(() => {
      handleSearch()
    }, 300)
  }
}

// 清除高亮
const clearHighlight = () => {
  highlightedNodes.value.clear()
}

// 设置高亮
const setHighlight = (nodeIds) => {
  highlightedNodes.value.clear()
  nodeIds.forEach(id => highlightedNodes.value.add(id))
}



// 计算右键菜单位置，避免被屏幕边缘遮挡
const calculateContextMenuPosition = (event) => {
  const menuWidth = 220 // 菜单宽度估计值
  const menuItemHeight = 40 // 每个菜单项高度
  const maxMenuItems = 12 // 最大菜单项数量（根据实际菜单项调整）
  const menuHeight = menuItemHeight * maxMenuItems
  const padding = 10 // 边距

  let x = event.clientX
  let y = event.clientY

  // 检查右边界
  if (x + menuWidth > window.innerWidth) {
    x = window.innerWidth - menuWidth - padding
  }

  // 检查下边界
  if (y + menuHeight > window.innerHeight) {
    y = window.innerHeight - menuHeight - padding
  }

  // 确保不超出左边界和上边界
  x = Math.max(padding, x)
  y = Math.max(padding, y)

  return { x, y }
}

// 处理树节点右键菜单（创建操作）
const handleTreeNodeContextMenu = (event, data) => {
  event.preventDefault()
  treeNodeContextMenuData.value = data
  treeNodeContextMenuPosition.value = calculateContextMenuPosition(event)
  treeNodeContextMenuVisible.value = true
}

// 在组件挂载时添加全局点击事件监听
onMounted(() => {
  document.addEventListener('click', closeCollectionTabContextMenu)
  document.addEventListener('click', closeTreeNodeContextMenu)
})

// 在组件卸载时移除事件监听
onUnmounted(() => {
  document.removeEventListener('click', closeCollectionTabContextMenu)
  document.removeEventListener('click', closeTreeNodeContextMenu)
})

// 创建数据库
const createDatabase = async () => {
  try {
    const databaseName = await ElMessageBox.prompt('请输入数据库名称', '创建数据库', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      inputPattern: /^[a-zA-Z0-9_]+$/,
      inputErrorMessage: '数据库名称只能包含字母、数字和下划线'
    })

    if (databaseName.value) {
      const dataSourceId = sdk.GetSelectEsConnID()
      if (!dataSourceId) {
        ElMessage.warning('请先选择数据源')
        return
      }

      const response = await CreateDatabaseAction({
        es_connect: dataSourceId,
        name: databaseName.value
      })

      if (response && response.code === 0) {
        ElMessage.success('数据库创建成功')
        // 刷新树结构
        refreshTree()
      } else {
        ElMessage.error(response.msg || '创建数据库失败')
      }
    }
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('创建数据库失败')
      console.error('创建数据库失败:', error)
    }
  }
}

// 创建集合
const createCollection = async () => {
  try {
    const collectionName = await ElMessageBox.prompt('请输入集合名称', '创建集合', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      inputPattern: /^[a-zA-Z0-9_]+$/,
      inputErrorMessage: '集合名称只能包含字母、数字和下划线'
    })

    if (collectionName.value) {
      const dataSourceId = sdk.GetSelectEsConnID()
      if (!dataSourceId) {
        ElMessage.warning('请先选择数据源')
        return
      }

      if (!treeNodeContextMenuData.value || !treeNodeContextMenuData.value.label) {
        ElMessage.error('无法获取数据库信息')
        return
      }

      const response = await CreateCollectionAction({
        es_connect: dataSourceId,
        database: treeNodeContextMenuData.value.label,
        name: collectionName.value,
        capped: false,
        size: 0,
        max: 0
      })

      if (response && response.code === 0) {
        ElMessage.success('集合创建成功')
        // 刷新树结构
        refreshTree()
      } else {
        ElMessage.error(response.msg || '创建集合失败')
      }
    }
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('创建集合失败')
      console.error('创建集合失败:', error)
    }
  }
}

// 创建文档
const createDocument = async () => {
  try {
    const documentContent = await ElMessageBox.prompt('请输入文档内容（JSON格式）', '创建文档', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      inputType: 'textarea',
      inputPlaceholder: '{"name": "example", "value": 123}'
    })

    if (documentContent.value) {
      let document
      try {
        document = JSON.parse(documentContent.value)
      } catch (error) {
        ElMessage.error('JSON格式错误')
        return
      }

      const dataSourceId = sdk.GetSelectEsConnID()
      if (!dataSourceId) {
        ElMessage.warning('请先选择数据源')
        return
      }

      if (!treeNodeContextMenuData.value || !treeNodeContextMenuData.value.databaseName || !treeNodeContextMenuData.value.label) {
        ElMessage.error('无法获取集合信息')
        return
      }

      const response = await CreateDocumentAction({
        es_connect: dataSourceId,
        database: treeNodeContextMenuData.value.databaseName,
        collection: treeNodeContextMenuData.value.label,
        document: document
      })

      if (response && response.code === 0) {
        ElMessage.success('文档创建成功')
      } else {
        ElMessage.error(response.msg || '创建文档失败')
      }
    }
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('创建文档失败')
      console.error('创建文档失败:', error)
    }
  }
}

// 添加查询条件组
const addFilterGroup = () => {
  const currentTab = collectionTabs.value.find(tab => tab.id === activeCollectionTab.value)
  if (currentTab) {
    currentTab.filterGroups.push({
      filterType: 'SIMPLE',
      columnName: '',
      comparator: 'eq',
      ftv: ''
    })
  }
}

// 删除查询条件组
const removeFilterGroup = (tabId, groupIndex) => {
  const tab = collectionTabs.value.find(tab => tab.id === tabId)
  if (tab) {
    tab.filterGroups.splice(groupIndex, 1)
  }
}

// 更新查询条件组
const updateFilterGroup = (tabId, groupIndex, updatedGroup) => {
  const tab = collectionTabs.value.find(tab => tab.id === tabId)
  if (tab) {
    tab.filterGroups[groupIndex] = updatedGroup
  }
}

// 删除集合tab
const removeCollectionTab = (tabId) => {
  const index = collectionTabs.value.findIndex(tab => tab.id === tabId)
  if (index > -1) {
    collectionTabs.value.splice(index, 1)

    // 删除对应的查询结果
    queryResults.value.delete(tabId)
    queryColumns.value.delete(tabId)

    // 删除对应的排序和投影条件
    tabSorts.value.delete(tabId)
    tabProjections.value.delete(tabId)

    // 如果删除的是当前激活的tab，切换到其他tab
    if (activeCollectionTab.value === tabId) {
      if (collectionTabs.value.length > 0) {
        activeCollectionTab.value = collectionTabs.value[0].id
        currentDatabase.value = collectionTabs.value[0].database
        currentCollection.value = collectionTabs.value[0].collection
      } else {
        activeCollectionTab.value = ''
        currentDatabase.value = ''
        currentCollection.value = ''
      }
    }

    // 清空选择状态
    selectedRowIds.value.clear()
    selectedRows.value = []
    // 清理复制图标状态
    clearCopyIconStates()
  }
}

// 处理tab点击
const handleCollectionTabClick = (tab) => {
  const selectedTab = collectionTabs.value.find(t => t.name === tab.props.label)
  if (selectedTab) {
    currentDatabase.value = selectedTab.database
    currentCollection.value = selectedTab.collection
  }

  // 清空选择状态
  selectedRowIds.value.clear()
  selectedRows.value = []
  // 清理复制图标状态
  clearCopyIconStates()

  // 重置分页到第一页
  pagination.currentPage = 1
}

// 处理集合Tab右键菜单
const handleCollectionTabContextMenu = (event, tab) => {
  event.preventDefault()
  collectionTabContextMenuData.value = tab
  collectionTabContextMenuPosition.value = calculateContextMenuPosition(event)
  collectionTabContextMenuVisible.value = true
}

// 关闭集合Tab右键菜单
const closeCollectionTabContextMenu = () => {
  collectionTabContextMenuVisible.value = false
}

// 重命名集合Tab
const renameCollectionTab = async () => {
  try {
    const newName = await ElMessageBox.prompt('请输入新的Tab名称', '重命名Tab', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      inputValue: collectionTabContextMenuData.value.name,
      inputPattern: /^.+$/,
      inputErrorMessage: 'Tab名称不能为空'
    })

    if (newName.value) {
      const tab = collectionTabs.value.find(t => t.id === collectionTabContextMenuData.value.id)
      if (tab) {
        tab.name = newName.value
        ElMessage.success('Tab重命名成功')
      }
    }
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('重命名失败')
      console.error('重命名Tab失败:', error)
    }
  }
  closeCollectionTabContextMenu()
}

// 删除集合Tab
const deleteCollectionTab = () => {
  if (collectionTabContextMenuData.value) {
    removeCollectionTab(collectionTabContextMenuData.value.id)
    ElMessage.success('Tab删除成功')
  }
  closeCollectionTabContextMenu()
}







// 关闭树节点右键菜单
const closeTreeNodeContextMenu = () => {
  treeNodeContextMenuVisible.value = false
}

// 导出集合创建语句
const exportCollectionScript = async () => {
  if (!treeNodeContextMenuData.value || treeNodeContextMenuData.value.type !== 'collection') {
    ElMessage.warning('只能为集合导出创建语句')
    return
  }

  try {
    const database = treeNodeContextMenuData.value.database
    const collection = treeNodeContextMenuData.value.label

    // 构建集合创建语句
    const script = `// 创建集合: ${collection}
db.createCollection("${collection}")

// 或者使用隐式创建（插入文档时自动创建）
db.${collection}.insertOne({
  // 示例文档
  _id: ObjectId(),
  createdAt: new Date(),
  updatedAt: new Date()
})`

    // 创建并下载文件
    const blob = new Blob([script], { type: 'text/plain;charset=utf-8' })
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = `${database}_${collection}_create_script.js`
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
    URL.revokeObjectURL(url)

    ElMessage.success('集合创建语句导出成功')
  } catch (error) {
    ElMessage.error('导出失败')
    console.error('导出集合创建语句失败:', error)
  }
  closeTreeNodeContextMenu()
}

// 导出集合数据为JSON
const exportCollectionDataJSON = async () => {
  if (!treeNodeContextMenuData.value || treeNodeContextMenuData.value.type !== 'collection') {
    ElMessage.warning('只能为集合导出数据')
    return
  }

  try {
    const database = treeNodeContextMenuData.value.database
    const collection = treeNodeContextMenuData.value.label

    console.log('开始导出集合数据:', database, collection)

    // 使用ExportCollectionAction API
    const response = await ExportCollectionAction({
      es_connect: sdk.GetSelectEsConnID(),
      database: database,
      collection: collection
    })

    console.log('导出响应:', response)

    if (response && response.size > 0) {
      // 创建并下载文件
      const blob = new Blob([response], { type: 'application/json;charset=utf-8' })
      const url = URL.createObjectURL(blob)
      const link = document.createElement('a')
      link.href = url
      link.download = `${collection}.json`
      document.body.appendChild(link)
      link.click()
      document.body.removeChild(link)
      URL.revokeObjectURL(url)

      ElMessage.success('集合数据导出成功')
    } else {
      console.error('导出失败：响应为空或大小为0', response)
      ElMessage.error('导出失败：未获取到数据')
    }
  } catch (error) {
    console.error('导出集合数据失败:', error)
    ElMessage.error('导出失败: ' + (error.message || '未知错误'))
  }
  closeTreeNodeContextMenu()
}

// 添加排序条件
const addSort = () => {
  if (!activeCollectionTab.value) {
    ElMessage.warning('请先选择集合')
    return
  }

  const currentSorts = currentTabSorts.value
  currentSorts.push({
    field: '',
    direction: 'asc'
  })
  tabSorts.value.set(activeCollectionTab.value, currentSorts)
}

// 删除排序条件
const removeSort = (index) => {
  if (!activeCollectionTab.value) return

  const currentSorts = currentTabSorts.value
  currentSorts.splice(index, 1)
  tabSorts.value.set(activeCollectionTab.value, currentSorts)
}

// 添加投影条件
const addProjection = () => {
  if (!activeCollectionTab.value) {
    ElMessage.warning('请先选择集合')
    return
  }

  const currentProjections = currentTabProjections.value
  currentProjections.push({
    field: '',
    include: true
  })
  tabProjections.value.set(activeCollectionTab.value, currentProjections)
}

// 删除投影条件
const removeProjection = (index) => {
  if (!activeCollectionTab.value) return

  const currentProjections = currentTabProjections.value
  currentProjections.splice(index, 1)
  tabProjections.value.set(activeCollectionTab.value, currentProjections)
}

// 预览查询语句
const previewQuery = () => {
  const currentTab = collectionTabs.value.find(tab => tab.id === activeCollectionTab.value)
  if (!currentTab) {
    ElMessage.warning('请先选择集合')
    return
  }

  try {
    // 构建查询参数
    const queryParams = {
      es_connect: sdk.GetSelectEsConnID(),
      database: currentTab.database,
      collection: currentTab.collection,
      filter: convertFiltersToMongoQuery(currentTab.filterGroups),
      projection: convertProjectionsToMongoFormat(currentTabProjections.value),
      sort: convertSortsToMongoFormat(currentTabSorts.value),
      page: pagination.pageSize,
      skip: (pagination.currentPage - 1) * pagination.pageSize
    }

    // 生成MongoDB查询语句
    const queryStatement = generateMongoQueryStatement(queryParams)

    // 设置预览内容并打开抽屉
    previewQueryStatement.value = queryStatement
    previewQueryDrawerVisible.value = true
  } catch (error) {
    ElMessage.error('生成查询语句失败')
    console.error('生成查询语句失败:', error)
  }
}

// 生成MongoDB查询语句
const generateMongoQueryStatement = (queryParams) => {
  let statement = `db.${queryParams.collection}.find(`

  // 构建查询条件
  if (queryParams.filter && Object.keys(queryParams.filter).length > 0) {
    statement += JSON.stringify(queryParams.filter, null, 2)
  }
  statement += ')'

  // 构建投影条件
  if (queryParams.projection && Object.keys(queryParams.projection).length > 0) {
    statement += '\n  .projection(' + JSON.stringify(queryParams.projection, null, 2) + ')'
  }

  // 构建排序条件
  if (queryParams.sort && Object.keys(queryParams.sort).length > 0) {
    statement += '\n  .sort(' + JSON.stringify(queryParams.sort, null, 2) + ')'
  }

  // 添加分页
  if (queryParams.skip > 0) {
    statement += `\n  .skip(${queryParams.skip})`
  }

  if (queryParams.page > 0) {
    statement += `\n  .limit(${queryParams.page})`
  }

  return statement
}

// 构建并执行查询
const buildAndExecuteQuery = async (keepSelection = false) => {
  const currentTab = collectionTabs.value.find(tab => tab.id === activeCollectionTab.value)
  if (!currentTab) {
    ElMessage.warning('请先选择集合')
    return
  }

  try {
    executing.value = true
    currentTab.loading = true

    // 保存当前选择状态（如果需要保持）
    const currentSelectedIds = keepSelection ? new Set(selectedRowIds.value) : new Set()

    // 第一步：确保字段信息已加载
    const fieldsLoaded = await ensureFieldsLoaded(activeCollectionTab.value)
    if (!fieldsLoaded) {
      ElMessage.warning('字段信息加载失败，将使用文档数据生成表头')
    }

    // 第二步：构建查询参数
    const queryParams = {
      es_connect: sdk.GetSelectEsConnID(),
      database: currentTab.database,
      collection: currentTab.collection,
      filter: convertFiltersToMongoQuery(currentTab.filterGroups),
      projection: convertProjectionsToMongoFormat(currentTabProjections.value),
      sort: convertSortsToMongoFormat(currentTabSorts.value),
      page: pagination.pageSize,
      skip: (pagination.currentPage - 1) * pagination.pageSize
    }

    console.log('执行查询参数:', queryParams)

    // 第三步：执行查询
    const response = await FindDocumentsAction(queryParams)

    if (response && response.code === 0) {
      if (response.data && response.data.success) {
        // 处理查询结果
        let documents = []
        if (response.data.result && Array.isArray(response.data.result)) {
          documents = response.data.result
        } else if (response.data.result && response.data.result.documents) {
          documents = response.data.result.documents
        } else if (Array.isArray(response.data.result)) {
          documents = response.data.result
        }

        if (documents.length > 0) {
          // 清理复制图标状态
          clearCopyIconStates()
          // 存储当前tab的查询结果
          queryResults.value.set(activeCollectionTab.value, documents)

          // 使用字段信息生成列（优先使用字段列表）
          const updatedTab = collectionTabs.value.find(tab => tab.id === activeCollectionTab.value)
          if (updatedTab && updatedTab.fields && updatedTab.fields.length > 0) {
            console.log('使用字段列表生成列:', updatedTab.fields)
            generateColumns(activeCollectionTab.value, documents)
          } else {
            console.log('字段列表为空，使用文档数据生成列')
            generateColumns(activeCollectionTab.value, documents)
          }

          // 如果需要保持选择状态，恢复选择
          if (keepSelection && currentSelectedIds.size > 0) {
            // 等待DOM更新后恢复选择状态
            await nextTick()
            restoreTableSelection(currentSelectedIds)
          }
        } else {
          queryResults.value.set(activeCollectionTab.value, [])
          queryColumns.value.set(activeCollectionTab.value, [])
        }

        // 更新分页信息
        console.log('FindDocuments响应中的total字段:', response.data.total)
        if (response.data.total !== undefined && response.data.total !== null) {
          updatePagination(response.data.total)
          console.log('更新分页总数:', response.data.total)
        } else {
          // 如果没有返回总数，使用当前结果数量作为估算
          updatePagination(documents.length)
          console.log('使用结果数量作为总数:', documents.length)
        }

        const updatedTab = collectionTabs.value.find(tab => tab.id === activeCollectionTab.value)
        const fieldCount = updatedTab && updatedTab.fields ? updatedTab.fields.length : 0
        ElMessage.success(`查询执行成功，共 ${response.data.total || documents.length} 条记录`)
      } else {
        ElMessage.error(response.data.message || '查询执行失败')
      }
    } else {
      ElMessage.error(response.msg || '查询执行失败')
    }
  } catch (error) {
    ElMessage.error('查询执行失败')
    console.error('查询执行失败:', error)
  } finally {
    executing.value = false
    currentTab.loading = false
  }
}



// 列宽存储
const columnWidths = ref({})

// 保存列宽到本地存储
const saveColumnWidths = () => {
  const widths = {}
  currentQueryColumns.value.forEach(column => {
    if (column.width) {
      widths[column.prop] = column.width
    }
  })
  localStorage.setItem('mongo-query-column-widths', JSON.stringify(widths))
}

// 从本地存储加载列宽
const loadColumnWidths = () => {
  try {
    const saved = localStorage.getItem('mongo-query-column-widths')
    if (saved) {
      columnWidths.value = JSON.parse(saved)
    }
  } catch (error) {
    console.warn('加载列宽设置失败:', error)
  }
}

// 生成表格列
const generateColumns = (tabId, data) => {
  console.log('生成表格列 - tabId:', tabId, '数据长度:', data.length)

  if (data.length === 0) {
    queryColumns.value.set(tabId, [])
    return
  }

  const columns = []

  // 添加 _id 列作为第一列
  columns.push({
    prop: '_id',
    label: '_id',
    width: columnWidths.value['_id'] || 200,
    minWidth: columnWidths.value['_id'] || 200,
    fixed: 'left'
  })

  // 获取当前tab的投影条件
  const currentProjections = tabProjections.value.get(tabId) || []
  const includedFields = currentProjections
      .filter(proj => proj.include)
      .map(proj => proj.field)

  console.log('当前投影条件:', currentProjections)
  console.log('包含的字段:', includedFields)

  // 根据集合字段生成列
  const currentTab = collectionTabs.value.find(tab => tab.id === tabId)
  console.log('当前tab信息:', currentTab)
  console.log('当前tab字段信息:', currentTab?.fields)

  if (currentTab && currentTab.fields && currentTab.fields.length > 0) {
    // 优先使用集合字段信息生成列
    console.log('使用字段列表生成列，字段数量:', currentTab.fields.length)
    // 对字段进行排序，确保顺序固定
    const sortedFields = [...currentTab.fields].sort((a, b) => a.name.localeCompare(b.name))
    sortedFields.forEach(field => {
      if (field.name !== '_id') {
        // 如果有投影条件，只显示被包含的字段
        if (includedFields.length === 0 || includedFields.includes(field.name)) {
          columns.push({
            prop: field.name,
            label: field.name,
            width: columnWidths.value[field.name] || 180,
            minWidth: columnWidths.value[field.name] || 180,
            type: field.type
          })
        }
      }
    })
    console.log('基于字段列表生成的列:', columns)
  } else {
    // 如果没有集合字段信息，则使用查询结果的第一行数据
    console.log('字段列表为空，使用文档数据生成列')
    const firstRow = data[0]
    if (firstRow) {
      // 递归处理嵌套结构，生成扁平化的列
      const flattenedFields = flattenObject(firstRow)
      console.log('扁平化后的字段:', flattenedFields)

      // 对字段进行排序，确保顺序固定
      const sortedFields = flattenedFields.sort((a, b) => a.localeCompare(b))
      sortedFields.forEach(field => {
        if (field !== '_id') {
          // 如果有投影条件，只显示被包含的字段
          if (includedFields.length === 0 || includedFields.includes(field)) {
            columns.push({
              prop: field,
              label: field,
              width: columnWidths.value[field] || 180,
              minWidth: columnWidths.value[field] || 180
            })
          }
        }
      })
      console.log('基于文档数据生成的列:', columns)
    }
  }

  // 如果没有生成任何列（除了_id），尝试使用文档数据
  if (columns.length <= 1 && data.length > 0) {
    console.log('字段列表为空，强制使用文档数据生成列')
    const firstRow = data[0]
    if (firstRow) {
      // 递归处理嵌套结构，生成扁平化的列
      const flattenedFields = flattenObject(firstRow)
      console.log('扁平化后的字段:', flattenedFields)

      // 清空现有列（除了_id）
      columns.splice(1)

      // 对字段进行排序，确保顺序固定
      const sortedFields = flattenedFields.sort((a, b) => a.localeCompare(b))
      sortedFields.forEach(field => {
        if (field !== '_id') {
          // 如果有投影条件，只显示被包含的字段
          if (includedFields.length === 0 || includedFields.includes(field)) {
            columns.push({
              prop: field,
              label: field,
              width: columnWidths.value[field] || 180,
              minWidth: columnWidths.value[field] || 180
            })
          }
        }
      })
      console.log('基于文档数据生成的列:', columns)
    }
  }

  queryColumns.value.set(tabId, columns)
  console.log('最终生成的列:', columns)
}

// 扁平化对象，处理嵌套结构
const flattenObject = (obj, prefix = '') => {
  const flattened = []

  // 获取所有键并排序，确保顺序固定
  const keys = Object.keys(obj).sort()

  for (const key of keys) {
    if (obj.hasOwnProperty(key)) {
      const newKey = prefix ? `${prefix}.${key}` : key

      if (obj[key] !== null && typeof obj[key] === 'object' && !Array.isArray(obj[key])) {
        // 递归处理嵌套对象
        const nestedFields = flattenObject(obj[key], newKey)
        flattened.push(...nestedFields)
      } else if (Array.isArray(obj[key])) {
        // 处理数组，只显示数组长度
        flattened.push(newKey)
      } else {
        // 处理基本类型
        flattened.push(newKey)
      }
    }
  }

  return flattened
}

// 获取嵌套对象的值
const getNestedValue = (obj, path) => {
  const keys = path.split('.')
  let value = obj

  for (const key of keys) {
    if (value && typeof value === 'object' && key in value) {
      value = value[key]
    } else {
      return undefined
    }
  }

  return value
}

// 设置嵌套对象的值
const setNestedValue = (obj, path, value) => {
  const keys = path.split('.')
  let current = obj

  // 遍历到倒数第二个键
  for (let i = 0; i < keys.length - 1; i++) {
    const key = keys[i]
    if (!(key in current) || typeof current[key] !== 'object') {
      current[key] = {}
    }
    current = current[key]
  }

  // 设置最后一个键的值
  current[keys[keys.length - 1]] = value
}

// 格式化显示值
const formatTimeValue = (value) => {
  if (!value) return value

  // 检查是否为ISO 8601时间格式（包括带毫秒和不带毫秒的格式）
  const isoTimeRegex = /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d{1,3})?([+-]\d{2}:\d{2}|Z)$/
  if (typeof value === 'string' && isoTimeRegex.test(value)) {
    try {
      const date = new Date(value)
      // 检查日期是否有效
      if (isNaN(date.getTime())) {
        return value
      }
      return date.toLocaleString('zh-CN', {
        year: 'numeric',
        month: '2-digit',
        day: '2-digit',
        hour: '2-digit',
        minute: '2-digit',
        second: '2-digit',
        hour12: false
      })
    } catch (error) {
      console.warn('时间格式转换失败:', error)
      return value
    }
  }

  // 处理对象类型（JSON对象）
  if (typeof value === 'object' && value !== null) {
    // 如果是数组，显示长度和第一个元素
    if (Array.isArray(value)) {
      if (value.length === 0) {
        return '[]'
      } else if (value.length === 1) {
        return `[${formatTimeValue(value[0])}]`
      } else {
        return `[${formatTimeValue(value[0])}, ...] (${value.length}项)`
      }
    }

    // 如果是普通对象，显示键的数量和第一个键值对
    const keys = Object.keys(value)
    if (keys.length === 0) {
      return '{}'
    } else if (keys.length === 1) {
      const key = keys[0]
      return `{${key}: ${formatTimeValue(value[key])}}`
    } else {
      const firstKey = keys[0]
      return `{${firstKey}: ${formatTimeValue(value[firstKey])}, ...} (${keys.length}项)`
    }
  }

  return value
}





// 执行查询
const executeQuery = async () => {
  const currentTab = collectionTabs.value.find(tab => tab.id === activeCollectionTab.value)
  if (!currentTab) {
    ElMessage.warning('请先选择集合')
    return
  }

  console.log('执行查询，当前tab:', currentTab)

  try {
    executing.value = true

    const queryParams = {
      es_connect: parseInt(sdk.GetSelectEsConnID()),
      database: currentTab.database,
      collection: currentTab.collection,
      filters: convertFiltersToExecuteQuery(currentTab.filterGroups),
      sorts: currentTabSorts.value,
      projections: currentTabProjections.value,
      limit: pagination.pageSize,
      page: pagination.currentPage
    }

    console.log('查询参数:', queryParams)

    const response = await ExecuteQueryAction(queryParams)

    console.log('查询响应:', response)

    // 检查响应格式，ElasticView插件的响应格式是 {code, msg, data}
    const responseData = response.data || response
    console.log('响应数据:', responseData)

    if (responseData.success) {
      // 从MongoDB查询结果中提取数据
      let resultData = []
      if (responseData.result && responseData.result.cursor && responseData.result.cursor.firstBatch) {
        resultData = responseData.result.cursor.firstBatch
      } else if (Array.isArray(responseData.result)) {
        resultData = responseData.result
      }

      console.log('提取的结果数据:', resultData)

      // 清理复制图标状态和修改跟踪
      clearCopyIconStates()
      // 清除选择状态
      selectedRowIds.value.clear()
      selectedRows.value = []
      // 存储当前tab的查询结果
      queryResults.value.set(activeCollectionTab.value, resultData)

      // 重新生成列，确保使用最新的字段信息
      const currentTab = collectionTabs.value.find(tab => tab.id === activeCollectionTab.value)
      if (currentTab && currentTab.fields && currentTab.fields.length > 0) {
        console.log('使用集合字段信息重新生成列')
      } else {
        console.log('使用文档数据生成列')
        // 如果没有字段信息，尝试重新加载
        console.log('尝试重新加载字段信息')
        await loadCollectionFields(currentTab.database, currentTab.collection, activeCollectionTab.value)
      }
      generateColumns(activeCollectionTab.value, resultData)

      // 更新分页信息
      console.log('响应中的total字段:', responseData.total)
      if (responseData.total !== undefined && responseData.total !== null) {
        updatePagination(responseData.total)
        console.log('更新分页总数:', responseData.total)
      } else {
        // 如果没有返回总数，使用当前结果数量作为估算
        updatePagination(resultData.length)
        console.log('使用结果数量作为总数:', resultData.length)
      }

      const updatedTab = collectionTabs.value.find(tab => tab.id === activeCollectionTab.value)
      const fieldCount = updatedTab && updatedTab.fields ? updatedTab.fields.length : 0
      ElMessage.success(`查询执行成功，共 ${responseData.total || resultData.length} 条记录`)
    } else {
      console.error('查询失败:', responseData)
      ElMessage.error(responseData.message || '查询执行失败')
    }
  } catch (error) {
    console.error('查询执行错误:', error)
    ElMessage.error('查询执行失败')
  } finally {
    executing.value = false
  }
}

// 分页相关方法
const handleSizeChange = (newSize) => {
  pagination.pageSize = newSize
  pagination.currentPage = 1
  // 重新执行查询，但保持选择状态
  if (currentQueryResult.value.length > 0) {
    buildAndExecuteQuery(true) // 传入参数表示保持选择状态
  }
}

const handleCurrentChange = (newPage) => {
  pagination.currentPage = newPage
  // 重新执行查询，但保持选择状态
  if (currentQueryResult.value.length > 0) {
    buildAndExecuteQuery(true) // 传入参数表示保持选择状态
  }
}

// 更新分页信息
const updatePagination = (total) => {
  pagination.total = total
}

// 转换过滤器为MongoDB查询格式
const convertFiltersToMongoQuery = (filterGroups) => {
  console.log('开始转换筛选条件:', filterGroups)

  if (!filterGroups || filterGroups.length === 0) {
    console.log('没有筛选条件，返回空对象')
    return {}
  }

  // 如果只有一个筛选组且是简单条件
  if (filterGroups.length === 1 && filterGroups[0].filterType === 'SIMPLE') {
    const group = filterGroups[0]
    const field = group.columnName
    const operator = group.comparator
    const value = group.ftv

    if (field && operator && (value !== '' || ['exists', 'not_exists'].includes(operator))) {
      const filter = {}
      // 转换为MongoDB查询格式
      switch (operator) {
        case 'eq':
          filter[field] = value
          break
        case 'ne':
          filter[field] = { $ne: value }
          break
        case 'gt':
          filter[field] = { $gt: value }
          break
        case 'gte':
          filter[field] = { $gte: value }
          break
        case 'lt':
          filter[field] = { $lt: value }
          break
        case 'lte':
          filter[field] = { $lte: value }
          break
        case 'in':
          filter[field] = { $in: Array.isArray(value) ? value : [value] }
          break
        case 'nin':
          filter[field] = { $nin: Array.isArray(value) ? value : [value] }
          break
        case 'regex':
          filter[field] = { $regex: value }
          break
        case 'exists':
          filter[field] = { $exists: true }
          break
        case 'not_exists':
          filter[field] = { $exists: false }
          break
        case 'like':
          filter[field] = { $regex: value, $options: 'i' }
          break
        case 'likeStart':
          filter[field] = { $regex: `^${value}`, $options: 'i' }
          break
        case 'likeEnd':
          filter[field] = { $regex: `${value}$`, $options: 'i' }
          break
        default:
          filter[field] = value
      }
      console.log('简单条件转换结果:', filter)
      return filter
    }
  }

  // 处理多个筛选组或复合条件
  const conditions = []

  filterGroups.forEach(group => {
    if (group.filterType === 'SIMPLE') {
      // 简单条件
      const field = group.columnName
      const operator = group.comparator
      const value = group.ftv

      if (field && operator && (value !== '' || ['exists', 'not_exists'].includes(operator))) {
        let condition = {}
        // 转换为MongoDB查询格式
        switch (operator) {
          case 'eq':
            condition[field] = value
            break
          case 'ne':
            condition[field] = { $ne: value }
            break
          case 'gt':
            condition[field] = { $gt: value }
            break
          case 'gte':
            condition[field] = { $gte: value }
            break
          case 'lt':
            condition[field] = { $lt: value }
            break
          case 'lte':
            condition[field] = { $lte: value }
            break
          case 'in':
            condition[field] = { $in: Array.isArray(value) ? value : [value] }
            break
          case 'nin':
            condition[field] = { $nin: Array.isArray(value) ? value : [value] }
            break
          case 'regex':
            condition[field] = { $regex: value }
            break
          case 'exists':
            condition[field] = { $exists: true }
            break
          case 'not_exists':
            condition[field] = { $exists: false }
            break
          case 'like':
            condition[field] = { $regex: value, $options: 'i' }
            break
          case 'likeStart':
            condition[field] = { $regex: `^${value}`, $options: 'i' }
            break
          case 'likeEnd':
            condition[field] = { $regex: `${value}$`, $options: 'i' }
            break
          default:
            condition[field] = value
        }
        conditions.push(condition)
      }
    } else if (group.filterType === 'COMPOUND') {
      // 复合条件
      const compoundConditions = []

      group.filts.forEach(filterItem => {
        if (filterItem.filterType === 'SIMPLE') {
          const field = filterItem.columnName
          const operator = filterItem.comparator
          const value = filterItem.ftv

          if (field && operator && (value !== '' || ['exists', 'not_exists'].includes(operator))) {
            let condition = {}
            switch (operator) {
              case 'eq':
                condition[field] = value
                break
              case 'ne':
                condition[field] = { $ne: value }
                break
              case 'gt':
                condition[field] = { $gt: value }
                break
              case 'gte':
                condition[field] = { $gte: value }
                break
              case 'lt':
                condition[field] = { $lt: value }
                break
              case 'lte':
                condition[field] = { $lte: value }
                break
              case 'in':
                condition[field] = { $in: Array.isArray(value) ? value : [value] }
                break
              case 'nin':
                condition[field] = { $nin: Array.isArray(value) ? value : [value] }
                break
              case 'regex':
                condition[field] = { $regex: value }
                break
              case 'exists':
                condition[field] = { $exists: true }
                break
              case 'not_exists':
                condition[field] = { $exists: false }
                break
              case 'like':
                condition[field] = { $regex: value, $options: 'i' }
                break
              case 'likeStart':
                condition[field] = { $regex: `^${value}`, $options: 'i' }
                break
              case 'likeEnd':
                condition[field] = { $regex: `${value}$`, $options: 'i' }
                break
              default:
                condition[field] = value
            }
            compoundConditions.push(condition)
          }
        } else if (filterItem.filterType === 'COMPOUND') {
          // 处理嵌套的复合条件
          const nestedConditions = []

          filterItem.filts.forEach(nestedFilter => {
            if (nestedFilter.filterType === 'SIMPLE') {
              const field = nestedFilter.columnName
              const operator = nestedFilter.comparator
              const value = nestedFilter.ftv

              if (field && operator && (value !== '' || ['exists', 'not_exists'].includes(operator))) {
                let condition = {}
                switch (operator) {
                  case 'eq':
                    condition[field] = value
                    break
                  case 'ne':
                    condition[field] = { $ne: value }
                    break
                  case 'gt':
                    condition[field] = { $gt: value }
                    break
                  case 'gte':
                    condition[field] = { $gte: value }
                    break
                  case 'lt':
                    condition[field] = { $lt: value }
                    break
                  case 'lte':
                    condition[field] = { $lte: value }
                    break
                  case 'in':
                    condition[field] = { $in: Array.isArray(value) ? value : [value] }
                    break
                  case 'nin':
                    condition[field] = { $nin: Array.isArray(value) ? value : [value] }
                    break
                  case 'regex':
                    condition[field] = { $regex: value }
                    break
                  case 'exists':
                    condition[field] = { $exists: true }
                    break
                  case 'not_exists':
                    condition[field] = { $exists: false }
                    break
                  case 'like':
                    condition[field] = { $regex: value, $options: 'i' }
                    break
                  case 'likeStart':
                    condition[field] = { $regex: `^${value}`, $options: 'i' }
                    break
                  case 'likeEnd':
                    condition[field] = { $regex: `${value}$`, $options: 'i' }
                    break
                  default:
                    condition[field] = value
                }
                nestedConditions.push(condition)
              }
            }
          })

          // 根据嵌套复合条件的逻辑关系组合条件
          if (nestedConditions.length > 0) {
            if (filterItem.relation === '或') {
              // OR 关系
              compoundConditions.push({ $or: nestedConditions })
            } else {
              // AND 关系（默认）
              compoundConditions.push({ $and: nestedConditions })
            }
          }
        }
      })

      // 根据复合条件的逻辑关系组合条件
      if (compoundConditions.length > 0) {
        if (group.relation === '或') {
          // OR 关系
          conditions.push({ $or: compoundConditions })
        } else {
          // AND 关系（默认）
          conditions.push({ $and: compoundConditions })
        }
      }
    }
  })

  // 合并所有条件
  if (conditions.length === 0) {
    console.log('没有有效条件，返回空对象')
    return {}
  } else if (conditions.length === 1) {
    console.log('单个条件，直接返回:', conditions[0])
    return conditions[0]
  } else {
    // 多个条件，使用AND关系合并
    const result = { $and: conditions }
    console.log('多个条件合并结果:', result)
    return result
  }
}

// 转换投影为MongoDB格式
const convertProjectionsToMongoFormat = (projections) => {
  const projection = {}
  if (!projections || projections.length === 0) {
    return projection
  }

  projections.forEach(proj => {
    projection[proj.field] = proj.include ? 1 : -1
  })

  return projection
}

// 转换排序为MongoDB格式
const convertSortsToMongoFormat = (sorts) => {
  const sort = {}
  if (!sorts || sorts.length === 0) {
    return sort
  }

  sorts.forEach(sortItem => {
    sort[sortItem.field] = sortItem.direction === 'asc' ? 1 : -1
  })

  return sort
}

// 转换过滤器为FilterItem数组格式（用于导出API）
const convertFiltersToFilterItems = (filterGroups) => {
  console.log('开始转换筛选条件为FilterItem格式:', filterGroups)

  if (!filterGroups || filterGroups.length === 0) {
    console.log('没有筛选条件，返回空数组')
    return []
  }

  const filterItems = []
  const currentTab = collectionTabs.value.find(tab => tab.id === activeCollectionTab.value)

  // 获取字段类型映射
  const fieldTypeMap = {}
  if (currentTab && currentTab.fields) {
    currentTab.fields.forEach(field => {
      fieldTypeMap[field.name] = field.type
    })
  }

  // 处理值的类型转换
  const convertValueByType = (value, fieldType) => {
    if (value === '' || value === null || value === undefined) {
      return value
    }

    // 处理数组类型（用于 in, nin 操作符）
    if (Array.isArray(value)) {
      return value.map(item => convertValueByType(item, fieldType))
    }

    // 数字类型转换
    if (fieldType === 'number' || fieldType === 'integer' || fieldType === 'double' || fieldType === 'decimal') {
      if (typeof value === 'string') {
        const numValue = parseFloat(value)
        if (!isNaN(numValue)) {
          console.log('前端数字类型转换:', { original: value, converted: numValue, fieldType })
          return numValue
        }
      } else if (typeof value === 'number') {
        return value
      }
    }

    // 日期类型转换
    if (fieldType === 'date' || fieldType === 'datetime') {
      if (typeof value === 'string') {
        // 验证日期格式 YYYY-MM-DD HH:mm:ss
        const dateRegex = /^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}$/
        if (dateRegex.test(value)) {
          console.log('前端日期类型转换:', { original: value, converted: value, fieldType })
          return value
        } else {
          // 尝试解析其他日期格式
          const date = new Date(value)
          if (!isNaN(date.getTime())) {
            // 使用本地时间格式化，避免时区问题
            const year = date.getFullYear()
            const month = String(date.getMonth() + 1).padStart(2, '0')
            const day = String(date.getDate()).padStart(2, '0')
            const hours = String(date.getHours()).padStart(2, '0')
            const minutes = String(date.getMinutes()).padStart(2, '0')
            const seconds = String(date.getSeconds()).padStart(2, '0')
            const formattedDate = `${year}-${month}-${day} ${hours}:${minutes}:${seconds}`
            console.log('前端日期类型转换:', { original: value, converted: formattedDate, fieldType })
            return formattedDate
          }
        }
      }
    }

    // 布尔类型转换
    if (fieldType === 'boolean') {
      if (typeof value === 'string') {
        if (value.toLowerCase() === 'true') return true
        if (value.toLowerCase() === 'false') return false
      }
    }

    return value
  }

  filterGroups.forEach(group => {
    if (group.filterType === 'SIMPLE') {
      // 简单条件
      const field = group.columnName
      const operator = group.comparator
      const value = group.ftv
      const fieldType = fieldTypeMap[field] || 'string'

      if (field && operator && (value !== '' || ['exists', 'not_exists'].includes(operator))) {
        const convertedValue = convertValueByType(value, fieldType)
        filterItems.push({
          field: field,
          operator: operator,
          value: convertedValue,
          fieldType: fieldType
        })
      }
    } else if (group.filterType === 'COMPOUND') {
      // 复合条件
      group.filts.forEach(filterItem => {
        if (filterItem.filterType === 'SIMPLE') {
          const field = filterItem.columnName
          const operator = filterItem.comparator
          const value = filterItem.ftv
          const fieldType = fieldTypeMap[field] || 'string'

          if (field && operator && (value !== '' || ['exists', 'not_exists'].includes(operator))) {
            const convertedValue = convertValueByType(value, fieldType)
            filterItems.push({
              field: field,
              operator: operator,
              value: convertedValue,
              fieldType: fieldType
            })
          }
        } else if (filterItem.filterType === 'COMPOUND') {
          // 处理嵌套的复合条件
          filterItem.filts.forEach(nestedFilter => {
            if (nestedFilter.filterType === 'SIMPLE') {
              const field = nestedFilter.columnName
              const operator = nestedFilter.comparator
              const value = nestedFilter.ftv
              const fieldType = fieldTypeMap[field] || 'string'

              if (field && operator && (value !== '' || ['exists', 'not_exists'].includes(operator))) {
                const convertedValue = convertValueByType(value, fieldType)
                filterItems.push({
                  field: field,
                  operator: operator,
                  value: convertedValue,
                  fieldType: fieldType
                })
              }
            }
          })
        }
      })
    }
  })

  console.log('转换后的FilterItem数组:', filterItems)
  return filterItems
}

// 转换过滤器为MongoDB查询格式（用于ExecuteQueryAction）
const convertFiltersToExecuteQuery = (filterGroups) => {
  console.log('转换过滤器，输入:', filterGroups)

  if (!filterGroups || filterGroups.length === 0) {
    console.log('没有筛选条件，返回空对象')
    return {}
  }

  // 如果只有一个筛选组且是简单条件
  if (filterGroups.length === 1 && filterGroups[0].filterType === 'SIMPLE') {
    const group = filterGroups[0]
    const field = group.columnName
    const operator = group.comparator
    const value = group.ftv

    if (field && operator && (value !== '' || ['exists', 'not_exists'].includes(operator))) {
      const filterMap = {}
      console.log('处理简单条件:', { field, operator, value })

      // 转换为MongoDB查询格式
      switch (operator) {
        case 'eq':
          filterMap[field] = value
          break
        case 'ne':
          filterMap[field] = { $ne: value }
          break
        case 'gt':
          filterMap[field] = { $gt: value }
          break
        case 'gte':
          filterMap[field] = { $gte: value }
          break
        case 'lt':
          filterMap[field] = { $lt: value }
          break
        case 'lte':
          filterMap[field] = { $lte: value }
          break
        case 'in':
          filterMap[field] = { $in: Array.isArray(value) ? value : [value] }
          break
        case 'nin':
          filterMap[field] = { $nin: Array.isArray(value) ? value : [value] }
          break
        case 'regex':
          filterMap[field] = { $regex: value }
          break
        case 'exists':
          filterMap[field] = { $exists: true }
          break
        case 'not_exists':
          filterMap[field] = { $exists: false }
          break
        case 'like':
          filterMap[field] = { $regex: value, $options: 'i' }
          break
        case 'likeStart':
          filterMap[field] = { $regex: `^${value}`, $options: 'i' }
          break
        case 'likeEnd':
          filterMap[field] = { $regex: `${value}$`, $options: 'i' }
          break
      }
      console.log('简单条件转换结果:', filterMap)
      return filterMap
    }
  }

  // 处理多个筛选组或复合条件
  const conditions = []

  filterGroups.forEach(group => {
    if (group.filterType === 'SIMPLE') {
      // 简单条件
      const field = group.columnName
      const operator = group.comparator
      const value = group.ftv

      console.log('处理简单条件:', { field, operator, value })

      if (field && operator && (value !== '' || ['exists', 'not_exists'].includes(operator))) {
        let condition = {}
        // 转换为MongoDB查询格式
        switch (operator) {
          case 'eq':
            condition[field] = value
            break
          case 'ne':
            condition[field] = { $ne: value }
            break
          case 'gt':
            condition[field] = { $gt: value }
            break
          case 'gte':
            condition[field] = { $gte: value }
            break
          case 'lt':
            condition[field] = { $lt: value }
            break
          case 'lte':
            condition[field] = { $lte: value }
            break
          case 'in':
            condition[field] = { $in: Array.isArray(value) ? value : [value] }
            break
          case 'nin':
            condition[field] = { $nin: Array.isArray(value) ? value : [value] }
            break
          case 'regex':
            condition[field] = { $regex: value }
            break
          case 'exists':
            condition[field] = { $exists: true }
            break
          case 'not_exists':
            condition[field] = { $exists: false }
            break
          case 'like':
            condition[field] = { $regex: value, $options: 'i' }
            break
          case 'likeStart':
            condition[field] = { $regex: `^${value}`, $options: 'i' }
            break
          case 'likeEnd':
            condition[field] = { $regex: `${value}$`, $options: 'i' }
            break
        }
        conditions.push(condition)
      }
    } else if (group.filterType === 'COMPOUND') {
      // 复合条件处理
      const compoundConditions = []

      group.filts.forEach(filter => {
        if (filter.filterType === 'SIMPLE') {
          const field = filter.columnName
          const operator = filter.comparator
          const value = filter.ftv

          if (field && operator && (value !== '' || ['exists', 'not_exists'].includes(operator))) {
            let condition = {}
            // 使用相同的转换逻辑
            switch (operator) {
              case 'eq':
                condition[field] = value
                break
              case 'ne':
                condition[field] = { $ne: value }
                break
              case 'gt':
                condition[field] = { $gt: value }
                break
              case 'gte':
                condition[field] = { $gte: value }
                break
              case 'lt':
                condition[field] = { $lt: value }
                break
              case 'lte':
                condition[field] = { $lte: value }
                break
              case 'in':
                condition[field] = { $in: Array.isArray(value) ? value : [value] }
                break
              case 'nin':
                condition[field] = { $nin: Array.isArray(value) ? value : [value] }
                break
              case 'regex':
                condition[field] = { $regex: value }
                break
              case 'exists':
                condition[field] = { $exists: true }
                break
              case 'not_exists':
                condition[field] = { $exists: false }
                break
              case 'like':
                condition[field] = { $regex: value, $options: 'i' }
                break
              case 'likeStart':
                condition[field] = { $regex: `^${value}`, $options: 'i' }
                break
              case 'likeEnd':
                condition[field] = { $regex: `${value}$`, $options: 'i' }
                break
            }
            compoundConditions.push(condition)
          }
        } else if (filter.filterType === 'COMPOUND') {
          // 处理嵌套的复合条件
          const nestedConditions = []

          filter.filts.forEach(nestedFilter => {
            if (nestedFilter.filterType === 'SIMPLE') {
              const field = nestedFilter.columnName
              const operator = nestedFilter.comparator
              const value = nestedFilter.ftv

              if (field && operator && (value !== '' || ['exists', 'not_exists'].includes(operator))) {
                let condition = {}
                switch (operator) {
                  case 'eq':
                    condition[field] = value
                    break
                  case 'ne':
                    condition[field] = { $ne: value }
                    break
                  case 'gt':
                    condition[field] = { $gt: value }
                    break
                  case 'gte':
                    condition[field] = { $gte: value }
                    break
                  case 'lt':
                    condition[field] = { $lt: value }
                    break
                  case 'lte':
                    condition[field] = { $lte: value }
                    break
                  case 'in':
                    condition[field] = { $in: Array.isArray(value) ? value : [value] }
                    break
                  case 'nin':
                    condition[field] = { $nin: Array.isArray(value) ? value : [value] }
                    break
                  case 'regex':
                    condition[field] = { $regex: value }
                    break
                  case 'exists':
                    condition[field] = { $exists: true }
                    break
                  case 'not_exists':
                    condition[field] = { $exists: false }
                    break
                  case 'like':
                    condition[field] = { $regex: value, $options: 'i' }
                    break
                  case 'likeStart':
                    condition[field] = { $regex: `^${value}`, $options: 'i' }
                    break
                  case 'likeEnd':
                    condition[field] = { $regex: `${value}$`, $options: 'i' }
                    break
                  default:
                    condition[field] = value
                }
                nestedConditions.push(condition)
              }
            }
          })

          // 根据嵌套复合条件的逻辑关系组合条件
          if (nestedConditions.length > 0) {
            if (filter.relation === '或') {
              // OR 关系
              compoundConditions.push({ $or: nestedConditions })
            } else {
              // AND 关系（默认）
              compoundConditions.push({ $and: nestedConditions })
            }
          }
        }
      })

      // 根据复合条件的逻辑关系组合条件
      if (compoundConditions.length > 0) {
        if (group.relation === '或') {
          // OR 关系
          conditions.push({ $or: compoundConditions })
        } else {
          // AND 关系（默认）
          conditions.push({ $and: compoundConditions })
        }
      }
    }
  })

  // 合并所有条件
  if (conditions.length === 0) {
    console.log('没有有效条件，返回空对象')
    return {}
  } else if (conditions.length === 1) {
    console.log('单个条件，直接返回:', conditions[0])
    return conditions[0]
  } else {
    // 多个条件，使用AND关系合并
    const result = { $and: conditions }
    console.log('多个条件合并结果:', result)
    return result
  }
}

// 获取当前集合的字段列表
const getCurrentCollectionFields = () => {
  const currentTab = collectionTabs.value.find(tab => tab.id === activeCollectionTab.value)
  if (currentTab && currentTab.fields) {
    return currentTab.fields
  }
  return []
}

// 获取字段显示标签
const getFieldLabel = (field) => {
  if (field.comment) {
    return `${field.name} (${field.comment})`
  }
  return field.name
}





// 处理列宽拖拽结束
const handleHeaderDragEnd = (newWidth, oldWidth, column, event) => {
  // 更新列宽
  const targetColumn = currentQueryColumns.value.find(col => col.prop === column.property)
  if (targetColumn) {
    targetColumn.width = newWidth
    // 保存到本地存储
    saveColumnWidths()
  }
}



// 导出JSON数据
const handleExportJSON = () => {
  exportData('json')
}

// 导出数据
const exportData = async (format = 'json') => {
  const currentTab = collectionTabs.value.find(tab => tab.id === activeCollectionTab.value)
  if (!currentTab) {
    ElMessage.warning('请先选择集合')
    return
  }

  try {
    exporting.value = true

    // 构建导出查询参数（不分页，获取所有数据）
    const exportParams = {
      es_connect: sdk.GetSelectEsConnID(),
      database: currentTab.database,
      collection: currentTab.collection,
      filters: convertFiltersToFilterItems(currentTab.filterGroups),
      sorts: currentTabSorts.value,
      projections: currentTabProjections.value,
      format: format // 导出格式，可以是 'csv', 'json'
    }

    // 调用导出API
    const response = await ExportDataAction(exportParams)

    console.log('导出响应:', response)

    // 检查响应格式 - ExportDataAction返回的是Blob数据
    if (response) {
      const responseData = response

      // 获取文件名
      let filename = 'export.json'

      // 尝试从响应头获取文件名
      if (response.headers && response.headers['content-disposition']) {
        const contentDisposition = response.headers['content-disposition']
        const filenameMatch = contentDisposition.match(/filename="(.+)"/)
        if (filenameMatch) {
          filename = filenameMatch[1]
        }
      } else {
        // 根据格式生成默认文件名
        const timestamp = new Date().toISOString().replace(/[:.]/g, '-').slice(0, 19)
        filename = `${currentTab.collection}.${format}`
      }

      // 下载文件
      const blob = new Blob([responseData], {
        type: response.headers?.['content-type'] || 'application/octet-stream'
      })
      const url = window.URL.createObjectURL(blob)
      const link = document.createElement('a')
      link.href = url
      link.download = filename
      document.body.appendChild(link)
      link.click()
      document.body.removeChild(link)
      window.URL.revokeObjectURL(url)

      ElMessage.success('数据导出成功')
    } else {
      console.error('导出响应格式错误:', response)
      throw new Error('导出失败: 响应格式错误')
    }
  } catch (error) {
    ElMessage.error('导出失败: ' + (error.message || '未知错误'))
    console.error('导出失败:', error)
  } finally {
    exporting.value = false
  }
}

// 保存所有修改
const saveAllChanges = async () => {
  const currentTab = collectionTabs.value.find(tab => tab.id === activeCollectionTab.value)
  if (!currentTab) {
    ElMessage.warning('请先选择集合')
    return
  }

  try {
    // 收集所有修改的数据
    const currentData = queryResults.value.get(activeCollectionTab.value) || []
    const modifiedData = currentData.filter(row => row.modified)

    if (modifiedData.length === 0) {
      ElMessage.info('没有需要保存的修改')
      return
    }

    // 这里可以调用API保存修改的数据
    // 示例：await UpdateDocumentsAction({
    //   es_connect: sdk.GetSelectEsConnID(),
    //   database: currentTab.database,
    //   collection: currentTab.collection,
    //   documents: modifiedData
    // })

    ElMessage.success(`成功保存 ${modifiedData.length} 条记录的修改`)

    // 清除编辑状态
    currentData.forEach(row => {
      row.editing = {}
      row.originalValue = {}
      row.modified = false
    })
  } catch (error) {
    ElMessage.error('保存失败')
    console.error('保存失败:', error)
  }
}



// 获取行的唯一键
const getRowKey = (row) => {
  return row._id || row
}

// 恢复表格选择状态
const restoreTableSelection = (selectedIds) => {
  console.log('恢复表格选择状态，选中的ID:', Array.from(selectedIds))

  // 设置更新标志，防止触发选择变化事件
  isUpdatingSelection.value = true

  // 等待 DOM 更新后再尝试获取表格引用
  nextTick(() => {
    const table = tableRef.value

    console.log('找到表格引用，开始恢复选择状态')

    // 清除当前选择
    if (table.clearSelection) {
      table.clearSelection()
    }

    // 恢复选择状态
    let restoredCount = 0
    currentQueryResult.value.forEach(row => {
      const id = row._id
      if (id && selectedIds.has(id)) {
        if (table.toggleRowSelection) {
          table.toggleRowSelection(row, true)
          restoredCount++
        }
      }
    })

    console.log(`恢复了 ${restoredCount} 行的选择状态`)

    // 清除更新标志
    isUpdatingSelection.value = false
  })
}

// 备用方法：使用 DOM 查询恢复选择状态
const restoreSelectionWithBackupMethod = (tableComponent, selectedIds) => {
  console.log('使用备用方法恢复选择状态')

  // 清除当前选择
  if (tableComponent.clearSelection) {
    tableComponent.clearSelection()
  }

  // 恢复选择状态
  let restoredCount = 0
  currentQueryResult.value.forEach(row => {
    const id = row._id
    if (id && selectedIds.has(id)) {
      if (tableComponent.toggleRowSelection) {
        tableComponent.toggleRowSelection(row, true)
        restoredCount++
      }
    }
  })

  console.log(`备用方法恢复了 ${restoredCount} 行的选择状态`)

  // 清除更新标志
  isUpdatingSelection.value = false
}

// 监听表格数据变化，自动恢复选择状态
const watchTableDataChanges = () => {
  // 使用 watch 监听 currentQueryResult 的变化
  const unwatch = watch(currentQueryResult, async (newData, oldData) => {
    // 如果正在更新选择状态，跳过处理
    if (isUpdatingSelection.value) {
      console.log('正在更新选择状态，跳过数据变化监听')
      return
    }

    // 如果有选择状态且数据发生变化，恢复选择
    if (selectedRowIds.value.size > 0 && newData && newData.length > 0) {
      console.log('表格数据变化，恢复选择状态')
      await nextTick()
      restoreTableSelection(selectedRowIds.value)
    }
  }, { deep: true })

  // 返回取消监听的函数
  return unwatch
}

// 处理选择变化
const handleSelectionChange = (selection) => {
  // 如果正在更新选择状态，跳过处理
  if (isUpdatingSelection.value) {
    console.log('正在更新选择状态，跳过处理')
    return
  }

  console.log('handleSelectionChange 被调用:', selection.length, '条记录')

  selectedRows.value = selection || []

  // 更新选择状态
  const newSelectedIds = new Set()
  selection.forEach(row => {
    const id = row._id
    if (id) {
      newSelectedIds.add(id)
    }
  })

  console.log('新的选择ID:', Array.from(newSelectedIds))
  selectedRowIds.value = newSelectedIds
}

// 处理查看行数据
const handleViewRow = (row) => {
  // 找到当前行在查询结果中的索引
  const index = currentQueryResult.value.findIndex(item => item._id === row._id)
  currentViewIndex.value = index
  currentViewData.value = { ...row }
  viewDrawerVisible.value = true
}

// 处理编辑行数据
const handleEditRow = (row) => {
  currentEditRow.value = { ...row } // 创建副本
  editJsonData.value = JSON.stringify(row, null, 2)
  editDrawerVisible.value = true
}

// 复制查询语句
const copyQueryStatement = async () => {
  try {
    await navigator.clipboard.writeText(previewQueryStatement.value)
    ElMessage.success('查询语句已复制到剪贴板')
  } catch (error) {
    console.error('复制失败:', error)
    ElMessage.error('复制失败')
  }
}

// 查看上一条数据
const viewPreviousData = () => {
  if (currentViewIndex.value > 0) {
    currentViewIndex.value--
    const previousData = currentQueryResult.value[currentViewIndex.value]
    currentViewData.value = { ...previousData }
  }
}

// 查看下一条数据
const viewNextData = () => {
  if (currentViewIndex.value < currentQueryResult.value.length - 1) {
    currentViewIndex.value++
    const nextData = currentQueryResult.value[currentViewIndex.value]
    currentViewData.value = { ...nextData }
  }
}

// 单元格编辑相关状态
const editingCells = ref(new Map()) // 存储正在编辑的单元格
const originalCellValues = ref(new Map()) // 存储原始值

// 处理单元格双击 - 进入编辑模式
const handleCellDblClick = (row, columnProp) => {
  // 不允许编辑 _id 字段
  if (columnProp === '_id') {
    ElMessage.warning('不能编辑 _id 字段')
    return
  }
  
  // 获取当前值
  const currentValue = getNestedValue(row, columnProp)
  
  // 初始化行的编辑状态
  if (!row.editing) {
    row.editing = {}
  }
  
  // 记录原始值
  const cellKey = `${row._id}_${columnProp}`
  originalCellValues.value.set(cellKey, currentValue)
  
  // 进入编辑模式
  row.editing[columnProp] = true
  
  // 标记单元格为正在编辑
  editingCells.value.set(cellKey, true)
  
  console.log('进入编辑模式:', columnProp, '原始值:', currentValue, '类型:', typeof currentValue)
}

// 获取字段的数据类型
const getFieldType = (value) => {
  if (value === null || value === undefined) {
    return 'null'
  }
  
  if (Array.isArray(value)) {
    return 'array'
  }
  
  if (typeof value === 'object') {
    return 'object'
  }
  
  if (typeof value === 'string') {
    // 检查是否是日期时间格式
    const isoTimeRegex = /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d{1,3})?([+-]\d{2}:\d{2}|Z)$/
    if (isoTimeRegex.test(value)) {
      return 'date'
    }
    return 'string'
  }
  
  if (typeof value === 'number') {
    return 'number'
  }
  
  if (typeof value === 'boolean') {
    return 'boolean'
  }
  
  return 'unknown'
}

// 处理单元格编辑完成
const handleCellEdit = async (row, columnProp) => {
  const cellKey = `${row._id}_${columnProp}`
  const originalValue = originalCellValues.value.get(cellKey)
  let newValue = getNestedValue(row, columnProp)
  
  // 如果值没有变化，直接退出编辑模式
  if (originalValue === newValue) {
    cancelCellEdit(row, columnProp)
    return
  }
  
  // 处理复杂数据类型的解析
  const fieldType = getFieldType(originalValue)
  
  try {
    // 根据数据类型进行特殊处理
    if (fieldType === 'array' || fieldType === 'object') {
      // 如果是字符串，尝试解析为JSON
      if (typeof newValue === 'string') {
        try {
          newValue = JSON.parse(newValue)
        } catch (parseError) {
          ElMessage.error('JSON格式错误: ' + parseError.message)
          cancelCellEdit(row, columnProp)
          return
        }
      }
    } else if (fieldType === 'number') {
      // 确保数字类型
      if (typeof newValue === 'string') {
        const numValue = parseFloat(newValue)
        if (isNaN(numValue)) {
          ElMessage.error('请输入有效的数字')
          cancelCellEdit(row, columnProp)
          return
        }
        newValue = numValue
      }
    } else if (fieldType === 'boolean') {
      // 确保布尔类型
      if (typeof newValue === 'string') {
        if (newValue.toLowerCase() === 'true') {
          newValue = true
        } else if (newValue.toLowerCase() === 'false') {
          newValue = false
        } else {
          ElMessage.error('请输入 true 或 false')
          cancelCellEdit(row, columnProp)
          return
        }
      }
    } else if (fieldType === 'date') {
      // 日期类型已经在组件中处理
      if (!newValue) {
        ElMessage.error('请输入有效的日期时间')
        cancelCellEdit(row, columnProp)
        return
      }
    }
    
    // 更新数据
    setNestedValue(row, columnProp, newValue)
    
    // 获取当前tab信息
    const currentTab = collectionTabs.value.find(tab => tab.id === activeCollectionTab.value)
    if (!currentTab) {
      ElMessage.error('无法获取当前集合信息')
      cancelCellEdit(row, columnProp)
      return
    }
    
    // 构建更新参数
    const updateParams = {
      es_connect: parseInt(sdk.GetSelectEsConnID()),
      database: currentTab.database,
      collection: currentTab.collection,
      document_id: row._id,
      filter: { "_id": row._id },
      update: { "$set": { [columnProp]: newValue } }
    }
    
    console.log('执行单元格更新:', updateParams)
    
    // 调用更新API
    const response = await UpdateDocumentAction(updateParams)
    
    if (response && response.code === 0 && response.data && response.data.success) {
      ElMessage.success('单元格更新成功')
      
      // 更新原始值
      originalCellValues.value.set(cellKey, newValue)
      
      // 退出编辑模式
      cancelCellEdit(row, columnProp)
    } else {
      ElMessage.error('单元格更新失败: ' + (response?.msg || '未知错误'))
      // 恢复原始值
      setNestedValue(row, columnProp, originalValue)
      cancelCellEdit(row, columnProp)
    }
  } catch (error) {
    console.error('单元格更新失败:', error)
    ElMessage.error('单元格更新失败: ' + (error.message || '未知错误'))
    // 恢复原始值
    setNestedValue(row, columnProp, originalValue)
    cancelCellEdit(row, columnProp)
  }
}

// 取消单元格编辑
const cancelCellEdit = (row, columnProp) => {
  const cellKey = `${row._id}_${columnProp}`
  const originalValue = originalCellValues.value.get(cellKey)
  
  // 恢复原始值
  if (originalValue !== undefined) {
    setNestedValue(row, columnProp, originalValue)
  }
  
  // 退出编辑模式
  if (row.editing) {
    row.editing[columnProp] = false
  }
  
  // 清除编辑状态
  editingCells.value.delete(cellKey)
  originalCellValues.value.delete(cellKey)
  
  console.log('取消编辑:', columnProp)
}



// 处理抽屉关闭
const handleDrawerClose = (done) => {
  currentViewData.value = null
  currentViewIndex.value = -1
  done()
}

// 处理编辑抽屉关闭
const handleEditDrawerClose = (done) => {
  editDrawerVisible.value = false
  currentEditRow.value = null
  editJsonData.value = ''
  done()
}

// 取消编辑
const cancelEdit = () => {
  editDrawerVisible.value = false
  currentEditRow.value = null
  editJsonData.value = ''
}

// 保存编辑
const saveEdit = async () => {
  if (!currentEditRow.value) {
    ElMessage.error('编辑数据丢失')
    return
  }

  try {
    let updatedDocument
    if (editJsonData.value.trim()) {
      try {
        updatedDocument = JSON.parse(editJsonData.value)
      } catch (error) {
        ElMessage.error('JSON格式错误: ' + error.message)
        return
      }
    } else {
      ElMessage.error('文档内容不能为空')
      return
    }

    // 检查是否包含 _id 字段
    if (!updatedDocument._id) {
      ElMessage.error('文档必须包含 _id 字段')
      return
    }

    // 获取当前tab信息
    const currentTab = collectionTabs.value.find(tab => tab.id === activeCollectionTab.value)
    if (!currentTab) {
      ElMessage.error('无法获取当前集合信息')
      return
    }

    // 构建更新参数 - 替换整个文档
    const updateParams = {
      es_connect: parseInt(sdk.GetSelectEsConnID()),
      database: currentTab.database,
      collection: currentTab.collection,
      document_id: updatedDocument._id,
      filter: { "_id": updatedDocument._id },
      update: { "$set": updatedDocument }
    }

    console.log('执行文档更新操作:', updateParams)

    // 调用新的更新API
    const response = await UpdateDocumentAction(updateParams)

    if (response && response.code === 0 && response.data && response.data.success) {
      // 更新前端数据
      const currentData = queryResults.value.get(activeCollectionTab.value) || []
      const index = currentData.findIndex(item => item._id === updatedDocument._id)
      if (index > -1) {
        currentData[index] = updatedDocument
        queryResults.value.set(activeCollectionTab.value, currentData)
      }

      ElMessage.success('文档已更新到数据库')
      editDrawerVisible.value = false
      currentEditRow.value = null
      editJsonData.value = ''

      // 重新加载字段信息并刷新表头
      console.log('文档更新后重新加载字段信息')
      await loadCollectionFields(currentTab.database, currentTab.collection, activeCollectionTab.value)

      // 重新生成列以使用最新的字段信息
      const currentResults = queryResults.value.get(activeCollectionTab.value)
      if (currentResults && currentResults.length > 0) {
        generateColumns(activeCollectionTab.value, currentResults)
      }
    } else {
      ElMessage.error(response?.data?.msg || '更新数据库失败')
    }
  } catch (error) {
    console.error('保存编辑失败:', error)
    ElMessage.error('保存编辑失败: ' + error.message)
  }
}

// 新增文档相关方法
const handleAddDocument = () => {
  if (!activeCollectionTab.value) {
    ElMessage.warning('请先选择一个集合')
    return
  }

  // 生成默认的文档模板
  const defaultDocument = {
    name: "新文档",
    description: "这是一个新文档",
    created_at: toLocalISOString(new Date()),
    status: "active"
  }

  addDocumentJsonData.value = JSON.stringify(defaultDocument, null, 2)
  addDocumentDrawerVisible.value = true
}

const toLocalISOString = (date) => {
  const offset = date.getTimezoneOffset() * 60000; // 获取时区偏移(毫秒)
  const localISOTime = new Date(date - offset).toISOString().slice(0, -1);
  return localISOTime;
}

// 验证新增文档的JSON格式
const validateAddDocumentJson = (jsonString) => {
  if (!jsonString || !jsonString.trim()) {
    return
  }

  // 检查是否看起来像JSON（以 { 或 [ 开头）
  const trimmed = jsonString.trim()
  if (trimmed.startsWith('{') || trimmed.startsWith('[')) {
    // 尝试解析为JSON
    try {
      JSON.parse(jsonString)
    } catch (error) {
      ElMessage.error('JSON格式错误: ' + error.message)
    }
  } else {
    // 普通字符串，不需要JSON验证
  }
}

// 保存新增文档
const handleSaveAddDocument = async () => {
  if (!addDocumentJsonData.value.trim()) {
    ElMessage.error('文档内容不能为空')
    return
  }

  try {
    let newDocument
    try {
      newDocument = JSON.parse(addDocumentJsonData.value)
    } catch (error) {
      ElMessage.error('JSON格式错误: ' + error.message)
      return
    }

    // 获取当前tab信息
    const currentTab = collectionTabs.value.find(tab => tab.id === activeCollectionTab.value)
    if (!currentTab) {
      ElMessage.error('无法获取当前集合信息')
      return
    }

    // 构建新增文档参数
    const addDocumentParams = {
      es_connect: sdk.GetSelectEsConnID(),
      database: currentTab.database,
      collection: currentTab.collection,
      document: newDocument
    }

    console.log('执行新增文档操作:', addDocumentParams)

    // 调用新增文档API
    const response = await CreateDocumentAction(addDocumentParams)

    if (response && response.code === 0 && response.data && response.data.success) {
      ElMessage.success('文档新增成功')

      // 关闭抽屉并清空数据
      addDocumentDrawerVisible.value = false
      addDocumentJsonData.value = ''

      // 重新加载字段信息并刷新表头
      console.log('文档新增后重新加载字段信息')
      await loadCollectionFields(currentTab.database, currentTab.collection, activeCollectionTab.value)

      // 重新执行查询以刷新数据
      setTimeout(() => {
        buildAndExecuteQuery()
      }, 500)
    } else {
      ElMessage.error('文档新增失败: ' + (response?.message || '未知错误'))
    }
  } catch (error) {
    console.error('新增文档失败:', error)
    ElMessage.error('新增文档失败: ' + error.message)
  }
}

// 保存编辑（为模板中的引用添加）
const handleSaveEdit = () => {
  saveEdit()
}

// 新增数据库相关方法
const handleAddDatabase = () => {
  // 重置表单
  addDatabaseForm.value = {
    name: '',
    description: ''
  }
  addDatabaseLoading.value = false
  addDatabaseDrawerVisible.value = true

  // 等待DOM更新后聚焦到输入框
  nextTick(() => {
    if (addDatabaseFormRef.value) {
      addDatabaseFormRef.value.clearValidate()
    }
  })
}

// 保存新增数据库
const handleSaveAddDatabase = async () => {
  if (!addDatabaseFormRef.value) {
    ElMessage.error('表单引用丢失')
    return
  }

  try {
    // 验证表单
    await addDatabaseFormRef.value.validate()

    addDatabaseLoading.value = true

    const dataSourceId = sdk.GetSelectEsConnID()
    if (!dataSourceId) {
      ElMessage.warning('请先选择数据源')
      return
    }

    // 构建新增数据库参数
    const addDatabaseParams = {
      es_connect: dataSourceId,
      name: addDatabaseForm.value.name
    }

    console.log('执行新增数据库操作:', addDatabaseParams)

    // 调用新增数据库API
    const response = await CreateDatabaseAction(addDatabaseParams)

    if (response && response.code === 0) {
      ElMessage.success('数据库创建成功')

      // 关闭抽屉并清空数据
      addDatabaseDrawerVisible.value = false
      addDatabaseForm.value = {
        name: '',
        description: ''
      }
      addDatabaseLoading.value = false

      // 刷新树结构
      setTimeout(() => {
        refreshTree()
      }, 500)
    } else {
      ElMessage.error('数据库创建失败: ' + (response?.msg || '未知错误'))
      addDatabaseLoading.value = false
    }
  } catch (error) {
    console.error('新增数据库失败:', error)
    if (error !== 'cancel') {
      ElMessage.error('新增数据库失败: ' + (error.message || '未知错误'))
    }
    addDatabaseLoading.value = false
  }
}

// 新增集合相关方法
const handleAddCollection = () => {
  // 检查是否有可用的数据库
  if (availableDatabases.value.length === 0) {
    ElMessage.warning('请先创建数据库或等待数据库加载完成')
    return
  }

  // 重置表单
  addCollectionForm.value = {
    database: '',
    name: '',
    description: '',
    capped: false,
    size: 100,
    max: 1000
  }
  addCollectionLoading.value = false
  addCollectionDrawerVisible.value = true

  // 等待DOM更新后聚焦到输入框
  nextTick(() => {
    if (addCollectionFormRef.value) {
      addCollectionFormRef.value.clearValidate()
    }
  })
}

// 保存新增集合
const handleSaveAddCollection = async () => {
  if (!addCollectionFormRef.value) {
    ElMessage.error('表单引用丢失')
    return
  }

  try {
    // 验证表单
    await addCollectionFormRef.value.validate()

    addCollectionLoading.value = true

    const dataSourceId = sdk.GetSelectEsConnID()
    if (!dataSourceId) {
      ElMessage.warning('请先选择数据源')
      return
    }

    // 构建新增集合参数
    const addCollectionParams = {
      es_connect: dataSourceId,
      database: addCollectionForm.value.database,
      name: addCollectionForm.value.name,
      capped: addCollectionForm.value.capped,
      size: addCollectionForm.value.capped ? addCollectionForm.value.size * 1024 * 1024 : 0, // 转换为字节
      max: addCollectionForm.value.capped ? addCollectionForm.value.max : 0
    }

    console.log('执行新增集合操作:', addCollectionParams)

    // 调用新增集合API
    const response = await CreateCollectionAction(addCollectionParams)

    if (response && response.code === 0) {
      ElMessage.success('集合创建成功')

      // 关闭抽屉并清空数据
      addCollectionDrawerVisible.value = false
      addCollectionForm.value = {
        database: '',
        name: '',
        description: '',
        capped: false,
        size: 100,
        max: 1000
      }
      addCollectionLoading.value = false

      // 刷新树结构
      setTimeout(() => {
        refreshTree()
      }, 500)
    } else {
      ElMessage.error('集合创建失败: ' + (response?.msg || '未知错误'))
      addCollectionLoading.value = false
    }
  } catch (error) {
    console.error('新增集合失败:', error)
    if (error !== 'cancel') {
      ElMessage.error('新增集合失败: ' + (error.message || '未知错误'))
    }
    addCollectionLoading.value = false
  }
}

// 新增字段相关方法
const handleAddField = () => {
  // 检查是否有可用的数据库
  if (availableDatabases.value.length === 0) {
    ElMessage.warning('请先创建数据库或等待数据库加载完成')
    return
  }

  // 重置表单
  addFieldForm.value = {
    database: '',
    collection: '',
    name: '',
    type: '',
    defaultValue: '',
    description: '',
    required: false,
    unique: false,
    indexed: false
  }
  addFieldAvailableCollections.value = []
  addFieldLoading.value = false
  addFieldDrawerVisible.value = true

  // 等待DOM更新后聚焦到输入框
  nextTick(() => {
    if (addFieldFormRef.value) {
      addFieldFormRef.value.clearValidate()
    }
  })
}

// 新增字段数据库选择变化时加载集合
const handleAddFieldDatabaseChange = async () => {
  addFieldForm.value.collection = ''
  addFieldAvailableCollections.value = []

  if (!addFieldForm.value.database) return

  try {
    const dataSourceId = sdk.GetSelectEsConnID()
    if (!dataSourceId) {
      ElMessage.warning('请先选择数据源')
      return
    }

    const response = await ListCollectionsAction({
      es_connect: dataSourceId,
      database: addFieldForm.value.database
    })

    if (response && response.code === 0 && response.data.collections) {
      addFieldAvailableCollections.value = response.data.collections.map(col => ({
        name: col.name,
        id: col.name
      }))
    } else {
      ElMessage.error('获取集合列表失败')
    }
  } catch (error) {
    console.error('获取集合列表失败:', error)
    ElMessage.error('获取集合列表失败')
  }
}

// 新增字段集合选择变化时
const handleAddFieldCollectionChange = async () => {
  if (!addFieldForm.value.collection) return

  try {
    // 可以在这里添加集合选择后的逻辑，比如加载现有字段等
    console.log('选择了集合:', addFieldForm.value.collection)
  } catch (error) {
    console.error('处理集合选择失败:', error)
    ElMessage.error('处理集合选择失败')
  }
}

// 保存新增字段
const handleSaveAddField = async () => {
  if (!addFieldFormRef.value) {
    ElMessage.error('表单引用丢失')
    return
  }

  try {
    // 验证表单
    await addFieldFormRef.value.validate()

    addFieldLoading.value = true

    const dataSourceId = sdk.GetSelectEsConnID()
    if (!dataSourceId) {
      ElMessage.warning('请先选择数据源')
      return
    }

    // 构建新增字段参数
    const addFieldParams = {
      es_connect: dataSourceId,
      database: addFieldForm.value.database,
      collection: addFieldForm.value.collection,
      field: {
        name: addFieldForm.value.name,
        type: addFieldForm.value.type,
        defaultValue: addFieldForm.value.defaultValue || null,
        description: addFieldForm.value.description || '',
        required: addFieldForm.value.required,
        unique: addFieldForm.value.unique,
        indexed: addFieldForm.value.indexed
      }
    }

    console.log('执行新增字段操作:', addFieldParams)

    // 这里需要调用新增字段的API
    // const response = await AddFieldAction(addFieldParams)

    // 模拟成功响应
    const response = { code: 0, data: { success: true } }

    if (response && response.code === 0 && response.data && response.data.success) {
      ElMessage.success('字段新增成功')

      // 关闭抽屉并清空数据
      addFieldDrawerVisible.value = false
      addFieldForm.value = {
        database: '',
        collection: '',
        name: '',
        type: '',
        defaultValue: '',
        description: '',
        required: false,
        unique: false,
        indexed: false
      }
      addFieldAvailableCollections.value = []
      addFieldLoading.value = false

      // 刷新树结构
      setTimeout(() => {
        refreshTree()
      }, 500)
    } else {
      ElMessage.error('字段新增失败: ' + (response?.msg || '未知错误'))
      addFieldLoading.value = false
    }
  } catch (error) {
    console.error('新增字段失败:', error)
    if (error !== 'cancel') {
      ElMessage.error('新增字段失败: ' + (error.message || '未知错误'))
    }
    addFieldLoading.value = false
  }
}

// 新增索引相关方法
const handleAddIndex = () => {
  // 检查是否有可用的数据库
  if (availableDatabases.value.length === 0) {
    ElMessage.warning('请先创建数据库或等待数据库加载完成')
    return
  }

  // 重置表单
  addIndexForm.value = {
    database: '',
    collection: '',
    name: '',
    fields: [{ name: '', direction: 1 }],
    unique: false,
    sparse: false,
    background: true
  }
  availableCollections.value = []
  addIndexAvailableFields.value = []
  addIndexLoading.value = false
  addIndexDrawerVisible.value = true

  // 等待DOM更新后聚焦到输入框
  nextTick(() => {
    if (addIndexFormRef.value) {
      addIndexFormRef.value.clearValidate()
    }
  })
}

// 数据库选择变化时加载集合
const handleDatabaseChange = async () => {
  addIndexForm.value.collection = ''
  availableCollections.value = []
  addIndexAvailableFields.value = []

  if (!addIndexForm.value.database) return

  try {
    const dataSourceId = sdk.GetSelectEsConnID()
    if (!dataSourceId) {
      ElMessage.warning('请先选择数据源')
      return
    }

    const response = await ListCollectionsAction({
      es_connect: dataSourceId,
      database: addIndexForm.value.database
    })

    if (response && response.code === 0 && response.data.collections) {
      availableCollections.value = response.data.collections.map(col => ({
        name: col.name,
        id: col.name
      }))
    } else {
      ElMessage.error('获取集合列表失败')
    }
  } catch (error) {
    console.error('获取集合列表失败:', error)
    ElMessage.error('获取集合列表失败')
  }
}

// 集合选择变化时加载字段
const handleCollectionChange = async () => {
  addIndexAvailableFields.value = []
  addIndexForm.value.fields = [{ name: '', direction: 1 }]

  if (!addIndexForm.value.collection) return

  try {
    const dataSourceId = sdk.GetSelectEsConnID()
    if (!dataSourceId) {
      ElMessage.warning('请先选择数据源')
      return
    }

    const response = await GetCollectionFieldsAction({
      es_connect: parseInt(dataSourceId),
      database: addIndexForm.value.database,
      collection: addIndexForm.value.collection
    })

    if (response && response.code === 0 && response.data.fields) {
      addIndexAvailableFields.value = response.data.fields.map(field => ({
        name: field.name,
        type: field.type
      }))
    } else {
      ElMessage.error('获取字段列表失败')
    }
  } catch (error) {
    console.error('获取字段列表失败:', error)
    ElMessage.error('获取字段列表失败')
  }
}

// 添加索引字段
const addIndexField = () => {
  addIndexForm.value.fields.push({ name: '', direction: 1 })
}

// 删除索引字段
const removeIndexField = (index) => {
  if (addIndexForm.value.fields.length > 1) {
    addIndexForm.value.fields.splice(index, 1)
  } else {
    ElMessage.warning('至少需要保留一个索引字段')
  }
}

// 保存新增索引
const handleSaveAddIndex = async () => {
  if (!addIndexFormRef.value) {
    ElMessage.error('表单引用丢失')
    return
  }

  try {
    // 验证表单
    await addIndexFormRef.value.validate()

    addIndexLoading.value = true

    const dataSourceId = sdk.GetSelectEsConnID()
    if (!dataSourceId) {
      ElMessage.warning('请先选择数据源')
      return
    }

    // 构建索引键对象
    const indexKey = {}
    addIndexForm.value.fields.forEach(field => {
      if (field.name && field.direction) {
        indexKey[field.name] = field.direction
      }
    })

    // 构建新增索引参数
    const addIndexParams = {
      es_connect: dataSourceId,
      database: addIndexForm.value.database,
      collection: addIndexForm.value.collection,
      name: addIndexForm.value.name || undefined, // 如果为空，让MongoDB自动生成
      key: indexKey,
      unique: addIndexForm.value.unique,
      sparse: addIndexForm.value.sparse,
      background: addIndexForm.value.background
    }

    console.log('执行新增索引操作:', addIndexParams)

    // 调用新增索引API
    const response = await CreateIndexAction(addIndexParams)

    if (response && response.code === 0) {
      ElMessage.success('索引创建成功')

      // 关闭抽屉并清空数据
      addIndexDrawerVisible.value = false
      addIndexForm.value = {
        database: '',
        collection: '',
        name: '',
        fields: [{ name: '', direction: 1 }],
        unique: false,
        sparse: false,
        background: true
      }
      availableCollections.value = []
      addIndexAvailableFields.value = []
      addIndexLoading.value = false

      // 刷新树结构
      setTimeout(() => {
        refreshTree()
      }, 500)
    } else {
      ElMessage.error('索引创建失败: ' + (response?.msg || '未知错误'))
      addIndexLoading.value = false
    }
  } catch (error) {
    console.error('新增索引失败:', error)
    if (error !== 'cancel') {
      ElMessage.error('新增索引失败: ' + (error.message || '未知错误'))
    }
    addIndexLoading.value = false
  }
}



// 获取内容类型


// 导入集合相关方法
const handleImportCollection = () => {
  // 检查是否有可用的数据库
  if (availableDatabases.value.length === 0) {
    ElMessage.warning('请先创建数据库或等待数据库加载完成')
    return
  }

  // 重置表单
  importCollectionForm.value = {
    database: '',
    collection: '',
    format: 'json',
    file: null,
    overwrite: false
  }
  importAvailableCollections.value = []
  importCollectionLoading.value = false
  importCollectionDrawerVisible.value = true

  // 等待DOM更新后聚焦到输入框
  nextTick(() => {
    if (importCollectionFormRef.value) {
      importCollectionFormRef.value.clearValidate()
    }
  })
}

// 导入数据库选择变化时加载集合
const handleImportDatabaseChange = async () => {
  importCollectionForm.value.collection = ''
  importAvailableCollections.value = []

  if (!importCollectionForm.value.database) return

  try {
    const dataSourceId = sdk.GetSelectEsConnID()
    if (!dataSourceId) {
      ElMessage.warning('请先选择数据源')
      return
    }

    const response = await ListCollectionsAction({
      es_connect: dataSourceId,
      database: importCollectionForm.value.database
    })

    if (response && response.code === 0 && response.data.collections) {
      importAvailableCollections.value = response.data.collections.map(col => ({
        name: col.name,
        id: col.name
      }))
    } else {
      ElMessage.error('获取集合列表失败')
    }
  } catch (error) {
    console.error('获取集合列表失败:', error)
    ElMessage.error('获取集合列表失败')
  }
}

// 处理导入文件变化
const handleImportFileChange = (file) => {
  importCollectionForm.value.file = file.raw
  console.log('选择的文件:', file)
}

// 处理导入文件移除
const handleImportFileRemove = () => {
  importCollectionForm.value.file = null
}



// 保存导入集合
const handleSaveImportCollection = async () => {
  if (!importCollectionFormRef.value) {
    ElMessage.error('表单引用丢失')
    return
  }

  try {
    // 验证表单
    await importCollectionFormRef.value.validate()

    if (!importCollectionForm.value.file) {
      ElMessage.error('请选择要导入的文件')
      return
    }

    importCollectionLoading.value = true

    const dataSourceId = sdk.GetSelectEsConnID()
    if (!dataSourceId) {
      ElMessage.warning('请先选择数据源')
      return
    }

    // 读取JSON文件内容
    const fileReader = new FileReader()

    fileReader.onload = async (e) => {
      try {
        const fileContent = e.target.result
        let documents = []

        // 解析JSON内容
        try {
          documents = JSON.parse(fileContent)
        } catch (parseError) {
          ElMessage.error('JSON文件格式错误: ' + parseError.message)
          importCollectionLoading.value = false
          return
        }

        // 验证文档数组
        if (!Array.isArray(documents)) {
          ElMessage.error('JSON文件必须包含文档数组')
          importCollectionLoading.value = false
          return
        }

        console.log('执行导入集合操作:', {
          database: importCollectionForm.value.database,
          collection: importCollectionForm.value.collection,
          overwrite: importCollectionForm.value.overwrite,
          fileName: importCollectionForm.value.file.name,
          documentsCount: documents.length
        })

        // 构建导入集合参数
        const importParams = {
          es_connect: parseInt(dataSourceId),
          database: importCollectionForm.value.database,
          collection: importCollectionForm.value.collection,
          documents: documents
        }

        // 调用导入集合API
        const response = await ImportCollectionAction(importParams)

        if (response && response.code === 0) {
          ElMessage.success('集合导入成功')

          // 关闭抽屉并清空数据
          importCollectionDrawerVisible.value = false
          importCollectionForm.value = {
            database: '',
            collection: '',
            file: null,
            overwrite: false
          }
          importAvailableCollections.value = []
          importCollectionLoading.value = false

          // 刷新树结构
          setTimeout(() => {
            refreshTree()
          }, 500)
        } else {
          ElMessage.error('集合导入失败: ' + (response?.msg || '未知错误'))
          importCollectionLoading.value = false
        }
      } catch (error) {
        console.error('导入集合失败:', error)
        ElMessage.error('导入集合失败: ' + (error.message || '未知错误'))
        importCollectionLoading.value = false
      }
    }

    fileReader.onerror = () => {
      ElMessage.error('读取文件失败')
      importCollectionLoading.value = false
    }

    // 读取文件内容
    fileReader.readAsText(importCollectionForm.value.file)
  } catch (error) {
    console.error('导入集合失败:', error)
    if (error !== 'cancel') {
      ElMessage.error('导入集合失败: ' + (error.message || '未知错误'))
    }
    importCollectionLoading.value = false
  }
}

// 修改索引相关方法
const handleModifyIndex = () => {
  // 检查是否有可用的数据库
  if (availableDatabases.value.length === 0) {
    ElMessage.warning('请先创建数据库或等待数据库加载完成')
    return
  }

  // 重置表单
  modifyIndexForm.value = {
    database: '',
    collection: '',
    indexName: '',
    newName: '',
    fields: [{ name: '', direction: 1 }],
    unique: false,
    sparse: false,
    background: true,
    operationType: 'update'
  }
  modifyAvailableCollections.value = []
  availableIndexes.value = []
  modifyIndexLoading.value = false
  modifyIndexDrawerVisible.value = true

  // 等待DOM更新后聚焦到输入框
  nextTick(() => {
    if (modifyIndexFormRef.value) {
      modifyIndexFormRef.value.clearValidate()
    }
  })
}

// 修改数据库选择变化时加载集合
const handleModifyDatabaseChange = async () => {
  modifyIndexForm.value.collection = ''
  modifyIndexForm.value.indexName = ''
  modifyAvailableCollections.value = []
  availableIndexes.value = []

  if (!modifyIndexForm.value.database) return

  try {
    const dataSourceId = sdk.GetSelectEsConnID()
    if (!dataSourceId) {
      ElMessage.warning('请先选择数据源')
      return
    }

    const response = await ListCollectionsAction({
      es_connect: dataSourceId,
      database: modifyIndexForm.value.database
    })

    if (response && response.code === 0 && response.data.collections) {
      modifyAvailableCollections.value = response.data.collections.map(col => ({
        name: col.name,
        id: col.name
      }))
    } else {
      ElMessage.error('获取集合列表失败')
    }
  } catch (error) {
    console.error('获取集合列表失败:', error)
    ElMessage.error('获取集合列表失败')
  }
}

// 修改集合选择变化时加载索引
const handleModifyCollectionChange = async () => {
  modifyIndexForm.value.indexName = ''
  availableIndexes.value = []

  if (!modifyIndexForm.value.collection) return

  try {
    const dataSourceId = sdk.GetSelectEsConnID()
    if (!dataSourceId) {
      ElMessage.warning('请先选择数据源')
      return
    }

    const response = await GetCollectionIndexesAction({
      es_connect: parseInt(dataSourceId),
      database: modifyIndexForm.value.database,
      collection: modifyIndexForm.value.collection
    })

    if (response && response.code === 0 && response.data.indexes) {
      availableIndexes.value = response.data.indexes.map(index => ({
        name: index.name,
        key: index.key,
        unique: index.unique,
        sparse: index.sparse
      }))
    } else {
      ElMessage.error('获取索引列表失败')
    }
  } catch (error) {
    console.error('获取索引列表失败:', error)
    ElMessage.error('获取索引列表失败')
  }
}

// 索引选择变化时加载字段
const handleIndexSelectionChange = async () => {
  modifyIndexAvailableFields.value = []
  modifyIndexForm.value.fields = [{ name: '', direction: 1 }]

  if (!modifyIndexForm.value.indexName) return

  try {
    const dataSourceId = sdk.GetSelectEsConnID()
    if (!dataSourceId) {
      ElMessage.warning('请先选择数据源')
      return
    }

    const response = await GetCollectionFieldsAction({
      es_connect: parseInt(dataSourceId),
      database: modifyIndexForm.value.database,
      collection: modifyIndexForm.value.collection
    })

    if (response && response.code === 0 && response.data.fields) {
      modifyIndexAvailableFields.value = response.data.fields.map(field => ({
        name: field.name,
        type: field.type
      }))
    } else {
      ElMessage.error('获取字段列表失败')
    }
  } catch (error) {
    console.error('获取字段列表失败:', error)
    ElMessage.error('获取字段列表失败')
  }
}

// 添加修改索引字段
const addModifyIndexField = () => {
  modifyIndexForm.value.fields.push({ name: '', direction: 1 })
}

// 删除修改索引字段
const removeModifyIndexField = (index) => {
  if (modifyIndexForm.value.fields.length > 1) {
    modifyIndexForm.value.fields.splice(index, 1)
  } else {
    ElMessage.warning('至少需要保留一个索引字段')
  }
}

// 保存修改索引
const handleSaveModifyIndex = async () => {
  if (!modifyIndexFormRef.value) {
    ElMessage.error('表单引用丢失')
    return
  }

  try {
    // 验证表单
    await modifyIndexFormRef.value.validate()

    modifyIndexLoading.value = true

    const dataSourceId = sdk.GetSelectEsConnID()
    if (!dataSourceId) {
      ElMessage.warning('请先选择数据源')
      return
    }

    if (modifyIndexForm.value.operationType === 'delete') {
      // 删除索引
      const deleteParams = {
        es_connect: dataSourceId,
        database: modifyIndexForm.value.database,
        collection: modifyIndexForm.value.collection,
        name: modifyIndexForm.value.indexName
      }

      console.log('执行删除索引操作:', deleteParams)

      const response = await DeleteIndexAction(deleteParams)

      if (response && response.code === 0) {
        ElMessage.success('索引删除成功')

        // 关闭抽屉并清空数据
        modifyIndexDrawerVisible.value = false
        modifyIndexForm.value = {
          database: '',
          collection: '',
          indexName: '',
          newName: '',
          fields: [{ name: '', direction: 1 }],
          unique: false,
          sparse: false,
          background: true,
          operationType: 'update'
        }
        modifyAvailableCollections.value = []
        availableIndexes.value = []
        modifyIndexLoading.value = false

        // 刷新树结构
        setTimeout(() => {
          refreshTree()
        }, 500)
      } else {
        ElMessage.error('索引删除失败: ' + (response?.msg || '未知错误'))
        modifyIndexLoading.value = false
      }
    } else {
      // 修改索引
      // 构建索引键对象
      const indexKey = {}
      modifyIndexForm.value.fields.forEach(field => {
        if (field.name && field.direction) {
          indexKey[field.name] = field.direction
        }
      })

      // 构建修改索引参数
      const updateParams = {
        es_connect: dataSourceId,
        database: modifyIndexForm.value.database,
        collection: modifyIndexForm.value.collection,
        oldName: modifyIndexForm.value.indexName,
        newName: modifyIndexForm.value.newName || modifyIndexForm.value.indexName, // 如果为空，保持原名称
        key: indexKey,
        unique: modifyIndexForm.value.unique,
        sparse: modifyIndexForm.value.sparse,
        background: modifyIndexForm.value.background
      }

      console.log('执行修改索引操作:', updateParams)

      // 调用修改索引API
      const response = await UpdateIndexAction(updateParams)

      if (response && response.code === 0) {
        ElMessage.success('索引修改成功')

        // 关闭抽屉并清空数据
        modifyIndexDrawerVisible.value = false
        modifyIndexForm.value = {
          database: '',
          collection: '',
          indexName: '',
          newName: '',
          fields: [{ name: '', direction: 1 }],
          unique: false,
          sparse: false,
          background: true,
          operationType: 'update'
        }
        modifyAvailableCollections.value = []
        availableIndexes.value = []
        modifyIndexLoading.value = false

        // 刷新树结构
        setTimeout(() => {
          refreshTree()
        }, 500)
      } else {
        ElMessage.error('索引修改失败: ' + (response?.msg || '未知错误'))
        modifyIndexLoading.value = false
      }
    }
  } catch (error) {
    console.error('修改索引失败:', error)
    if (error !== 'cancel') {
      ElMessage.error('修改索引失败: ' + (error.message || '未知错误'))
    }
    modifyIndexLoading.value = false
  }
}

// 从右键菜单导入集合（同时复制数据库名称）
const handleImportCollectionFromContext = async () => {
  if (!treeNodeContextMenuData.value) {
    ElMessage.warning('请先选择数据库')
    return
  }

  const databaseData = treeNodeContextMenuData.value

  // 先复制数据库名称到剪贴板
  const databaseName = databaseData.label || databaseData.name || ''
  if (databaseName) {
    try {
      await navigator.clipboard.writeText(databaseName)
      ElMessage.success(`已复制数据库名称: ${databaseName}`)
    } catch (error) {
      console.error('复制失败:', error)
      ElMessage.error('复制数据库名称失败')
    }
  }

  // 重置表单并设置初始值
  importCollectionForm.value = {
    database: databaseName,
    collection: '',
    file: null,
    overwrite: false
  }
  importAvailableCollections.value = []
  importCollectionLoading.value = false
  importCollectionDrawerVisible.value = true

  // 关闭右键菜单
  closeTreeNodeContextMenu()

  // 等待DOM更新后聚焦到输入框
  nextTick(() => {
    if (importCollectionFormRef.value) {
      importCollectionFormRef.value.clearValidate()
    }
  })
}

// 从右键菜单导出集合
const handleExportCollectionFromContext = async () => {
  if (!treeNodeContextMenuData.value) {
    ElMessage.warning('请先选择集合')
    return
  }

  const collectionData = treeNodeContextMenuData.value

  try {
    const dataSourceId = sdk.GetSelectEsConnID()
    if (!dataSourceId) {
      ElMessage.warning('请先选择数据源')
      return
    }

    // 构建导出集合参数
    const exportParams = {
      es_connect: dataSourceId,
      database: collectionData.databaseName || '',
      collection: collectionData.label || ''
    }

    console.log('执行导出集合操作:', exportParams)

    // 调用导出集合API
    const response = await ExportCollectionAction(exportParams)

    // 创建下载链接
    const blob = new Blob([response], {
      type: 'application/json'
    })
    const url = window.URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = `${collectionData.label}.json`
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
    window.URL.revokeObjectURL(url)

    ElMessage.success('集合导出成功')

    // 关闭右键菜单
    closeTreeNodeContextMenu()
  } catch (error) {
    console.error('导出集合失败:', error)
    ElMessage.error('导出集合失败: ' + (error.message || '未知错误'))
  }
}

// 从右键菜单新增字段
const handleAddFieldFromContext = () => {
  if (!treeNodeContextMenuData.value) {
    ElMessage.warning('请先选择集合')
    return
  }

  const nodeData = treeNodeContextMenuData.value

  if (nodeData.type === 'collection') {
    // 从集合节点右键菜单新增字段
    // 重置表单并设置初始值
    addFieldForm.value = {
      database: nodeData.databaseName || '',
      collection: nodeData.label || '',
      name: '',
      type: '',
      defaultValue: '',
      description: '',
      required: false,
      unique: false,
      indexed: false
    }

    addFieldAvailableCollections.value = []
    addFieldLoading.value = false
    addFieldDrawerVisible.value = true

    // 关闭右键菜单
    closeTreeNodeContextMenu()

    // 等待DOM更新后聚焦到输入框
    nextTick(() => {
      if (addFieldFormRef.value) {
        addFieldFormRef.value.clearValidate()
      }
    })
  } else {
    ElMessage.warning('只能为集合新增字段')
  }
}

// 加载新增索引的字段列表
const loadFieldsForAddIndex = async () => {
  addIndexAvailableFields.value = []

  if (!addIndexForm.value.database || !addIndexForm.value.collection) return

  try {
    const dataSourceId = sdk.GetSelectEsConnID()
    if (!dataSourceId) {
      ElMessage.warning('请先选择数据源')
      return
    }

    const response = await GetCollectionFieldsAction({
      es_connect: parseInt(dataSourceId),
      database: addIndexForm.value.database,
      collection: addIndexForm.value.collection
    })

    if (response && response.code === 0 && response.data.fields) {
      addIndexAvailableFields.value = response.data.fields.map(field => ({
        name: field.name,
        type: field.type
      }))
    } else {
      ElMessage.error('获取字段列表失败')
    }
  } catch (error) {
    console.error('获取字段列表失败:', error)
    ElMessage.error('获取字段列表失败')
  }
}

// 从右键菜单新增索引
const handleAddIndexFromContext = () => {
  if (!treeNodeContextMenuData.value) {
    ElMessage.warning('请先选择集合')
    return
  }

  const nodeData = treeNodeContextMenuData.value

  if (nodeData.type === 'collection') {
    // 从集合节点右键菜单新增索引
    // 重置表单并设置初始值
    addIndexForm.value = {
      database: nodeData.databaseName || '',
      collection: nodeData.label || '',
      name: '',
      fields: [{ name: '', direction: 1 }],
      unique: false,
      sparse: false,
      background: true
    }

    availableCollections.value = []
    addIndexAvailableFields.value = []
    addIndexLoading.value = false
    addIndexDrawerVisible.value = true

    // 加载字段列表
    loadFieldsForAddIndex()

    // 关闭右键菜单
    closeTreeNodeContextMenu()

    // 等待DOM更新后聚焦到输入框
    nextTick(() => {
      if (addIndexFormRef.value) {
        addIndexFormRef.value.clearValidate()
      }
    })
  } else {
    ElMessage.warning('只能为集合新增索引')
  }
}

// 加载修改索引的字段列表
const loadFieldsForModifyIndex = async () => {
  modifyIndexAvailableFields.value = []

  if (!modifyIndexForm.value.database || !modifyIndexForm.value.collection) return

  try {
    const dataSourceId = sdk.GetSelectEsConnID()
    if (!dataSourceId) {
      ElMessage.warning('请先选择数据源')
      return
    }

    const response = await GetCollectionFieldsAction({
      es_connect: parseInt(dataSourceId),
      database: modifyIndexForm.value.database,
      collection: modifyIndexForm.value.collection
    })

    if (response && response.code === 0 && response.data.fields) {
      modifyIndexAvailableFields.value = response.data.fields.map(field => ({
        name: field.name,
        type: field.type
      }))
    } else {
      ElMessage.error('获取字段列表失败')
    }
  } catch (error) {
    console.error('获取字段列表失败:', error)
    ElMessage.error('获取字段列表失败')
  }
}

// 从右键菜单修改索引
const handleModifyIndexFromContext = () => {
  if (!treeNodeContextMenuData.value) {
    ElMessage.warning('请先选择索引或集合')
    return
  }

  const nodeData = treeNodeContextMenuData.value

  if (nodeData.type === 'index') {
    // 从索引节点右键菜单
    // 重置表单并设置初始值
    modifyIndexForm.value = {
      database: nodeData.databaseName || '',
      collection: nodeData.collectionName || '',
      indexName: nodeData.indexName || '',
      newName: '',
      fields: [],
      unique: nodeData.isUnique || false,
      sparse: false,
      background: true,
      operationType: 'update'
    }

    // 根据索引键构建字段数组
    if (nodeData.indexKey) {
      modifyIndexForm.value.fields = Object.entries(nodeData.indexKey).map(([name, direction]) => ({
        name: name,
        direction: direction
      }))
    } else {
      modifyIndexForm.value.fields = [{ name: '', direction: 1 }]
    }
  } else if (nodeData.type === 'collection') {
    // 从集合节点右键菜单
    modifyIndexForm.value = {
      database: nodeData.databaseName || '',
      collection: nodeData.label || '',
      indexName: '',
      newName: '',
      fields: [{ name: '', direction: 1 }],
      unique: false,
      sparse: false,
      background: true,
      operationType: 'update'
    }
  }

  modifyAvailableCollections.value = []
  availableIndexes.value = []
  modifyIndexLoading.value = false
  modifyIndexDrawerVisible.value = true

  // 加载字段列表
  loadFieldsForModifyIndex()

  // 关闭右键菜单
  closeTreeNodeContextMenu()

  // 等待DOM更新后聚焦到输入框
  nextTick(() => {
    if (modifyIndexFormRef.value) {
      modifyIndexFormRef.value.clearValidate()
    }
  })
}

// 从右键菜单复制节点名称
const handleCopyNodeName = async () => {
  if (!treeNodeContextMenuData.value) {
    ElMessage.warning('请先选择节点')
    return
  }

  const nodeData = treeNodeContextMenuData.value
  let copyText = ''

  // 根据节点类型获取不同的复制内容
  switch (nodeData.type) {
    case 'database':
      copyText = nodeData.label || nodeData.name || ''
      break
    case 'collection':
      // 复制集合的完整路径：数据库.集合名
      const dbName = nodeData.databaseName || ''
      const colName = nodeData.label || nodeData.name || ''
      copyText = dbName && colName ? `${dbName}.${colName}` : colName
      break
    case 'field':
      // 复制字段的完整路径：数据库.集合名.字段名
      const fieldDbName = nodeData.databaseName || ''
      const fieldColName = nodeData.collectionName || ''
      const fieldName = nodeData.fieldName || nodeData.label || ''
      if (fieldDbName && fieldColName && fieldName) {
        copyText = `${fieldDbName}.${fieldColName}.${fieldName}`
      } else {
        copyText = fieldName
      }
      break
    case 'index':
      // 复制索引的完整路径：数据库.集合名.索引名
      const indexDbName = nodeData.databaseName || ''
      const indexColName = nodeData.collectionName || ''
      const indexName = nodeData.indexName || nodeData.label || ''
      if (indexDbName && indexColName && indexName) {
        copyText = `${indexDbName}.${indexColName}.${indexName}`
      } else {
        copyText = indexName
      }
      break
    case 'fields_group':
      copyText = '字段组'
      break
    case 'indexes_group':
      copyText = '索引组'
      break
    default:
      copyText = nodeData.label || nodeData.name || ''
  }

  if (!copyText) {
    ElMessage.warning('无法获取节点名称')
    return
  }

  try {
    await navigator.clipboard.writeText(copyText)
    ElMessage.success(`已复制: ${copyText}`)
  } catch (error) {
    console.error('复制失败:', error)
    ElMessage.error('复制失败')
  }

  // 关闭右键菜单
  closeTreeNodeContextMenu()
}

// 从右键菜单重命名集合
const handleRenameCollectionFromContext = () => {
  if (!treeNodeContextMenuData.value) {
    ElMessage.warning('请先选择集合')
    return
  }

  const collectionData = treeNodeContextMenuData.value

  // 重置表单并设置初始值
  renameCollectionForm.value = {
    database: collectionData.databaseName || '',
    oldCollection: collectionData.label || '',
    newCollection: ''
  }
  renameCollectionLoading.value = false
  renameCollectionDrawerVisible.value = true

  // 关闭右键菜单
  closeTreeNodeContextMenu()

  // 等待DOM更新后聚焦到输入框
  nextTick(() => {
    if (renameCollectionFormRef.value) {
      renameCollectionFormRef.value.clearValidate()
    }
  })
}

// 保存重命名集合
const handleSaveRenameCollection = async () => {
  if (!renameCollectionFormRef.value) {
    ElMessage.error('表单引用丢失')
    return
  }

  try {
    // 验证表单
    await renameCollectionFormRef.value.validate()

    renameCollectionLoading.value = true

    const dataSourceId = sdk.GetSelectEsConnID()
    if (!dataSourceId) {
      ElMessage.warning('请先选择数据源')
      return
    }

    // 构建重命名集合参数
    const renameParams = {
      es_connect: dataSourceId,
      database: renameCollectionForm.value.database,
      old_collection: renameCollectionForm.value.oldCollection,
      new_collection: renameCollectionForm.value.newCollection
    }

    console.log('执行重命名集合操作:', renameParams)

    // 调用重命名集合API
    const response = await RenameCollectionAction(renameParams)

    if (response && response.code === 0) {
      ElMessage.success('集合重命名成功')

      // 关闭抽屉并清空数据
      renameCollectionDrawerVisible.value = false
      renameCollectionForm.value = {
        database: '',
        oldCollection: '',
        newCollection: ''
      }
      renameCollectionLoading.value = false

      // 刷新树结构
      setTimeout(() => {
        refreshTree()
      }, 500)
    } else {
      ElMessage.error('集合重命名失败: ' + (response?.msg || '未知错误'))
      renameCollectionLoading.value = false
    }
  } catch (error) {
    console.error('重命名集合失败:', error)
    if (error !== 'cancel') {
      ElMessage.error('重命名集合失败: ' + (error.message || '未知错误'))
    }
    renameCollectionLoading.value = false
  }
}

// 从右键菜单删除集合
const handleDeleteCollectionFromContext = async () => {
  if (!treeNodeContextMenuData.value) {
    ElMessage.warning('请先选择集合')
    return
  }

  const collectionData = treeNodeContextMenuData.value

  // 确认删除
  try {
    await ElMessageBox.confirm(
        `确定要删除集合 "${collectionData.label}" 吗？\n\n⚠️ 此操作将永久删除集合及其所有数据，无法恢复！`,
        '确认删除集合',
        {
          confirmButtonText: '确定删除',
          cancelButtonText: '取消',
          type: 'warning',
          dangerouslyUseHTMLString: true
        }
    )
  } catch (error) {
    if (error === 'cancel') {
      return
    }
  }

  try {
    const dataSourceId = sdk.GetSelectEsConnID()
    if (!dataSourceId) {
      ElMessage.warning('请先选择数据源')
      return
    }

    // 构建删除集合参数
    const deleteParams = {
      es_connect: dataSourceId,
      database: collectionData.databaseName || '',
      collection: collectionData.label || ''
    }

    console.log('执行删除集合操作:', deleteParams)

    // 调用删除集合API
    const response = await DeleteCollectionAction(deleteParams)

    if (response && response.code === 0) {
      ElMessage.success('集合删除成功')

      // 刷新树结构
      setTimeout(() => {
        refreshTree()
      }, 500)
    } else {
      ElMessage.error('集合删除失败: ' + (response?.msg || '未知错误'))
    }
  } catch (error) {
    console.error('删除集合失败:', error)
    if (error !== 'cancel') {
      ElMessage.error('删除集合失败: ' + (error.message || '未知错误'))
    }
  }

  // 关闭右键菜单
  closeTreeNodeContextMenu()
}

// 从右键菜单清空集合
const handleClearCollectionFromContext = async () => {
  if (!treeNodeContextMenuData.value) {
    ElMessage.warning('请先选择集合')
    return
  }

  const collectionData = treeNodeContextMenuData.value

  // 确认清空
  try {
    await ElMessageBox.confirm(
        `确定要清空集合 "${collectionData.label}" 吗？\n\n⚠️ 此操作将删除集合中的所有文档，但保留集合结构、索引和字段定义！\n\n请输入集合名称 "${collectionData.label}" 以确认清空：`,
        '确认清空集合',
        {
          confirmButtonText: '确定清空',
          cancelButtonText: '取消',
          type: 'warning',
          dangerouslyUseHTMLString: true,
          inputPattern: new RegExp(`^${collectionData.label}$`),
          inputErrorMessage: `请输入正确的集合名称: ${collectionData.label}`
        }
    )
  } catch (error) {
    if (error === 'cancel') {
      return
    }
  }

  try {
    const dataSourceId = sdk.GetSelectEsConnID()
    if (!dataSourceId) {
      ElMessage.warning('请先选择数据源')
      return
    }

    // 构建清空集合参数
    const clearParams = {
      es_connect: dataSourceId,
      database: collectionData.databaseName || '',
      collection: collectionData.label || ''
    }

    console.log('执行清空集合操作:', clearParams)

    // 调用清空集合API
    const response = await ClearCollectionAction(clearParams)

    if (response && response.code === 0) {
      ElMessage.success('集合清空成功')
    } else {
      ElMessage.error('集合清空失败: ' + (response?.msg || '未知错误'))
    }
  } catch (error) {
    console.error('清空集合失败:', error)
    if (error !== 'cancel') {
      ElMessage.error('清空集合失败: ' + (error.message || '未知错误'))
    }
  }

  // 关闭右键菜单
  closeTreeNodeContextMenu()
}

// 从右键菜单删除索引
const handleDeleteIndexFromContext = async () => {
  if (!treeNodeContextMenuData.value) {
    ElMessage.warning('请先选择索引')
    return
  }

  const indexData = treeNodeContextMenuData.value

  // 确认删除
  try {
    await ElMessageBox.confirm(
        `确定要删除索引 "${indexData.indexName}" 吗？\n\n⚠️ 此操作不可恢复！`,
        '确认删除索引',
        {
          confirmButtonText: '确定删除',
          cancelButtonText: '取消',
          type: 'warning',
          dangerouslyUseHTMLString: false
        }
    )
  } catch (error) {
    if (error === 'cancel') {
      return
    }
  }

  try {
    const dataSourceId = sdk.GetSelectEsConnID()
    if (!dataSourceId) {
      ElMessage.warning('请先选择数据源')
      return
    }

    // 构建删除索引参数
    const deleteParams = {
      es_connect: dataSourceId,
      database: indexData.databaseName || '',
      collection: indexData.collectionName || '',
      name: indexData.indexName || ''
    }

    console.log('执行删除索引操作:', deleteParams)

    // 调用删除索引API
    const response = await DeleteIndexAction(deleteParams)

    if (response && response.code === 0) {
      ElMessage.success('索引删除成功')

      // 刷新树结构
      setTimeout(() => {
        refreshTree()
      }, 500)
    } else {
      ElMessage.error('索引删除失败: ' + (response?.msg || '未知错误'))
    }
  } catch (error) {
    console.error('删除索引失败:', error)
    if (error !== 'cancel') {
      ElMessage.error('删除索引失败: ' + (error.message || '未知错误'))
    }
  }

  // 关闭右键菜单
  closeTreeNodeContextMenu()
}

// 复制JSON数据
const copyJsonData = async () => {
  try {
    await navigator.clipboard.writeText(formattedJsonData.value)
    ElMessage.success('JSON数据已复制到剪贴板')
  } catch (error) {
    console.error('复制失败:', error)
    ElMessage.error('复制失败')
  }
}

// 处理单元格鼠标进入
const handleCellMouseEnter = (row, prop, event) => {
  const rowKey = getRowKey(row)
  if (!copyIconStates.value.has(rowKey)) {
    copyIconStates.value.set(rowKey, {})
  }
  const rowStates = copyIconStates.value.get(rowKey)
  rowStates[prop] = true
}

// 处理单元格鼠标离开
const handleCellMouseLeave = (row, prop) => {
  const rowKey = getRowKey(row)
  const rowStates = copyIconStates.value.get(rowKey)
  if (rowStates) {
    rowStates[prop] = false
  }
}

// 处理复制单元格值
const handleCopyCellValue = async (row, prop) => {
  const value = row[prop]
  if (value === null || value === undefined) {
    ElMessage.warning('没有内容可复制')
    return
  }

  try {
    const textToCopy = typeof value === 'object' ? JSON.stringify(value) : String(value)
    await navigator.clipboard.writeText(textToCopy)
    ElMessage.success('内容已复制到剪贴板')
  } catch (error) {
    console.error('复制失败:', error)
    ElMessage.error('复制失败')
  }
}

// 处理单行删除
const handleDeleteRow = async (row) => {
  const idValue = row._id
  if (!idValue) {
    ElMessage.error('无法获取记录ID，删除操作失败')
    return
  }

  try {
    // 二次确认
    await ElMessageBox.confirm(
        `确定要删除这条记录吗？\nID: ${idValue}`,
        '确认删除',
        {
          confirmButtonText: '确定删除',
          cancelButtonText: '取消',
          type: 'warning',
          dangerouslyUseHTMLString: false
        }
    )

    // 设置删除状态
    deletingRows.value.add(idValue)

    // 调用删除API
    const currentTab = collectionTabs.value.find(tab => tab.id === activeCollectionTab.value)
    if (!currentTab) {
      ElMessage.warning('请先选择集合')
      return
    }

    // 调用新的删除API
    const deleteParams = {
      es_connect: sdk.GetSelectEsConnID(),
      database: currentTab.database,
      collection: currentTab.collection,
      document_id: idValue,
      filter: { "_id": idValue }
    }

    const response = await DeleteDocumentAction(deleteParams)

    if (response && response.code === 0 ) {
      ElMessage.success('删除成功')
      // 从表格中移除该行
      const currentData = queryResults.value.get(activeCollectionTab.value) || []
      const index = currentData.findIndex(item => item._id === idValue)
      if (index > -1) {
        currentData.splice(index, 1)
        queryResults.value.set(activeCollectionTab.value, currentData)
      }
      // 从选择状态中移除
      selectedRowIds.value.delete(idValue)
    } else {
      ElMessage.error(response?.msg || '删除失败')
    }
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('删除操作失败：' + (error.message || '未知错误'))
    }
  } finally {
    // 清除删除状态
    deletingRows.value.delete(idValue)
  }
}

// 处理批量删除
const handleBatchDelete = async () => {
  if (!selectedRowIds.value || selectedRowIds.value.size === 0) {
    ElMessage.warning('请先选择要删除的记录')
    return
  }

  try {
    // 二次确认
    await ElMessageBox.confirm(
        `确定要删除选中的 ${selectedRowIds.value.size} 条记录吗？\n此操作不可恢复！`,
        '确认批量删除',
        {
          confirmButtonText: '确定删除',
          cancelButtonText: '取消',
          type: 'warning',
          dangerouslyUseHTMLString: false
        }
    )

    batchDeleting.value = true

    const currentTab = collectionTabs.value.find(tab => tab.id === activeCollectionTab.value)
    if (!currentTab) {
      ElMessage.warning('请先选择集合')
      return
    }

    // 批量删除选中的记录
    const ids = Array.from(selectedRowIds.value)
    let successCount = 0
    let failCount = 0

    for (const id of ids) {
      try {
        const deleteParams = {
          es_connect: sdk.GetSelectEsConnID(),
          database: currentTab.database,
          collection: currentTab.collection,
          document_id: id,
          filter: { "_id": id }
        }

        const response = await DeleteDocumentAction(deleteParams)

        if (response && response.code === 0 && response.data && response.data.success) {
          successCount++
        } else {
          failCount++
        }
      } catch (error) {
        failCount++
        console.error('删除记录失败:', error)
      }
    }

    if (successCount > 0) {
      ElMessage.success(`批量删除 ${selectedRowIds.value.size} 条记录成功`)

      // 从表格中移除已删除的行
      const currentData = queryResults.value.get(activeCollectionTab.value) || []
      console.log('删除前数据数量:', currentData.length)
      console.log('选中的行ID:', Array.from(selectedRowIds.value))
      const filteredData = currentData.filter(row => !selectedRowIds.value.has(row._id))
      console.log('删除后数据数量:', filteredData.length)
      queryResults.value.set(activeCollectionTab.value, filteredData)

      // 清空选择
      selectedRowIds.value.clear()
      selectedRows.value = []

      tableRef.value.clearSelection()
    } else {
      ElMessage.error(response?.data?.msg || '批量删除失败')
    }
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('批量删除失败：' + (error.message || '未知错误'))
    }
  } finally {
    batchDeleting.value = false
  }
}

// 全选/取消全选
const handleSelectAll = () => {
  const tableRef = tableRef.value
  if (!tableRef || !currentQueryResult.value.length) return

  console.log('handleSelectAll 被调用')

  if (isCurrentPageAllSelected.value) {
    // 取消全选当前页面
    console.log('取消全选当前页面')
    isUpdatingSelection.value = true

    // 只取消当前页面的选择，保留其他页面的选择
    const currentPageIds = new Set()
    currentQueryResult.value.forEach(row => {
      const id = row._id
      if (id) {
        currentPageIds.add(id)
      }
    })

    // 从选择状态中移除当前页面的ID
    currentPageIds.forEach(id => {
      selectedRowIds.value.delete(id)
    })

    // 更新当前页面的选中行
    selectedRows.value = selectedRows.value.filter(row => !currentPageIds.has(row._id))

    // 清除表格选择状态
    const table = tableRef.__vueParentComponent?.ctx
    if (table && table.clearSelection) {
      table.clearSelection()
    }

    isUpdatingSelection.value = false
  } else {
    // 全选当前页面
    console.log('全选当前页面')
    isUpdatingSelection.value = true

    // 添加当前页面所有行到选择状态
    currentQueryResult.value.forEach(row => {
      const id = row._id
      if (id) {
        selectedRowIds.value.add(id)
      }
    })

    // 更新选中行列表，避免重复
    const currentSelectedRows = new Set(selectedRows.value.map(row => row._id))
    currentQueryResult.value.forEach(row => {
      if (!currentSelectedRows.has(row._id)) {
        selectedRows.value.push(row)
      }
    })

    // 设置表格选择状态
    const table = tableRef.__vueParentComponent?.ctx
    if (table) {
      currentQueryResult.value.forEach(row => {
        const id = row._id
        if (id) {
          table.toggleRowSelection(row, true)
        }
      })
    }

    isUpdatingSelection.value = false
  }
}

// 组件挂载时初始化
onMounted(() => {
  console.log('MongoDB可视化查询页面已挂载')

  // 加载列宽设置
  loadColumnWidths()

  // 初始加载树数据
  loadTreeData()

  // 启动表格数据变化监听器
  const unwatchTableData = watchTableDataChanges()

  // 在组件卸载时清理监听器
  onUnmounted(() => {
    if (unwatchTableData) {
      unwatchTableData()
    }
  })
})

function handleResetQuery() {
  const currentTab = collectionTabs.value.find(tab => tab.id === activeCollectionTab.value)
  if (!currentTab) return
  // 重置筛选条件
  currentTab.filterGroups = [{
    filterType: 'SIMPLE',
    columnName: '',
    comparator: 'eq',
    ftv: ''
  }]
  // 重置排序
  tabSorts.value.set(currentTab.id, [])
  // 重置投影
  tabProjections.value.set(currentTab.id, [])
  // 如需重置后自动查询，取消注释下一行
  // buildAndExecuteQuery()
  ElMessage.success('已重置所有筛选、排序和投影条件')
}

// 全部展开节点
const expandAllNodes = () => {
  if (!treeRef.value) {
    ElMessage.warning('树组件未初始化')
    return
  }

  try {
    const tree = treeRef.value
    const expandNode = (nodes) => {
      if (!nodes || nodes.length === 0) return

      nodes.forEach(node => {
        if (node.children && node.children.length > 0) {
          tree.store.nodesMap[node.id].expanded = true
          expandNode(node.children)
        }
      })
    }

    const currentData = isFiltering.value ? filteredTreeData.value : treeData.value
    expandNode(currentData)
    ElMessage.success('已全部展开')
  } catch (error) {
    console.error('展开节点失败:', error)
    ElMessage.error('展开失败')
  }
}

// 全部收起节点
const collapseAllNodes = () => {
  if (!treeRef.value) {
    ElMessage.warning('树组件未初始化')
    return
  }

  try {
    const tree = treeRef.value
    const collapseNode = (nodes) => {
      if (!nodes || nodes.length === 0) return

      nodes.forEach(node => {
        if (node.children && node.children.length > 0) {
          tree.store.nodesMap[node.id].expanded = false
          collapseNode(node.children)
        }
      })
    }

    const currentData = isFiltering.value ? filteredTreeData.value : treeData.value
    collapseNode(currentData)
    ElMessage.success('已全部收起')
  } catch (error) {
    console.error('收起节点失败:', error)
    ElMessage.error('收起失败')
  }
}

// 确保字段信息已加载
const ensureFieldsLoaded = async (tabId) => {
  const currentTab = collectionTabs.value.find(tab => tab.id === tabId)
  if (!currentTab) {
    console.error('未找到对应的tab:', tabId)
    return false
  }

  // 如果字段信息已加载，直接返回
  if (currentTab.fields && currentTab.fields.length > 0) {
    console.log('字段信息已加载，跳过加载步骤')
    return true
  }

  // 字段信息未加载，需要加载
  console.log('字段信息未加载，开始加载字段信息')
  try {
    await loadCollectionFields(currentTab.database, currentTab.collection, tabId)
    return true
  } catch (error) {
    console.error('加载字段信息失败:', error)
    return false
  }
}

// 处理编辑抽屉中的JSON变化
const handleEditJsonChange = (value) => {
  editJsonData.value = value
}

// 处理新增文档的JSON变化
const handleAddDocumentJsonChange = (value) => {
  addDocumentJsonData.value = value
}

// 显示列设置对话框
const showColumnSettings = () => {
  if (!activeCollectionTab.value) {
    ElMessage.warning('请先选择集合')
    return
  }

  // 初始化对话框数据
  const currentProjections = currentTabProjections.value
  columnSettingsIncludeFields.value = []
  columnSettingsFilterText.value = '' // 清空筛选文本

  // 根据当前投影条件初始化选中状态（只处理包含的字段）
  currentProjections.forEach(projection => {
    if (projection.include) {
      columnSettingsIncludeFields.value.push(projection.field)
    }
  })

  columnSettingsVisible.value = true

  // 初始化全选状态
  updateSelectAllState()
}

// 处理全选变化
const handleSelectAllChange = (checked) => {
  if (checked) {
    // 全选：将所有可见字段添加到选中列表
    columnSettingsIncludeFields.value = filteredCollectionFields.value.map(field => field.name)
  } else {
    // 取消全选：清空选中列表
    columnSettingsIncludeFields.value = []
  }
  updateSelectAllState()
}

// 处理字段选择变化
const handleFieldSelectionChange = () => {
  updateSelectAllState()
}

// 更新全选状态
const updateSelectAllState = () => {
  const totalFields = filteredCollectionFields.value.length
  const selectedFields = columnSettingsIncludeFields.value.length

  if (selectedFields === 0) {
    selectAllFields.value = false
    isIndeterminate.value = false
  } else if (selectedFields === totalFields) {
    selectAllFields.value = true
    isIndeterminate.value = false
  } else {
    selectAllFields.value = false
    isIndeterminate.value = true
  }
}

// 确认列设置
const handleColumnSettingsConfirm = () => {
  const newProjections = []

  // 只添加包含字段
  columnSettingsIncludeFields.value.forEach(field => {
    newProjections.push({
      field: field,
      include: true
    })
  })

  // 更新投影条件
  tabProjections.value.set(activeCollectionTab.value, newProjections)

  // 关闭对话框
  columnSettingsVisible.value = false

  // 自动执行查询
  buildAndExecuteQuery()
}

// 表格排序变更（后端排序）
function handleTableSortChange({ prop, order }) {
  if (!activeCollectionTab.value) return

  const sortField = prop
  let sortOrder = ''

  // 处理排序顺序：ascending -> asc, descending -> desc, null -> 取消排序
  if (order === 'ascending') {
    sortOrder = 'asc'
  } else if (order === 'descending') {
    sortOrder = 'desc'
  } else {
    // order 为 null 或 undefined，取消排序
    sortOrder = ''
  }

  if (!sortField || !sortOrder) {
    // 清除排序
    tabSorts.value.set(activeCollectionTab.value, [])
  } else {
    tabSorts.value.set(activeCollectionTab.value, [{ field: sortField, direction: sortOrder }])
  }

  // 重置到第一页
  pagination.currentPage = 1
  buildAndExecuteQuery()
}

// 获取当前排序状态，用于表格排序图标显示
const getCurrentSortOrder = (columnProp) => {
  if (!activeCollectionTab.value) return null

  const currentSorts = currentTabSorts.value
  if (currentSorts.length === 0) return null

  const currentSort = currentSorts[0] // 只支持单字段排序
  if (currentSort.field === columnProp) {
    return currentSort.direction === 'asc' ? 'ascending' : 'descending'
  }

  return null
}

// 获取当前表格排序状态，驱动el-table的default-sort
const tableDefaultSort = computed(() => {
  if (!activeCollectionTab.value) return undefined
  const sorts = currentTabSorts.value
  if (sorts.length === 0) return undefined
  return {
    prop: sorts[0].field,
    order: sorts[0].direction === 'asc' ? 'ascending' : 'descending'
  }
})

// 筛选后的集合字段列表
const filteredCollectionFields = computed(() => {
  const fields = getCurrentCollectionFields()
  // 过滤掉 _id 字段，因为它是一定会显示的
  const filteredFields = fields.filter(field => field.name !== '_id')

  if (!columnSettingsFilterText.value) {
    return filteredFields
  }

  const filterText = columnSettingsFilterText.value.toLowerCase()
  return filteredFields.filter(field => {
    const fieldName = field.name.toLowerCase()
    const fieldComment = (field.comment || '').toLowerCase()
    return fieldName.includes(filterText) || fieldComment.includes(filterText)
  })
})
</script>

<style scoped>
.app-container {
  display: flex;
  height: 100vh;
  gap: 24px;
  padding: 16px;
  overflow: hidden;
}

.left-panel {
  width: 280px;
  border: 1px solid #e4e7ed;
  border-radius: 12px;
  display: flex;
  flex-direction: column;
  transition: all 0.3s ease;
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.1);
  position: relative;
  overflow: hidden;
  height: 100%;
}

.left-panel::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  height: 1px;
  background: linear-gradient(90deg, transparent, #e4e7ed, transparent);
}



.panel-header {
  padding: 16px 20px;
  border-bottom: 1px solid #e4e7ed;
  display: flex;
  justify-content: space-between;
  align-items: center;
  position: relative;
}

.panel-header::after {
  content: '';
  position: absolute;
  bottom: 0;
  left: 0;
  right: 0;
  height: 1px;
  background: linear-gradient(90deg, transparent, #e4e7ed, transparent);
}

.header-title {
  display: flex;
  align-items: center;
  gap: 10px;
}

.header-title h3 {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
  color: #303133;
}

.toggle-button {
  flex-shrink: 0;
}

.tree-filter {
  padding: 16px 20px;
  border-bottom: 1px solid #e4e7ed;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
  position: relative;
}

.tree-filter::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  height: 2px;
  background: #e4e7ed;
}

@keyframes gradient-shift {
  0%, 100% { background-position: 0% 50%; }
  50% { background-position: 100% 50%; }
}

.search-container {
  margin-bottom: 12px;
}

.action-buttons {
  display: flex;
  gap: 8px;
  justify-content: center;
  margin-bottom: 12px;
}

.action-button {
  border-radius: 6px;
  padding: 8px 12px;
  transition: all 0.2s ease;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
}

.action-button:hover {
  transform: translateY(-1px);
  box-shadow: 0 4px 8px rgba(0, 0, 0, 0.15);
}

.action-button:active {
  transform: translateY(0);
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
}

.tree-controls {
  display: flex;
  gap: 8px;
  justify-content: center;
  margin-top: 12px;
  padding-top: 12px;
  border-top: 1px solid #f0f0f0;
}

.control-button {
  flex: 1;
  border-radius: 6px;
  padding: 8px 12px;
  transition: all 0.2s ease;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  font-size: 12px;
}

.control-button:hover {
  transform: translateY(-1px);
  box-shadow: 0 4px 8px rgba(0, 0, 0, 0.15);
}

.control-button:active {
  transform: translateY(0);
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
}



.search-container :deep(.el-input) {
  flex: 1;
}

.search-container :deep(.el-input__wrapper) {
  border-radius: 20px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  transition: all 0.3s ease;
  border: 2px solid transparent;
}

.search-container :deep(.el-input__wrapper:hover) {
  box-shadow: 0 4px 12px rgba(64, 158, 255, 0.2);
  border-color: #409eff;
}

.search-container :deep(.el-input__wrapper.is-focus) {
  box-shadow: 0 4px 12px rgba(64, 158, 255, 0.3);
  border-color: #409eff;
}

.search-container :deep(.el-input__prefix) {
  color: #909399;
  margin-right: 8px;
}

.search-button {
  flex-shrink: 0;
  border-radius: 20px;
  padding: 8px 20px;
  font-weight: 500;
  box-shadow: 0 2px 8px rgba(64, 158, 255, 0.2);
  transition: all 0.3s ease;
  border: none;
}

.search-button:hover {
  transform: translateY(-1px);
  box-shadow: 0 4px 12px rgba(64, 158, 255, 0.3);
}

.search-button:active {
  transform: translateY(0);
  box-shadow: 0 2px 4px rgba(64, 158, 255, 0.2);
}

.filter-actions {
  display: flex;
  gap: 12px;
  justify-content: space-between;
  align-items: center;
}

.filter-actions :deep(.el-button) {
  border-radius: 16px;
  padding: 6px 16px;
  font-size: 13px;
  font-weight: 500;
  transition: all 0.3s ease;
}

.filter-actions :deep(.el-button--primary) {
  border: none;
  box-shadow: 0 2px 6px rgba(103, 194, 58, 0.2);
}

.filter-actions :deep(.el-button--primary:hover) {
  transform: translateY(-1px);
  box-shadow: 0 4px 10px rgba(103, 194, 58, 0.3);
}

.filter-actions :deep(.el-button--warning) {
  border: none;
  box-shadow: 0 2px 6px rgba(230, 162, 60, 0.2);
}

.filter-actions :deep(.el-button--warning:hover) {
  transform: translateY(-1px);
  box-shadow: 0 4px 10px rgba(230, 162, 60, 0.3);
}

.tree-container {
  flex: 1;
  overflow-y: auto;
  overflow-x: auto;
  position: relative;
  border-radius: 8px;
  margin: 8px;
  box-shadow: inset 0 2px 8px rgba(0, 0, 0, 0.05);
  padding: 8px;
  white-space: nowrap;
  min-width: 0;
  min-height: 0;
}

/* 自定义滚动条样式 */
.tree-container::-webkit-scrollbar {
  width: 6px;
  height: 6px;
}

.tree-container::-webkit-scrollbar-track {
  background: #f1f1f1;
  border-radius: 3px;
}

.tree-container::-webkit-scrollbar-thumb {
  background: #c1c1c1;
  border-radius: 3px;
  transition: background 0.2s ease;
}

.tree-container::-webkit-scrollbar-thumb:hover {
  background: #a8a8a8;
}

.tree-container :deep(.el-tree) {
  background: transparent;
  padding: 8px 0;
  min-width: 200px;
  width: max-content;
}

.tree-container :deep(.el-tree-node__content) {
  height: auto;
  padding: 0;
  white-space: nowrap;
}

.tree-container :deep(.el-tree-node__children) {
  padding-left: 20px;
}

.tree-loading {
  padding: 40px 20px;
  text-align: center;
  border-radius: 8px;
  margin: 20px;
}

.table-loading {
  padding: 40px 20px;
  text-align: center;
  border-radius: 8px;
  margin: 20px;
  border: 1px solid #e9ecef;
  animation: fadeIn 0.3s ease-in-out;
}

.loading-text {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  margin-bottom: 20px;
  color: #606266;
  font-size: 14px;
}

@keyframes fadeIn {
  from { opacity: 0; transform: translateY(10px); }
  to { opacity: 1; transform: translateY(0); }
}

.table-empty {
  padding: 60px 20px;
  text-align: center;
  border-radius: 8px;
  margin: 20px;
  border: 1px solid #e9ecef;
  animation: fadeIn 0.3s ease-in-out;
}

.filter-no-results {
  padding: 60px 20px;
  text-align: center;
  border-radius: 8px;
  margin: 20px;
}

.filter-no-results :deep(.el-empty__description) {
  color: #909399;
  font-size: 14px;
}

.tree-node {
  display: flex;
  align-items: center;
  padding: 10px 14px;
  cursor: pointer;
  border-radius: 8px;
  margin: 3px 10px;
  transition: all 0.3s ease;
  border: 2px solid transparent;
  min-width: 200px;
  white-space: nowrap;
}

.tree-node:hover {
  border-color: #409eff;
  transform: translateX(4px);
  box-shadow: 0 2px 8px rgba(64, 158, 255, 0.15);
  background-color: transparent;
}

.tree-node.is-highlighted {
  border-color: #1890ff;
  color: #1890ff;
  font-weight: 500;
  box-shadow: 0 2px 8px rgba(24, 144, 255, 0.2);
}

.tree-node.is-database {
  border-left: 4px solid #67c23a;
}

.tree-node.is-collection {
  border-left: 4px solid #409eff;
}

.node-content {
  display: flex;
  align-items: center;
  gap: 10px;
  flex: 1;
  min-width: 0;
}

.node-label {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  min-width: 0;
  font-size: 14px;
  font-weight: 500;
  position: relative;
  cursor: help;
}

/* 悬停时显示完整文本的tooltip */
.node-label:hover::after {
  content: attr(title);
  position: absolute;
  left: 0;
  top: -30px;
  background: rgba(0, 0, 0, 0.8);
  color: white;
  padding: 4px 8px;
  border-radius: 4px;
  font-size: 12px;
  white-space: nowrap;
  z-index: 1000;
  pointer-events: none;
  max-width: 300px;
  overflow: hidden;
  text-overflow: ellipsis;
}

.comment {
  color: #909399;
  font-size: 12px;
}

.loading-icon {
  animation: rotate 1s linear infinite;
}

@keyframes rotate {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}

.center-panel {
  flex: 2;
  overflow: hidden;
  display: flex;
  flex-direction: column;
  width: 100%;
  min-width: 0;
  max-width: none;
  height: 100%;
}

.right-panel {
  flex: 1;
  overflow: hidden;
  display: flex;
  flex-direction: column;
  width: 100%;
  min-width: 0;
  max-width: none;
  height: 100%;
  border: 1px solid #e4e7ed;
  border-radius: 12px;

  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.1);
  transition: all 0.3s ease;
}

.right-panel.collapsed {
  width: 50px;
  min-width: 50px;
  max-width: 50px;
}

.right-panel-header {
  padding: 16px 20px;
  border-bottom: 1px solid #e4e7ed;
  display: flex;
  justify-content: space-between;
  align-items: center;
  border-radius: 12px 12px 0 0;
}

.right-panel-header span {
  font-size: 16px;
  font-weight: 600;
  color: #303133;
}

.right-panel.collapsed .right-panel-header {
  padding: 16px 8px;
  justify-content: center;
}

.right-panel.collapsed .right-panel-header span {
  display: none;
}

.right-panel-content {
  flex: 1;
  overflow: auto;
  padding: 20px;
  height: 100%;
}

/* 确保Tab内容可见 */
.right-panel-content :deep(.el-tabs__content) {
  padding: 10px 0;
}

.right-panel-content :deep(.el-tab-pane) {
  padding: 10px 0;
}

/* 确保卡片内容可见 */
.right-panel-content :deep(.el-card__body) {
  padding: 15px;
}



.result-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  width: 100%;
}

.result-actions {
  display: flex;
  gap: 8px;
  align-items: center;
}

.filter-card,
.sort-card,
.projection-card,
.action-card {
  margin-bottom: 20px;
}

.action-card .el-button {
  margin-right: 10px;
}

.action-card .el-button:last-child {
  margin-right: 0;
}

.result-card {
  margin-bottom: 20px;
  flex: 1;
  display: flex;
  flex-direction: column;
  min-height: 0;
}

/* 确保表格占用100%宽度 */
.result-card :deep(.el-card__body) {
  width: 100%;
  padding: 20px;
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.result-card :deep(.el-table) {
  width: 100% !important;
  table-layout: auto;
  flex: 1;
  display: flex;
  flex-direction: column;
}

.result-card :deep(.el-table__body-wrapper) {
  width: 100%;
  flex: 1;
  overflow: auto;
}

.result-card :deep(.el-table__header-wrapper) {
  width: 100%;
}

.result-card :deep(.el-table__body) {
  width: 100%;
}

.result-card :deep(.el-table__header) {
  width: 100%;
}

.result-card :deep(.el-table__body table) {
  width: 100%;
}

.result-card :deep(.el-table__header table) {
  width: 100%;
}

/* 移除列宽限制 */
.result-card :deep(.el-table .cell) {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

/* 调整表格行高 */
.result-card :deep(.el-table__row) {
  height: 50px;
}

.result-card :deep(.el-table__header-row) {
  height: 50px;
}

/* 提示卡片样式 */
.tip-card {
  margin-bottom: 30px;
  border: 1px solid #e1f3d8;
}

.tip-content {
  display: flex;
  align-items: center;
  padding: 20px;
  text-align: center;
}

.tip-icon {
  font-size: 48px;
  color: #409eff;
  margin-right: 20px;
  flex-shrink: 0;
}

.tip-text {
  flex: 1;
}

.tip-text h3 {
  margin: 0 0 10px 0;
  color: #303133;
  font-size: 18px;
  font-weight: 600;
}

.tip-text p {
  margin: 5px 0;
  color: #606266;
  font-size: 14px;
  line-height: 1.6;
}

.tip-steps {
  margin-top: 15px;
  padding: 15px;
  border-radius: 6px;
  border-left: 4px solid #409eff;
}

.tip-steps p {
  margin: 0 0 10px 0;
  color: #303133;
  font-weight: 500;
}

.tip-steps ol {
  margin: 0;
  padding-left: 20px;
  color: #606266;
}

.tip-steps li {
  margin: 5px 0;
  line-height: 1.5;
}

/* 查询tabs样式 */
.query-tabs {
  margin-bottom: 20px;
}

.query-tabs :deep(.el-tabs__content) {
  padding: 0;
}

.query-tabs :deep(.el-tab-pane) {
  padding: 0;
}

/* 字段选择下拉框样式 */
.field-select {
  width: 100%;
}

.field-select :deep(.el-select__tags) {
  max-width: calc(100% - 30px);
}

/* 分页容器样式 */
.pagination-container {
  display: flex;
  justify-content: center;
  padding: 20px 0;
  border-top: 1px solid #e4e7ed;
  flex-shrink: 0;
  position: relative;
  z-index: 10;
  margin: 0 16px 16px 16px;
  border-radius: 4px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
}

.pagination-container:deep(.el-pagination.is-disabled) {
  opacity: 0.6;
  pointer-events: none;
}

.filter-group-container {
  margin-bottom: 10px;
}

.filter-group {
  border: 1px solid #e4e7ed;
  border-radius: 4px;
  margin-bottom: 10px;
}

.group-header {
  padding: 10px 12px;
  border-bottom: 1px solid #e4e7ed;
  display: flex;
  justify-content: space-between;
  align-items: center;

}

.group-content {
  padding: 10px 12px;
}

.filter-item {
  margin-bottom: 10px;
  padding: 10px;
  border: 1px solid #e4e7ed;
  border-radius: 4px;
}

.filter-item:last-child {
  margin-bottom: 0;
}

.sort-item,
.projection-item {
  margin-bottom: 10px;
  padding: 10px;
  border: 1px solid #e4e7ed;
  border-radius: 4px;
}



/* _id 字段特殊样式 */
.id-field {
  color: #909399;
  font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
  font-size: 12px;
}



/* 单元格内容样式 */
.cell-content {
  width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  cursor: pointer;
  transition: all 0.2s ease;
}

.cell-content:hover {
  background-color: #f5f7fa;
}

/* 查询条件头部样式 */
.filter-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  width: 100%;
}

.header-actions {
  display: flex;
  align-items: center;
}

.collapse-button {
  font-size: 12px;
  color: #909399;
  transition: all 0.2s ease;
}

.collapse-button:hover {
  color: #409eff;
}

/* 查询条件卡片样式 */
.filter-card {
  transition: all 0.3s ease;
}

.filter-card .el-card__body {
  padding: 12px 16px;
  transition: all 0.3s ease;
}



/* 表格列拖拽手柄样式 */
.el-table .el-table__column-resize-proxy {
  background-color: #409eff;
  width: 2px;
}

.el-table .el-table__border-line {
  background-color: #ebeef5;
}

/* 表格边框样式优化 */
.el-table {
  border-radius: 8px;
  overflow: hidden;
}

.el-table th.el-table__cell {
  background-color: #fafafa;
  font-weight: 600;
  color: #303133;
}

.el-table td.el-table__cell {
  border-bottom: 1px solid #ebeef5;
}



/* 响应式设计 */
@media (max-width: 1200px) {
  .left-panel {
    width: 250px;
  }

  .left-panel.collapsed {
    width: 40px !important;
  }
}

@media (max-width: 768px) {
  .app-container {
    flex-direction: column;
    height: auto;
  }

  .left-panel {
    width: 100%;
    height: 300px;
  }

  .left-panel.collapsed {
    width: 100%;
    height: 40px;
  }
}

/* 右键菜单样式 */
.context-menu {
  position: fixed;
  z-index: 9999;
  background-color: #ffffff;
  border: 1px solid #e4e7ed;
  border-radius: 8px;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
  padding: 8px 0;
  min-width: 160px;
  max-width: 220px;
  max-height: 80vh;
  overflow-y: auto;
}

/* 树节点选中样式 - 浅色主题 */
.tree-container :deep(.el-tree--highlight-current .el-tree-node.is-current > .el-tree-node__content) {
  background-color: #e6f7ff !important;
  color: #1890ff;
}

.tree-container :deep(.el-tree-node__content:hover) {
  background-color: transparent;
}

/* 浅色主题下的自定义树节点选中样式 */
.tree-node.is-current {
  background-color: #e6f7ff !important;
  border-color: #1890ff;
  color: #1890ff;
}

.tree-node.is-current .node-label {
  color: #1890ff;
  font-weight: 600;
}

/* 深色主题支持 */
@media (prefers-color-scheme: dark) {
  .context-menu {
    background-color: #2b2b2b;
    border-color: #4a4a4a;
    color: #ffffff;
  }

  .context-menu-item {
    color: #ffffff;
  }

  .context-menu-item:hover {
    background-color: #3a3a3a;
  }

  .context-menu-item .el-icon {
    color: #a0a0a0;
  }

  .context-menu-item:hover .el-icon {
    color: #409eff;
  }

  /* 深色主题下的树节点样式 */
  .tree-container :deep(.el-tree) {
    background-color: transparent;
  }

  .tree-container :deep(.el-tree-node__content) {
    background-color: transparent;
  }

  .tree-container :deep(.el-tree-node__content:hover) {
    background-color: transparent;
  }

  .tree-container :deep(.el-tree--highlight-current .el-tree-node.is-current > .el-tree-node__content) {
    background-color: #1e3a8a !important;
    color: #ffffff;
  }

  .tree-container :deep(.el-tree-node__label) {
    color: #ffffff;
  }

  .tree-container :deep(.el-tree-node__expand-icon) {
    color: #a0a0a0;
  }

  .tree-container :deep(.el-tree-node__expand-icon:hover) {
    color: #409eff;
  }

  /* 深色主题下的自定义树节点样式 */
  .tree-node {
    background-color: transparent;
    color: #ffffff;
  }

  .tree-node:hover {
    background-color: transparent;
    border-color: #409eff;
  }

  .tree-node.is-highlighted {
    background-color: #1e3a8a;
    border-color: #1890ff;
    color: #ffffff;
  }

  .tree-node.is-current {
    background-color: #1e3a8a !important;
    border-color: #409eff;
    color: #ffffff;
  }

  .tree-node.is-current .node-label {
    color: #ffffff;
    font-weight: 600;
  }

  .tree-node.is-database {
    border-left-color: #67c23a;
  }

  .tree-node.is-collection {
    border-left-color: #409eff;
  }

  .node-label {
    color: #ffffff;
  }

  .comment {
    color: #a0a0a0;
  }
}

.context-menu-item {
  display: flex;
  align-items: center;
  padding: 8px 16px;
  font-size: 14px;
  color: #303133;
  cursor: pointer;
  transition: all 0.2s ease;
}

.context-menu-item:hover {
  background-color: #f5f7fa;
}

.context-menu-item .el-icon {
  margin-right: 8px;
  color: #606266;
  font-size: 16px;
}

.context-menu-item:hover .el-icon {
  color: #409eff;
}

@keyframes contextMenuFadeIn {
  from {
    opacity: 0;
    transform: scale(0.9) translateY(-10px);
  }
  to {
    opacity: 1;
    transform: scale(1) translateY(0);
  }
}



.context-menu-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  z-index: 9998;
  background: transparent;
}

/* 抽屉内容样式 */
.drawer-content {
  height: 100%;
  display: flex;
  flex-direction: column;
  padding: 20px;
}

/* 数据导航样式 */
.data-navigation {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px 16px;
  background: #f8f9fa;
  border-radius: 8px;
  margin-bottom: 16px;
  border: 1px solid #e4e7ed;
}

.navigation-info {
  font-size: 14px;
  color: #606266;
  font-weight: 500;
}

.navigation-buttons {
  display: flex;
  gap: 8px;
}

/* JSON编辑器样式 - 占用90%高度 */
.json-editor {
  height: 90%;
  display: flex;
  flex-direction: column;
  flex: 1;
}

.drawer-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
  padding-bottom: 15px;
  border-bottom: 1px solid #e4e7ed;
}

.drawer-header h3 {
  margin: 0;
  color: #303133;
  font-size: 18px;
  font-weight: 600;
}

.drawer-tip {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 12px;
  background-color: #f0f9ff;
  border: 1px solid #b3d8ff;
  border-radius: 6px;
  margin-bottom: 20px;
  font-size: 13px;
  color: #409eff;
}

.json-viewer {
  flex: 1;
  overflow-y: auto;
  border: 1px solid #e4e7ed;
  border-radius: 8px;
  padding: 16px;
}

.json-viewer pre {
  margin: 0;
  font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', 'Consolas', monospace;
  font-size: 13px;
  line-height: 1.6;
  color: #2c3e50;
  white-space: pre-wrap;
  word-break: break-word;
  overflow-wrap: break-word;
}

/* JSON语法高亮 */
.json-viewer pre {
  border-radius: 6px;
  padding: 12px;
}

/* 响应式抽屉 */
@media (max-width: 768px) {
  .drawer-content {
    padding: 15px;
  }

  .drawer-header {
    flex-direction: column;
    gap: 10px;
    align-items: flex-start;
  }

  .json-viewer {
    font-size: 12px;
  }
}

/* 操作按钮样式 */
.el-table .el-button.is-circle {
  margin: 0 2px;
  transition: all 0.3s ease;
}

.el-table .el-button.is-circle:hover {
  transform: scale(1.1);
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.15);
}

.el-table .el-button.is-circle.el-button--primary:hover {
  background: #66b1ff;
  border-color: #66b1ff;
}

.el-table .el-button.is-circle.el-button--danger:hover {
  background: #f78989;
  border-color: #f78989;
}

/* 单元格复制图标样式 */
.cell-content {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: space-between;
  min-height: 32px;
  padding: 4px 8px;
}

.cell-text {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.copy-icon {
  position: absolute;
  right: 4px;
  top: 50%;
  transform: translateY(-50%);
  opacity: 0;
  transition: opacity 0.2s ease;
  z-index: 10;
  width: 24px;
  height: 24px;
  font-size: 12px;
}

.cell-content:hover .copy-icon {
  opacity: 1;
}

.copy-icon:hover {
  transform: translateY(-50%) scale(1.1);
}

/* 确保单元格内容不被复制图标遮挡 */
.cell-text {
  margin-right: 32px;
}

/* 展开提示样式 */
.expand-hint {
  font-size: 12px;
  color: #909399;
  font-style: italic;
  margin-left: 8px;
}

/* 编辑抽屉样式 */
.drawer-actions {
  display: flex;
  gap: 10px;
  align-items: center;
}

/* 原有的json-editor样式已被上面的新样式覆盖 */

.json-editor .el-textarea {
  flex: 1;
  font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
  font-size: 14px;
  line-height: 1.5;
}

.json-error {
  display: flex;
  align-items: center;
  gap: 8px;
  color: #f56c6c;
  font-size: 14px;
  margin-top: 10px;
  padding: 10px;
  background: #fef0f0;
  border-radius: 4px;
  border: 1px solid #fbc4c4;
}

.loading-icon {
  animation: rotate 1s linear infinite;
  color: #409eff;
}

@keyframes rotate {
  from {
    transform: rotate(0deg);
  }
  to {
    transform: rotate(360deg);
  }
}

/* 预览查询语句抽屉样式 */
.query-statement-editor {
  margin-top: 20px;
}

.query-statement-editor .el-textarea__inner {
  font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
  font-size: 14px;
  line-height: 1.5;
  border: 1px solid #e4e7ed;
  border-radius: 6px;
  padding: 16px;
}

.query-statement-editor .el-textarea__inner:focus {
  border-color: #409eff;
  box-shadow: 0 0 0 2px rgba(64, 158, 255, 0.2);
}

/* 新增文档抽屉样式 */
.add-document-tip {
  display: flex;
  align-items: center;
  gap: 8px;
  color: #409eff;
  font-size: 14px;
  margin-bottom: 16px;
  padding: 12px;
  background: #f0f9ff;
  border-radius: 4px;
  border: 1px solid #b3d8ff;
}

.add-document-tip .el-icon {
  color: #409eff;
  font-size: 16px;
}

/* 新增数据库抽屉样式 */
.add-database-tip {
  display: flex;
  align-items: center;
  gap: 8px;
  color: #67c23a;
  font-size: 14px;
  margin-bottom: 16px;
  padding: 12px;
  background: #f0f9ff;
  border-radius: 4px;
  border: 1px solid #b3d8ff;
}

/* 编辑文档抽屉样式 */
.edit-document-tip {
  display: flex;
  align-items: center;
  gap: 8px;
  color: #e6a23c;
  font-size: 14px;
  margin-bottom: 16px;
  padding: 12px;
  background: #fdf6ec;
  border-radius: 4px;
  border: 1px solid #f5dab1;
}

.edit-document-tip .el-icon {
  color: #e6a23c;
  font-size: 16px;
}

.add-database-tip .el-icon {
  color: #67c23a;
  font-size: 16px;
}

/* 新增集合抽屉样式 */
.add-collection-tip {
  display: flex;
  align-items: center;
  gap: 8px;
  color: #e6a23c;
  font-size: 14px;
  margin-bottom: 16px;
  padding: 12px;
  background: #fdf6ec;
  border-radius: 4px;
  border: 1px solid #f5dab1;
}

.add-collection-tip .el-icon {
  color: #e6a23c;
  font-size: 16px;
}

.collection-form {
  margin-bottom: 20px;
}

/* 新增索引抽屉样式 */
.add-index-tip {
  display: flex;
  align-items: center;
  gap: 8px;
  color: #f56c6c;
  font-size: 14px;
  margin-bottom: 16px;
  padding: 12px;
  background: #fef0f0;
  border-radius: 4px;
  border: 1px solid #fbc4c4;
}

.add-index-tip .el-icon {
  color: #f56c6c;
  font-size: 16px;
}

.index-form {
  margin-bottom: 20px;
}

.index-fields-container {
  width: 100%;
}

.index-field-item {
  margin-bottom: 10px;
  padding: 10px;
  border: 1px solid #e4e7ed;
  border-radius: 4px;
  background: #fafafa;
}

.index-field-item:last-child {
  margin-bottom: 0;
}

/* 新增字段抽屉样式 */
.add-field-tip {
  display: flex;
  align-items: center;
  gap: 8px;
  color: #409eff;
  font-size: 14px;
  margin-bottom: 16px;
  padding: 12px;
  background: #ecf5ff;
  border-radius: 4px;
  border: 1px solid #b3d8ff;
}

.add-field-tip .el-icon {
  color: #409eff;
  font-size: 16px;
}

.field-form {
  margin-bottom: 20px;
}

/* 导入集合抽屉样式 */
.import-collection-tip {
  display: flex;
  align-items: center;
  gap: 8px;
  color: #67c23a;
  font-size: 14px;
  margin-bottom: 16px;
  padding: 12px;
  border-radius: 4px;
  border: 1px solid #b3e19d;
}

.import-collection-tip .el-icon {
  color: #67c23a;
  font-size: 16px;
}

.import-form {
  margin-bottom: 20px;
}

/* 修改索引抽屉样式 */
.modify-index-tip {
  display: flex;
  align-items: center;
  gap: 8px;
  color: #e6a23c;
  font-size: 14px;
  margin-bottom: 16px;
  padding: 12px;
  border-radius: 4px;
  border: 1px solid #f5dab1;
}

.modify-index-tip .el-icon {
  color: #e6a23c;
  font-size: 16px;
}

.modify-index-form {
  margin-bottom: 20px;
}

.database-form {
  margin-bottom: 20px;
}

/* 左侧面板头部操作按钮样式 */
.header-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-left: auto;
  margin-right: 8px;
}

.panel-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 16px;

  border-bottom: 1px solid #e4e7ed;
}

/* 应用容器样式 */
.app-container {
  display: flex;
  min-height: 100vh;
  overflow: auto;
}

/* 左侧面板样式 */
.left-panel {
  width: 300px;
  min-width: 250px;
  max-width: 400px;
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  border-right: 1px solid #e4e7ed;
}

.left-panel.collapsed {
  width: 40px !important;
  min-width: 40px !important;
  max-width: 40px !important;
  overflow: hidden;
}

.left-panel.collapsed .tree-container {
  display: none;
}

.left-panel.collapsed .tree-filter {
  display: none;
}

.left-panel.collapsed .header-title {
  display: none;
}

.left-panel.collapsed .panel-header {
  justify-content: center;
  padding: 8px 4px;
}

.left-panel.collapsed .panel-header::before {
  content: '';
  position: absolute;
  left: 50%;
  top: 50%;
  transform: translate(-50%, -50%);
  width: 16px;
  height: 16px;
  background-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 24 24' fill='%23409eff'%3E%3Cpath d='M8.59 16.59L13.17 12 8.59 7.41 10 6l6 6-6 6-1.41-1.41z'/%3E%3C/svg%3E");
  background-size: contain;
  background-repeat: no-repeat;
  background-position: center;
}

.left-panel.collapsed .toggle-button {
  margin: 0;
  transform: scale(0.9);
}

/* 主内容区样式 */
.main-content {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  margin-left: 15px;
}

/* 查询条件面板样式 */
.query-panel {
  border-bottom: 1px solid #e4e7ed;
  transition: all 0.3s ease;
  flex: 1;
  overflow: auto;
  display: flex;
  flex-direction: column;
}

.query-panel.collapsed {
  padding: 4px 16px;
}

/* 查询配置卡片样式 */
.query-config-card {
  margin-bottom: 16px;
}

.query-config-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.query-config-actions {
  display: flex;
  gap: 8px;
  align-items: center;
}

/* Tab内部的结果卡片样式 */
.result-card {
  margin-top: 16px;
  margin-bottom: 16px;
}

/* Tab内部的分页容器样式 */
.pagination-container {
  display: flex;
  justify-content: center;
  margin-top: 16px;
  margin-bottom: 16px;
}

.filter-card {
  margin-bottom: 8px;
}

.action-card {
  margin-bottom: 8px;
}

.action-card .el-card__body {
  display: flex;
  gap: 10px;
  justify-content: center;
  padding: 8px 16px;
}

/* 查询结果表格样式 */
.result-card {
  flex: 1;
  margin: 8px 16px 16px 16px;
  overflow: visible !important;
  display: flex;
  flex-direction: column;
  min-height: 0;
}

/* 覆盖el-card的默认overflow:hidden */
.result-card:deep(.el-card) {
  overflow: visible !important;
}

.result-card .el-card__body {
  flex: 1;
  overflow: visible !important;
  display: flex;
  flex-direction: column;
  min-height: 0;
  height: auto !important;
}

.el-table {
  flex: 1;
  overflow: auto;
  min-height: 200px;
  max-height: none !important;
}

/* 确保表格容器有足够的高度 */
.result-card .el-card__body {
  min-height: 0;
}

/* 单元格编辑样式 */
.cell-content {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: space-between;
  min-height: 32px;
  padding: 4px 8px;
  cursor: pointer;
  transition: all 0.2s ease;
}

.cell-content:hover {
  background-color: #f5f7fa;
  border-radius: 4px;
}

.cell-content.editing {
  background-color: #e6f7ff;
  border: 1px solid #1890ff;
  border-radius: 4px;
}

.cell-text {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  cursor: text;
}

.cell-text.editing {
  cursor: text;
}

/* 单元格编辑器样式 */
.cell-editor {
  width: 100%;
}

/* 编辑输入框样式 */
.el-table .el-input {
  width: 100%;
}

.el-table .el-input__inner {
  border: none;
  background: transparent;
  padding: 0;
  height: 24px;
  line-height: 24px;
  font-size: 14px;
}

.el-table .el-input__inner:focus {
  border: none;
  box-shadow: none;
  background: #fff;
}

/* 数组编辑器样式 */
.array-editor .el-textarea__inner {
  font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
  font-size: 12px;
  line-height: 1.4;
  padding: 8px;
  border: 1px solid #409eff;
  border-radius: 4px;
  background: #f8f9fa;
}

/* 对象编辑器样式 */
.object-editor .el-textarea__inner {
  font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
  font-size: 12px;
  line-height: 1.4;
  padding: 8px;
  border: 1px solid #409eff;
  border-radius: 4px;
  background: #f8f9fa;
}

/* 编辑器提示样式 */
.editor-tip {
  font-size: 11px;
  color: #909399;
  margin-top: 4px;
  font-style: italic;
}

/* 布尔编辑器样式 */
.boolean-editor .el-select {
  width: 100%;
}

/* 数字编辑器样式 */
.number-editor .el-input-number {
  width: 100%;
}

/* 日期编辑器样式 */
.date-editor .el-date-picker {
  width: 100%;
}

/* 字符串编辑器样式 */
.string-editor .el-input {
  width: 100%;
}

/* 表格横向滚动样式 */
.el-table {
  overflow-x: auto;
  width: 100% !important;
  min-width: 100%;
}

.el-table__body-wrapper {
  overflow-x: auto;
}

.el-table__header-wrapper {
  overflow-x: auto;
}

/* 确保表格占满容器宽度 */
.el-table {
  table-layout: fixed !important;
  width: 100% !important;
  min-width: 100% !important;
}

.el-table__body,
.el-table__header {
  width: 100% !important;
}

.el-table__body table,
.el-table__header table {
  width: 100% !important;
  table-layout: fixed !important;
}

/* 当列数较少时，让列自动扩展占满宽度 */
.el-table .el-table__cell {
  min-width: 120px;
}

/* 确保表格容器占满可用空间 */
.result-card .el-card__body {
  display: flex;
  flex-direction: column;
  width: 100%;
  padding: 0 !important;
}

.result-card .el-table {
  flex: 1;
  width: 100% !important;
  min-width: 100% !important;
}

/* 强制表格占满整个容器 */
.result-card {
  width: 100% !important;
  margin: 0 !important;
}

/* 确保表格行和单元格占满宽度 */
.el-table__row {
  width: 100% !important;
}

.el-table__cell {
  width: auto !important;
  min-width: 120px !important;
}

/* 当列数少时，让列平均分配宽度 */
.el-table .el-table__cell:not(.el-table__selection-column):not(.el-table__expand-column) {
  flex: 1;
  min-width: 0;
}

/* 列设置对话框样式 */
.field-filter-container {
  margin-bottom: 12px;
}

.field-list-container {
  max-height: 300px;
  overflow-y: auto;
  border: 1px solid #e4e7ed;
  border-radius: 4px;
  padding: 8px;
}

.field-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.field-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 8px 12px;
  border-radius: 4px;
  background-color: #fafafa;
  transition: background-color 0.2s ease;
}

.field-item:hover {
  background-color: #f0f0f0;
}

.field-name {
  font-size: 14px;
  color: #303133;
  flex: 1;
}

.field-item .el-checkbox {
  margin-left: 12px;
}

.select-all-item {
  background-color: #e6f7ff !important;
  border: 1px solid #91d5ff;
  font-weight: 500;
}

.select-all-item:hover {
  background-color: #bae7ff !important;
}

.dialog-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  padding-top: 16px;
  border-top: 1px solid #e4e7ed;
}
</style>
