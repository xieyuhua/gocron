<template>
  <el-container>
    <el-main>
      <el-row type="flex" justify="end" class="action-row">
        <el-col :span="2">
          <el-button type="primary"  @click="toEdit(null)">新增</el-button>
        </el-col>
        <el-col :span="2">
          <el-button type="info" @click="refresh">刷新</el-button>
        </el-col>
      </el-row>
      <el-pagination
        background
        layout="prev, pager, next, sizes, total"
        :total="userTotal"
        :page-size="20"
        @size-change="changePageSize"
        @current-change="changePage"
        @prev-click="changePage"
        @next-click="changePage">
      </el-pagination>
      <div class="table-scroll desktop-only">
      <el-table
        :data="users"
        tooltip-effect="dark"
        border
        style="width: 100%">
        <el-table-column
          prop="id"
          label="用户id">
        </el-table-column>
        <el-table-column
          prop="name"
          label="用户名">
        </el-table-column>
        <el-table-column
          prop="email"
          label="邮箱">
        </el-table-column>
        <el-table-column
          prop="is_admin"
          :formatter="formatRole"
          label="角色">
        </el-table-column>
        <el-table-column
          label="状态">
          <template slot-scope="scope">
            <el-switch
              v-model="scope.row.status"
              :active-value="1"
              :inactive-vlaue="0"
              active-color="#13ce66"
              @change="changeStatus(scope.row)"
              inactive-color="#ff4949">
            </el-switch>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="300" v-if="this.isAdmin">
          <template slot-scope="scope">
            <el-row>
              <el-button type="primary" @click="toEdit(scope.row)">编辑</el-button>
              <el-button type="success" @click="editPassword(scope.row)">修改密码</el-button>
              <el-button type="danger" @click="remove(scope.row)">删除</el-button>
            </el-row>
            <br>
          </template>
        </el-table-column>
      </el-table>
      </div>
      <div class="mobile-only user-cards">
        <div class="user-card" v-for="item in users" :key="item.id">
          <div class="user-card-head">
            <span class="user-card-title">{{item.name}}</span>
            <el-tag size="small" :type="item.is_admin === 1 ? 'success' : 'info'">{{item.is_admin === 1 ? '管理员' : '普通用户'}}</el-tag>
          </div>
          <div class="user-card-row"><span class="user-card-label">用户ID</span><span>{{item.id}}</span></div>
          <div class="user-card-row"><span class="user-card-label">邮箱</span><span>{{item.email}}</span></div>
          <div class="user-card-status">
            <span class="user-card-label">状态</span>
            <el-switch
              v-model="item.status"
              :active-value="1"
              :inactive-vlaue="0"
              active-color="#13ce66"
              inactive-color="#ff4949"
              @change="changeStatus(item)">
            </el-switch>
          </div>
          <div class="user-card-actions" v-if="isAdmin">
            <el-button size="small" type="primary" @click="toEdit(item)">编辑</el-button>
            <el-button size="small" type="success" @click="editPassword(item)">修改密码</el-button>
            <el-button size="small" type="danger" @click="remove(item)">删除</el-button>
          </div>
        </div>
      </div>
    </el-main>
  </el-container>
</template>

<script>
import userService from '../../api/user'
export default {
  name: 'user-list',
  data () {
    return {
      users: [],
      userTotal: 0,
      searchParams: {
        page_size: 20,
        page: 1
      },
      isAdmin: this.$store.getters.user.isAdmin
    }
  },
  created () {
    this.search()
  },
  methods: {
    changeStatus (item) {
      if (item.status) {
        userService.enable(item.id)
      } else {
        userService.disable(item.id)
      }
    },
    formatRole (row, col) {
      if (row[col.property] === 1) {
        return '管理员'
      }
      return '普通用户'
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
      userService.list(this.searchParams, (data) => {
        this.users = data.data
        this.userTotal = data.total
        if (callback) {
          callback()
        }
      })
    },
    remove (item) {
      this.$appConfirm(() => {
        userService.remove(item.id, () => {
          this.refresh()
        })
      })
    },
    toEdit (item) {
      let path = ''
      if (item === null) {
        path = '/user/create'
      } else {
        path = `/user/edit/${item.id}`
      }
      this.$router.push(path)
    },
    refresh () {
      this.search(() => {
        this.$message.success('刷新成功')
      })
    },
    editPassword (item) {
      this.$router.push(`/user/edit-password/${item.id}`)
    }
  }
}
</script>
<style scoped>
  @media (max-width: 768px) {
    .user-card {
      background: #fff;
      border: 1px solid #ebeef5;
      border-radius: 6px;
      padding: 12px;
      margin-bottom: 10px;
      box-shadow: 0 1px 3px rgba(0,0,0,.06);
    }
    .user-card-head {
      display: flex;
      align-items: center;
      justify-content: space-between;
      margin-bottom: 6px;
    }
    .user-card-title {
      font-weight: 600;
      font-size: 15px;
      word-break: break-all;
    }
    .user-card-row,
    .user-card-status {
      display: flex;
      align-items: center;
      font-size: 13px;
      line-height: 22px;
      padding: 2px 0;
      color: #303133;
    }
    .user-card-row > span:last-child {
      word-break: break-all;
    }
    .user-card-label {
      flex: 0 0 80px;
      color: #909399;
    }
    .user-card-actions {
      display: flex;
      flex-wrap: wrap;
      gap: 8px;
      margin-top: 8px;
      padding-top: 8px;
      border-top: 1px solid #f2f6fc;
    }
    .user-card-actions .el-button {
      margin-left: 0;
      flex: 1 0 40%;
    }
  }
</style>
