<template>
  <el-container>
    <system-sidebar></system-sidebar>
    <el-main>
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
        <el-table-column
          prop="id"
          label="ID">
        </el-table-column>
        <el-table-column
          prop="username"
          label="用户名">
        </el-table-column>
        <el-table-column
          prop="ip"
          label="登录IP">
        </el-table-column>
        <el-table-column
          label="登录时间"
          width="">
          <template slot-scope="scope">
            {{scope.row.created | formatTime}}
          </template>
        </el-table-column>
      </el-table>
      </div>
      <div class="mobile-only login-log-cards">
        <div class="login-log-card" v-for="item in logs" :key="item.id">
          <div class="login-log-head">
            <span class="login-log-title">{{item.username}}</span>
            <span class="login-log-ip">{{item.ip}}</span>
          </div>
          <div class="login-log-row"><span class="login-log-label">ID</span><span>{{item.id}}</span></div>
          <div class="login-log-row"><span class="login-log-label">登录时间</span><span>{{item.created | formatTime}}</span></div>
        </div>
      </div>
    </el-main>
  </el-container>
</template>

<script>
import systemSidebar from './sidebar'
import systemService from '../../api/system'
export default {
  name: 'login-log',
  data () {
    return {
      logs: [],
      logTotal: 0,
      searchParams: {
        page_size: 20,
        page: 1
      }
    }
  },
  created () {
    this.search()
  },
  components: {systemSidebar},
  methods: {
    changePage (page) {
      this.searchParams.page = page
      this.search()
    },
    changePageSize (pageSize) {
      this.searchParams.page_size = pageSize
      this.search()
    },
    search () {
      systemService.loginLogList(this.searchParams, (data) => {
        this.logs = data.data
        this.logTotal = data.total
      })
    }
  }
}
</script>
<style scoped>
  @media (max-width: 768px) {
    .login-log-card {
      background: #fff;
      border: 1px solid #ebeef5;
      border-radius: 6px;
      padding: 12px;
      margin-bottom: 10px;
      box-shadow: 0 1px 3px rgba(0,0,0,.06);
    }
    .login-log-head {
      display: flex;
      align-items: center;
      justify-content: space-between;
      margin-bottom: 4px;
    }
    .login-log-title {
      font-weight: 600;
      font-size: 15px;
    }
    .login-log-ip {
      font-size: 12px;
      color: #909399;
    }
    .login-log-row {
      display: flex;
      font-size: 13px;
      line-height: 22px;
      padding: 2px 0;
      color: #303133;
    }
    .login-log-label {
      flex: 0 0 80px;
      color: #909399;
    }
  }
</style>
