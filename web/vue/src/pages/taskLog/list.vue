<template>
  <el-container>
    <task-sidebar></task-sidebar>
    <el-main>
      <el-form :inline="true" >
        <el-row>
        <el-form-item label="任务ID">
          <el-input v-model.trim="searchParams.task_id"></el-input>
        </el-form-item>

        <el-form-item label="执行方式">
          <el-select v-model.trim="searchParams.protocol" placeholder="执行方式">
            <el-option label="全部" value=""></el-option>
            <el-option
            v-for="item in protocolList"
            :key="item.value"
            :label="item.label"
            :value="item.value">
            </el-option>
          </el-select>
        </el-form-item>

        <el-form-item label="日志节点">
          <el-select v-model.trim="searchParams.table">
            <el-option label="task_log" value=""></el-option>
            <el-option
              v-for="item in tables"
              :key="item.table_name"
              :label="item.table_name"
              :value="item.table_name">
            </el-option>
          </el-select>
        </el-form-item>
        </el-row>
        <el-row>
        <el-form-item label="结果搜索">
          <el-input v-model.trim="searchParams.keywords"></el-input>
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model.trim="searchParams.status">
            <el-option label="全部" value=""></el-option>
            <el-option
              v-for="item in statusList"
              :key="item.value"
              :label="item.label"
              :value="item.value">
            </el-option>
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="search()">搜索</el-button>
        </el-form-item>
        </el-row>
      </el-form>
      <el-row type="flex" justify="end" class="action-row">
        <el-col :span="3">
          <el-button type="danger" v-if="this.$store.getters.user.isAdmin" @click="clearLog">清空日志</el-button>
        </el-col>
        <el-col :span="2">
          <el-button type="info" @click="refresh">刷新</el-button>
        </el-col>
      </el-row>
      <el-pagination
        background
        layout="prev, pager, next, sizes, total"
        :total="logTotal"
        :page-size="20"
        @size-change="changePageSize"
        @current-change="changePage"
        @prev-click="changePage"
        @next-click="changePage">
      </el-pagination>
      <div class="table-scroll desktop-only">
      <el-table
        :data="logs"
        border
        ref="table"
        style="width: 100%">
        <el-table-column type="expand">
          <template slot-scope="scope">
            <el-form label-position="left">
              <el-form-item>
                  重试次数: {{scope.row.retry_times}} <br>
                  cron表达式: {{scope.row.spec}} <br>
                  命令: {{scope.row.command}}
              </el-form-item>
            </el-form>
          </template>
        </el-table-column>
        <el-table-column
          prop="id"
          label="ID">
        </el-table-column>
        <el-table-column
          prop="task_id"
          label="任务ID">
        </el-table-column>
        <el-table-column
          prop="name"
          label="任务名称"
        width="180">
        </el-table-column>
        <el-table-column
          prop="protocol"
          label="执行方式"
          :formatter="formatProtocol">
        </el-table-column>
        <el-table-column
          label="任务节点"
          width="150">
          <template slot-scope="scope">
            <div v-html="scope.row.hostname">{{scope.row.hostname}}</div>
          </template>
        </el-table-column>
        <el-table-column
          label="执行时长"
          width="250">
          <template slot-scope="scope">
            执行时长: {{scope.row.total_time > 0 ? scope.row.total_time : 1}}秒<br>
            开始时间: {{scope.row.start_time | formatTime}}<br>
            <span v-if="scope.row.status !== 1">结束时间: {{scope.row.end_time | formatTime}}</span>
          </template>
        </el-table-column>
        <el-table-column
          label="状态">
          <template slot-scope="scope">
            <span style="color:red" v-if="scope.row.status === 0">失败</span>
            <span style="color:green" v-else-if="scope.row.status === 1">执行中</span>
            <span v-else-if="scope.row.status === 2">成功</span>
            <span style="color:#4499EE" v-else-if="scope.row.status === 3">取消</span>
          </template>
        </el-table-column>
        <el-table-column
          label="执行结果"
          width="120" v-if="this.isAdmin">
          <template slot-scope="scope">
            <el-button type="success"
                       v-if="scope.row.status === 2"
                       @click="showTaskResult(scope.row)">查看结果</el-button>
            <el-button type="warning"
                       v-if="scope.row.status === 0"
                       @click="showTaskResult(scope.row)" >查看结果</el-button>
            <el-button type="danger"
                       v-if="scope.row.status === 1 && scope.row.protocol === 2"
                       @click="stopTask(scope.row)">停止任务
            </el-button>
          </template>
        </el-table-column>
        <el-table-column
          label="执行结果"
          width="120" v-else>
          <template slot-scope="scope">
            <el-button type="success"
                       v-if="scope.row.status === 2"
                       @click="showTaskResult(scope.row)">查看结果</el-button>
            <el-button type="warning"
                       v-if="scope.row.status === 0"
                       @click="showTaskResult(scope.row)" >查看结果</el-button>
          </template>
        </el-table-column>
      </el-table>
      </div>
      <div class="mobile-only log-cards">
        <div class="log-card" v-for="item in logs" :key="item.id">
          <div class="log-card-head">
            <span class="log-card-title">{{item.name}}</span>
            <span class="log-status" :class="'log-status-' + item.status">{{item.status | statusText}}</span>
          </div>
          <div class="log-card-row"><span class="log-card-label">ID</span><span>{{item.id}}</span></div>
          <div class="log-card-row"><span class="log-card-label">任务ID</span><span>{{item.task_id}}</span></div>
          <div class="log-card-row"><span class="log-card-label">执行方式</span><span>{{item.protocol === 2 ? 'shell' : 'http'}}</span></div>
          <div class="log-card-row" v-if="item.hostname">
            <span class="log-card-label">任务节点</span>
            <span class="log-card-hosts" v-html="item.hostname"></span>
          </div>
          <div class="log-card-row"><span class="log-card-label">执行时长</span><span>{{item.total_time > 0 ? item.total_time : 1}}秒</span></div>
          <div class="log-card-row"><span class="log-card-label">开始时间</span><span>{{item.start_time | formatTime}}</span></div>
          <div class="log-card-row" v-if="item.status !== 1"><span class="log-card-label">结束时间</span><span>{{item.end_time | formatTime}}</span></div>
          <div class="log-card-row" v-if="item.spec"><span class="log-card-label">cron表达式</span><span>{{item.spec}}</span></div>
          <div class="log-card-row" v-if="item.command"><span class="log-card-label">命令</span><span class="log-card-command">{{item.command}}</span></div>
          <div class="log-card-actions">
            <el-button size="small" type="success"
                       v-if="item.status === 2"
                       @click="showTaskResult(item)">查看结果</el-button>
            <el-button size="small" type="warning"
                       v-if="item.status === 0"
                       @click="showTaskResult(item)">查看结果</el-button>
            <el-button size="small" type="danger"
                       v-if="item.status === 1 && item.protocol === 2 && isAdmin"
                       @click="stopTask(item)">停止任务</el-button>
          </div>
        </div>
      </div>
      <el-dialog title="任务执行结果" :visible.sync="dialogVisible">
        <div>
          <pre>{{currentTaskResult.command}}</pre>
        </div>
        <div>
          <pre>{{currentTaskResult.result}}</pre>
        </div>
      </el-dialog>
    </el-main>
  </el-container>
</template>

<script>
import taskSidebar from '../task/sidebar'
import taskLogService from '../../api/taskLog'

export default {
  name: 'task-log',
  data () {
    return {
      tables: [],
      logs: [],
      logTotal: 0,
      searchParams: {
        page_size: 20,
        page: 1,
        task_id: '',
        protocol: '',
        keywords: '',
        table: '',
        status: ''
      },
      isAdmin: this.$store.getters.user.isAdmin,
      dialogVisible: false,
      currentTaskResult: {
        command: '',
        result: ''
      },
      protocolList: [
        {
          value: '1',
          label: 'http'
        },
        {
          value: '2',
          label: 'shell'
        }
      ],
      statusList: [
        {
          value: '1',
          label: '失败'
        },
        {
          value: '2',
          label: '执行中'
        },
        {
          value: '3',
          label: '成功'
        },
        {
          value: '4',
          label: '取消'
        }
      ]
    }
  },
  components: {taskSidebar},
  created () {
    if (this.$route.query.task_id) {
      this.searchParams.task_id = this.$route.query.task_id
    }
    if (this.$route.query.keywords) {
      this.searchParams.keywords = this.$route.query.keywords
    }
    // 新增表
    this.searchParams.table = 'task_log'
    if (this.$route.query.table) {
      this.searchParams.table = this.$route.query.table
    }
    this.search()
  },
  methods: {
    formatProtocol (row, col) {
      if (row[col.property] === 1) {
        return 'http'
      }
      return 'shell'
    },

    changePage (page) {
      this.searchParams.page = page
      this.search()
    },
    changePageSize (pageSize) {
      this.searchParams.page_size = pageSize
      this.search()
    },
    search (callback = null) {
      taskLogService.list(this.searchParams, (data, result) => {
        this.logs = data.data
        this.logTotal = data.total
        // 刷新表
        this.tables = result
        if (callback) {
          callback()
        }
      })
    },
    clearLog () {
      this.$appConfirm(() => {
        taskLogService.clear(() => {
          this.searchParams.page = 1
          this.search()
        })
      })
    },
    stopTask (item) {
      taskLogService.stop(item.id, item.task_id, () => {
        this.search()
      })
    },
    showTaskResult (item) {
      this.dialogVisible = true
      this.currentTaskResult.command = item.command
      this.currentTaskResult.result = item.result
    },
    refresh () {
      this.search(() => {
        this.$message.success('刷新成功')
      })
    }
  },
  filters: {
    statusText (value) {
      return { 0: '失败', 1: '执行中', 2: '成功', 3: '取消' }[value] || ''
    }
  }
}
</script>
<style scoped>
  pre {
    white-space: pre-wrap;
    word-wrap: break-word;
    padding:10px;
    background-color: #4C4C4C;
    color: white;
  }
  @media (max-width: 768px) {
    .log-card {
      background: #fff;
      border: 1px solid #ebeef5;
      border-radius: 6px;
      padding: 12px;
      margin-bottom: 10px;
      box-shadow: 0 1px 3px rgba(0,0,0,.06);
    }
    .log-card-head {
      display: flex;
      align-items: center;
      justify-content: space-between;
      margin-bottom: 6px;
    }
    .log-card-title {
      font-weight: 600;
      font-size: 15px;
      word-break: break-all;
    }
    .log-status {
      font-size: 12px;
      padding: 0 6px;
      border-radius: 3px;
      line-height: 20px;
      white-space: nowrap;
    }
    .log-status-0 { color: #f56c6c; background: #fef0f0; }
    .log-status-1 { color: #67c23a; background: #f0f9eb; }
    .log-status-2 { color: #303133; background: #f4f4f5; }
    .log-status-3 { color: #409eff; background: #ecf5ff; }
    .log-card-row {
      display: flex;
      font-size: 13px;
      line-height: 22px;
      padding: 2px 0;
      color: #303133;
    }
    .log-card-label {
      flex: 0 0 80px;
      color: #909399;
    }
    .log-card-hosts {
      display: flex;
      flex-direction: column;
    }
    .log-card-command {
      word-break: break-all;
      color: #606266;
    }
    .log-card-actions {
      display: flex;
      flex-wrap: wrap;
      gap: 8px;
      margin-top: 8px;
      padding-top: 8px;
      border-top: 1px solid #f2f6fc;
    }
    .log-card-actions .el-button {
      margin-left: 0;
      flex: 1 0 40%;
    }
  }
</style>
