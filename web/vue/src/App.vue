<template>
  <el-container>
    <el-header>
      <app-header></app-header>
      <app-nav-menu></app-nav-menu>
    </el-header>
    <el-main >
      <div id="main-container" v-cloak>
        <router-view/>
      </div>
    </el-main>
    <el-footer>
      <app-footer></app-footer>
    </el-footer>
  </el-container>
</template>

<script>
import installService from './api/install'
import appHeader from './components/common/header.vue'
import appNavMenu from './components/common/navMenu.vue'
import appFooter from './components/common/footer.vue'

export default {
  name: 'App',
  data () {
    return {}
  },
  created () {
    installService.status((data) => {
      if (!data) {
        this.$router.push('/install')
      }
    })
  },
  components: {
    appHeader,
    appNavMenu,
    appFooter
  }
}
</script>
<style>
  [v-cloak] {
    display: none !important;
  }
  html, body {
    width: 100%;
    min-height: 100%;
  }
  body {
    margin:0;
    -webkit-text-size-adjust: 100%;
  }
  .el-header {
    padding:0;
    margin:0;
  }
  .el-container {
    padding:0;
    margin:0;
    width: 100%;
  }
  .el-main {
    padding:0;
    margin:0;
  }
  #main-container > .el-container {
    padding-top: 5px;
  }
  #main-container .el-main {
    height: calc(100vh - 136px);
    margin: 0 20px 0 20px;
  }
  .el-aside .el-menu {
    height: 100%;
  }
  .table-scroll {
    width: 100%;
  }
  .mobile-only {
    display: none;
  }
  @media (max-width: 768px) {
    .desktop-only {
      display: none !important;
    }
    .mobile-only {
      display: block;
    }
    *, *::before, *::after {
      box-sizing: border-box;
    }
    .el-container:not(.is-vertical) {
      flex-direction: column;
    }
    .el-header {
      height: auto !important;
    }
    .el-footer {
      height: auto !important;
      padding: 0 !important;
    }
    #main-container > .el-container {
      padding-top: 10px;
    }
    #main-container .el-main {
      height: auto;
      min-height: calc(100vh - 136px);
      margin: 0 10px 0;
      overflow-x: hidden;
    }
    .el-container > .el-main {
      min-width: 0;
    }
    .el-aside {
      width: 100% !important;
    }
    .el-aside .el-menu {
      display: flex;
      height: auto;
      border-right: none;
    }
    .el-aside .el-menu-item {
      flex: 1;
      height: 44px;
      line-height: 44px;
      padding: 0 10px !important;
      text-align: center;
    }
    .el-form .el-col {
      width: 100% !important;
      float: none;
    }
    .el-form .el-select {
      width: 100%;
    }
    .el-form-item__label {
      float: none !important;
      display: block;
      width: auto !important;
      text-align: left !important;
      padding: 0 0 4px 0 !important;
      line-height: 20px !important;
    }
    .el-form-item__content {
      margin-left: 0 !important;
    }
    .el-form--inline .el-form-item {
      display: block;
      width: 100%;
      margin-right: 0;
    }
    .el-form--inline .el-form-item__content {
      display: block;
      width: 100%;
    }
    .el-form--inline .el-input,
    .el-form--inline .el-select {
      width: 100%;
    }
    .el-dialog {
      width: 90% !important;
      margin-top: 8vh !important;
    }
    .responsive-form {
      width: 100% !important;
      max-width: 100% !important;
    }
    .el-dialog .el-col {
      width: 100% !important;
      float: none;
    }
    .el-message-box {
      width: 85% !important;
      max-width: 420px;
    }
    .el-pagination {
      display: flex;
      flex-wrap: wrap;
      justify-content: center;
      align-items: center;
      white-space: normal;
      padding: 8px 0;
    }
    .el-pagination__sizes,
    .el-pagination__total {
      margin: 2px 0;
    }
    .table-scroll {
      overflow-x: auto;
      -webkit-overflow-scrolling: touch;
    }
    .table-scroll .el-table {
      min-width: 768px;
    }
    .action-row .el-col {
      width: auto !important;
      flex: none;
    }
    .action-row .el-col + .el-col {
      margin-left: 8px;
    }
    .action-row .el-button + .el-button {
      margin-left: 0;
    }
    .el-tag {
      margin: 0 6px 6px 0;
    }
  }
</style>
