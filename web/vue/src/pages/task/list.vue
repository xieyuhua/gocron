<template>
<el-container>
  <task-sidebar></task-sidebar>
  <el-main>
    <el-form :inline="true" >
      <el-row>
        <el-form-item label="任务ID">
          <el-input v-model.trim="searchParams.id"></el-input>
        </el-form-item>
        <el-form-item label="任务名称">
          <el-input v-model.trim="searchParams.name"></el-input>
        </el-form-item>
        <el-form-item label="标签">
          <el-input v-model.trim="searchParams.tag"></el-input>
        </el-form-item>
      </el-row>
      <el-row>
        <el-form-item label="执行方式">
          <el-select v-model.trim="searchParams.protocol">
            <el-option label="全部" value=""></el-option>
            <el-option
              v-for="item in protocolList"
              :key="item.value"
              :label="item.label"
              :value="item.value">
            </el-option>
          </el-select>
        </el-form-item>
        <el-form-item label="任务节点">
          <el-select v-model.trim="searchParams.host_id">
            <el-option label="全部" value=""></el-option>
            <el-option
              v-for="item in hosts"
              :key="item.id"
              :label="item.alias + ' - ' + item.name + ':' + item.port "
              :value="item.id">
            </el-option>
          </el-select>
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
      <el-col :span="2">
        <el-button type="primary" @click="toEdit(null)" v-if="this.$store.getters.user.isAdmin">新增</el-button>
      </el-col>
      <el-col :span="2">
        <el-button type="info" @click="refresh">刷新</el-button>
      </el-col>
    </el-row>
    <el-pagination
      background
      layout="prev, pager, next, sizes, total"
      :total="taskTotal"
      :page-size="20"
      @size-change="changePageSize"
      @current-change="changePage"
      @prev-click="changePage"
      @next-click="changePage">
    </el-pagination>
    <div class="table-scroll desktop-only">
    <el-table
      :data="tasks"
      tooltip-effect="dark"
      border
      style="width: 100%">
      <el-table-column type="expand">
        <template slot-scope="scope">
          <el-form label-position="left" inline class="demo-table-expand">
            <el-form-item label="任务创建时间:">
              {{scope.row.created | formatTime}} <br>
            </el-form-item>
            <el-form-item label="任务类型:">
              {{scope.row.level | formatLevel}} <br>
            </el-form-item>
            <el-form-item label="单实例运行:">
               {{scope.row.multi | formatMulti}} <br>
            </el-form-item>
            <el-form-item label="超时时间:">
              {{scope.row.timeout | formatTimeout}} <br>
            </el-form-item>
            <el-form-item label="重试次数:">
              {{scope.row.retry_times}} <br>
            </el-form-item>
            <el-form-item label="重试间隔:">
              {{scope.row.retry_interval | formatRetryTimesInterval}}
            </el-form-item> <br>
            <el-form-item label="任务节点">
              <div v-for="item in scope.row.hosts" :key="item.host_id">
                {{item.alias}} - {{item.name}}:{{item.port}} <br>
              </div>
            </el-form-item> <br>
            <el-form-item label="命令:" style="width: 100%">
              {{scope.row.command}}
            </el-form-item> <br>
            <el-form-item label="备注" style="width: 100%">
              {{scope.row.remark}}
            </el-form-item>
          </el-form>
        </template>
      </el-table-column>
      <el-table-column
        prop="id"
        label="任务ID">
      </el-table-column>
      <el-table-column
        prop="name"
        label="任务名称"
      width="150">
      </el-table-column>
      <el-table-column
        prop="tag"
        label="标签">
      </el-table-column>
      <el-table-column
        prop="spec"
        label="cron表达式"
      width="120">
      </el-table-column>
      <el-table-column label="下次执行时间" width="160">
        <template slot-scope="scope">
          {{scope.row.next_run_time | formatTime}}
        </template>
      </el-table-column>
      <el-table-column
        prop="protocol"
        :formatter="formatProtocol"
        label="执行方式">
      </el-table-column>
      <el-table-column
        label="状态" v-if="this.isAdmin">
          <template slot-scope="scope">
            <el-switch
              v-if="scope.row.level === 1"
              v-model="scope.row.status"
              :active-value="1"
              :inactive-vlaue="0"
              active-color="#13ce66"
              @change="changeStatus(scope.row)"
              inactive-color="#ff4949">
            </el-switch>
          </template>
      </el-table-column>
      <el-table-column label="状态" v-else>
        <template slot-scope="scope">
          <el-switch
            v-if="scope.row.level === 1"
            v-model="scope.row.status"
            :active-value="1"
            :inactive-vlaue="0"
            active-color="#13ce66"
            :disabled="true"
            inactive-color="#ff4949">
          </el-switch>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="220" v-if="this.isAdmin">
        <template slot-scope="scope">
          <el-row>
            <el-button type="primary" @click="toEdit(scope.row)">编辑</el-button>
            <el-button type="success" @click="runTask(scope.row)">手动执行</el-button>
          </el-row>
          <br>
          <el-row>
            <el-button type="info" @click="jumpToLog(scope.row)">查看日志</el-button>
            <el-button type="danger" @click="remove(scope.row)">删除</el-button>
          </el-row>
        </template>
      </el-table-column>
    </el-table>
    </div>
    <div class="mobile-only task-cards">
      <div class="task-card" v-for="item in tasks" :key="item.id">
        <div class="task-card-head">
          <span class="task-card-title">{{item.name}}</span>
          <el-tag size="small" type="info" v-if="item.tag">{{item.tag}}</el-tag>
        </div>
        <div class="task-card-row"><span class="task-card-label">任务ID</span><span>{{item.id}}</span></div>
        <div class="task-card-row"><span class="task-card-label">执行方式</span><span>{{item.protocol | protocolText}}</span></div>
        <div class="task-card-row"><span class="task-card-label">cron表达式</span><span>{{item.spec || '-'}}</span></div>
        <div class="task-card-row"><span class="task-card-label">下次执行</span><span>{{item.next_run_time | formatTime}}</span></div>
        <div class="task-card-row"><span class="task-card-label">任务类型</span><span>{{item.level | formatLevel}}</span></div>
        <div class="task-card-row" v-if="item.hosts && item.hosts.length">
          <span class="task-card-label">任务节点</span>
          <span class="task-card-hosts">
            <span v-for="h in item.hosts" :key="h.host_id">{{h.alias}} - {{h.name}}:{{h.port}}</span>
          </span>
        </div>
        <div class="task-card-row" v-if="item.command"><span class="task-card-label">命令</span><span class="task-card-command">{{item.command}}</span></div>
        <div class="task-card-row" v-if="item.remark"><span class="task-card-label">备注</span><span>{{item.remark}}</span></div>
        <div class="task-card-status" v-if="item.level === 1">
          <span class="task-card-label">状态</span>
          <el-switch
            v-model="item.status"
            :active-value="1"
            :inactive-vlaue="0"
            active-color="#13ce66"
            inactive-color="#ff4949"
            :disabled="!isAdmin"
            @change="changeStatus(item)">
          </el-switch>
        </div>
        <div class="task-card-actions">
          <el-button size="small" type="primary" v-if="isAdmin" @click="toEdit(item)">编辑</el-button>
          <el-button size="small" type="success" v-if="isAdmin" @click="runTask(item)">手动执行</el-button>
          <el-button size="small" type="info" @click="jumpToLog(item)">查看日志</el-button>
          <el-button size="small" type="danger" v-if="isAdmin" @click="remove(item)">删除</el-button>
        </div>
      </div>
    </div>
  </el-main>
</el-container>
</template>

<script>
import taskSidebar from './sidebar'
import taskService from '../../api/task'

export default {
  name: 'task-list',
  data () {
    return {
      tasks: [],
      hosts: [],
      taskTotal: 0,
      searchParams: {
        page_size: 20,
        page: 1,
        id: '',
        protocol: '',
        name: '',
        tag: '',
        host_id: '',
        status: ''
      },
      isAdmin: this.$store.getters.user.isAdmin,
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
          value: '2',
          label: '激活'
        },
        {
          value: '1',
          label: '停止'
        }
      ]
    }
  },
  components: {taskSidebar},
  created () {
    const hostId = this.$route.query.host_id
    if (hostId) {
      this.searchParams.host_id = hostId
    }

    this.search()
  },
  filters: {
    formatLevel (value) {
      if (value === 1) {
        return '主任务'
      }
      return '子任务'
    },
    formatTimeout (value) {
      if (value > 0) {
        return value + '秒'
      }
      return '不限制'
    },
    formatRetryTimesInterval (value) {
      if (value > 0) {
        return value + '秒'
      }
      return '系统默认'
    },
    formatMulti (value) {
      if (value > 0) {
        return '否'
      }
      return '是'
    },
    protocolText (protocol) {
      return protocol === 2 ? 'shell' : 'http'
    }
  },
  methods: {
    changeStatus (item) {
      if (item.status) {
        taskService.enable(item.id)
      } else {
        taskService.disable(item.id)
      }
    },
    formatProtocol (row, col) {
      if (row[col.property] === 2) {
        return 'shell'
      }
      if (row.http_method === 1) {
        return 'http-get'
      }
      return 'http-post'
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
      taskService.list(this.searchParams, (tasks, hosts) => {
        this.tasks = tasks.data
        this.taskTotal = tasks.total
        this.hosts = hosts
        if (callback) {
          callback()
        }
      })
    },
    runTask (item) {
      this.$appConfirm(() => {
        taskService.run(item.id, () => {
          this.$message.success('任务已开始执行')
        })
      }, true)
    },
    remove (item) {
      this.$appConfirm(() => {
        taskService.remove(item.id, () => {
          this.refresh()
        })
      })
    },
    jumpToLog (item) {
      this.$router.push(`/task/log?task_id=${item.id}`)
    },
    refresh () {
      this.search(() => {
        this.$message.success('刷新成功')
      })
    },
    toEdit (item) {
      let path = ''
      if (item === null) {
        path = '/task/create'
      } else {
        path = `/task/edit/${item.id}`
      }
      this.$router.push(path)
    }
  }
}
</script>
<style scoped>
  .demo-table-expand {
    font-size: 0;
  }
  .demo-table-expand label {
    width: 90px;
    color: #99a9bf;
  }
  .demo-table-expand .el-form-item {
    margin-right: 0;
    margin-bottom: 0;
    width: 50%;
  }
  @media (max-width: 768px) {
    .demo-table-expand .el-form-item {
      display: block;
      width: 100%;
    }
    .task-card {
      background: #fff;
      border: 1px solid #ebeef5;
      border-radius: 6px;
      padding: 12px;
      margin-bottom: 10px;
      box-shadow: 0 1px 3px rgba(0,0,0,.06);
    }
    .task-card-head {
      display: flex;
      align-items: center;
      justify-content: space-between;
      margin-bottom: 8px;
    }
    .task-card-title {
      font-weight: 600;
      font-size: 15px;
      word-break: break-all;
    }
    .task-card-row {
      display: flex;
      font-size: 13px;
      line-height: 22px;
      padding: 2px 0;
      color: #303133;
    }
    .task-card-label {
      flex: 0 0 80px;
      color: #909399;
    }
    .task-card-hosts {
      display: flex;
      flex-direction: column;
    }
    .task-card-command {
      word-break: break-all;
      color: #606266;
    }
    .task-card-status {
      display: flex;
      align-items: center;
      font-size: 13px;
      line-height: 22px;
      padding: 4px 0;
    }
    .task-card-status .task-card-label {
      color: #909399;
    }
    .task-card-actions {
      display: flex;
      flex-wrap: wrap;
      gap: 8px;
      margin-top: 10px;
      padding-top: 10px;
      border-top: 1px solid #f2f6fc;
    }
    .task-card-actions .el-button {
      margin-left: 0;
      flex: 1 0 40%;
    }
  }
</style>
