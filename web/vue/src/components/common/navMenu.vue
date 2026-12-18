<template>
  <div v-cloak>
    <el-menu
      class="app-nav-menu"
      :default-active="currentRoute"
      mode="horizontal"
      background-color="#545c64"
      text-color="#fff"
      active-text-color="#ffd04b"
      router>
      <el-menu-item index="/task">任务管理</el-menu-item>
      <el-menu-item index="/host">任务节点</el-menu-item>
      <el-menu-item v-if="this.$store.getters.user.isAdmin" index="/user">用户管理</el-menu-item>
      <el-menu-item v-if="this.$store.getters.user.isAdmin" index="/system">系统管理</el-menu-item>
      <el-submenu v-if="this.$store.getters.user.token" index="userStatus" class="nav-user">
        <template slot="title">{{this.$store.getters.user.username}}</template>
        <el-menu-item index="/user/edit-my-password">修改密码</el-menu-item>
        <el-menu-item @click="logout" index="/user/logout">退出</el-menu-item>
      </el-submenu>
    </el-menu>
  </div>
</template>

<script>

export default {
  name: 'app-nav-menu',
  data () {
    return {}
  },
  computed: {
    currentRoute () {
      if (this.$route.path === '/') {
        return '/task'
      }
      const segments = this.$route.path.split('/')
      return `/${segments[1]}`
    }
  },
  methods: {
    logout () {
      this.$store.commit('logout')
      this.$router.push('/')
    }
  }
}
</script>

<style>
  .app-nav-menu {
    display: flex;
    align-items: center;
    border-bottom: none;
  }
  .app-nav-menu > .el-menu-item,
  .app-nav-menu > .el-submenu {
    flex-shrink: 0;
  }
  .app-nav-menu > .nav-user {
    margin-left: auto;
  }
  .app-nav-menu .nav-user .el-menu,
  .app-nav-menu .nav-user .el-menu--popup {
    left: auto !important;
    right: 0 !important;
  }
  @media (max-width: 768px) {
    .app-nav-menu {
      flex-wrap: wrap;
      height: auto !important;
    }
    .app-nav-menu > .el-menu-item,
    .app-nav-menu .el-submenu__title {
      height: 44px !important;
      line-height: 44px !important;
      padding: 0 12px !important;
      font-size: 14px;
    }
  }
  @media (max-width: 480px) {
    .app-nav-menu > .el-menu-item,
    .app-nav-menu .el-submenu__title {
      padding: 0 8px !important;
      font-size: 13px;
    }
  }
</style>
