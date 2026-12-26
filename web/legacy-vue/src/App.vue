<template>
  <!-- 使用过渡效果包裹整个应用 -->
  <transition name="fade" mode="out-in">
    <!-- 根据登录状态显示不同的布局 -->
    <MainLayout v-if="isLoggedIn" key="main-layout">
      <router-view v-slot="{ Component }">
        <transition name="slide-fade" mode="out-in">
          <component :is="Component" />
        </transition>
      </router-view>
    </MainLayout>
    <div v-else key="login-layout" class="login-layout">
      <router-view v-slot="{ Component }">
        <transition name="zoom-fade" mode="out-in">
          <component :is="Component" />
        </transition>
      </router-view>
    </div>
  </transition>
</template>

<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import MainLayout from './layouts/MainLayout.vue'

const router = useRouter()
const route = useRoute()

// 使用ref而非computed，因为我们需要在组件挂载时和路由变化时主动更新它
const isLoggedIn = ref(!!localStorage.getItem('token'))

// 添加事件监听器
onMounted(() => {
  // 监听storage变化
  window.addEventListener('storage', checkLoginStatus)
  // 监听自定义登录状态变化事件
  window.addEventListener('login-state-changed', checkLoginStatus)
  // 每500ms检查一次登录状态，确保状态同步
  const interval = setInterval(checkLoginStatus, 500)
  
  // 组件卸载时清除事件监听器和定时器
  return () => {
    window.removeEventListener('storage', checkLoginStatus)
    window.removeEventListener('login-state-changed', checkLoginStatus)
    clearInterval(interval)
  }
})

// 检查登录状态
const checkLoginStatus = () => {
  isLoggedIn.value = !!localStorage.getItem('token')
}

// 监听路由变化，强制未登录用户访问登录页
watch(() => route.path, (newPath) => {
  // 检查登录状态
  checkLoginStatus()
  
  // 如果未登录且尝试访问非登录页面，重定向到登录页
  if (!isLoggedIn.value && newPath !== '/login') {
    router.push({ path: '/login', query: { redirect: newPath } })
  }
  // 如果已登录但访问登录页，重定向到实例列表页
  else if (isLoggedIn.value && newPath === '/login') {
    router.push('/instance/list')
  }
}, { immediate: true })

// 组件挂载时检查登录状态
onMounted(() => {
  if (!isLoggedIn.value && route.path !== '/login') {
    router.push({ path: '/login', query: { redirect: route.path } })
  }
})
</script>

<style>
#app {
  height: 100vh;
  margin: 0;
  padding: 0;
}

body {
  margin: 0;
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, 'Noto Sans', sans-serif;
}

/* 登录布局样式 */
.login-layout {
  min-height: 100vh;
  width: 100%;
}

/* 整体淡入淡出效果 */
.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.3s ease;
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}

/* 内容区域滑动淡入淡出效果 */
.slide-fade-enter-active,
.slide-fade-leave-active {
  transition: all 0.3s ease;
}

.slide-fade-enter-from {
  opacity: 0;
  transform: translateX(20px);
}

.slide-fade-leave-to {
  opacity: 0;
  transform: translateX(-20px);
}

/* 登录页缩放淡入淡出效果 */
.zoom-fade-enter-active,
.zoom-fade-leave-active {
  transition: all 0.4s cubic-bezier(0.34, 0.69, 0.1, 1);
}

.zoom-fade-enter-from {
  opacity: 0;
  transform: scale(0.95);
}

.zoom-fade-leave-to {
  opacity: 0;
  transform: scale(1.05);
}
</style>
