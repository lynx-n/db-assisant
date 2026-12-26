<template>
  <div class="login-container">
    <div class="login-content">
      <!-- 左侧图片区域 -->
      <div class="login-banner">
        <div class="banner-content">
          <img src="../assets/login-bg.svg" alt="Banner" class="banner-img" />
          
          <!-- 动态浮动元素 -->
          <div class="floating-elements">
            <div class="floating-element" style="top: 15%; left: 20%;">
              <database-outlined class="icon-large" />
            </div>
            <div class="floating-element" style="top: 25%; left: 75%;">
              <safety-outlined class="icon-large" />
            </div>
            <div class="floating-element" style="top: 65%; left: 15%;">
              <cloud-server-outlined class="icon-large" />
            </div>
            <div class="floating-element" style="top: 70%; left: 80%;">
              <bar-chart-outlined class="icon-large" />
            </div>
            
            <!-- 数据库图标 -->
            <div class="db-icons">
              <img src="../assets/db-icons.svg" alt="Database Icons" class="db-icons-img" />
            </div>
          </div>
          
          <div class="banner-text">
            <div class="brand-name">
              <database-outlined class="brand-icon" />
              <h1>数据库助手</h1>
            </div>
            <p>专业的数据库运维管理平台</p>
            <div class="banner-features">
              <div class="feature-item">
                <check-circle-outlined />
                <span>多类型数据库支持</span>
              </div>
              <div class="feature-item">
                <check-circle-outlined />
                <span>智能健康巡检</span>
              </div>
              <div class="feature-item">
                <check-circle-outlined />
                <span>安全数据变更</span>
              </div>
              <div class="feature-item">
                <check-circle-outlined />
                <span>实时监控告警</span>
              </div>
            </div>
          </div>
        </div>
      </div>
      
      <!-- 右侧登录表单区域 -->
      <div class="login-form-container">
        <div class="login-card">
          <div class="login-header">
            <img src="../assets/logo.svg" alt="Logo" class="login-logo" />
            <h1 class="login-title">欢迎登录</h1>
            <p class="login-subtitle">请使用您的账号和密码登录系统</p>
          </div>
          
          <div class="login-card-content">
            <a-form
              :model="loginForm"
              @finish="handleSubmit"
              class="login-form"
            >
        <a-form-item
          name="username"
          :rules="[{ required: true, message: '请输入用户名' }]"
        >
          <a-input 
            v-model:value="loginForm.username"
            size="large"
            placeholder="用户名"
          >
            <template #prefix>
              <user-outlined />
            </template>
          </a-input>
        </a-form-item>
        
        <a-form-item
          name="password"
          :rules="[{ required: true, message: '请输入密码' }]"
        >
          <a-input-password
            v-model:value="loginForm.password"
            size="large"
            placeholder="密码"
          >
            <template #prefix>
              <lock-outlined />
            </template>
          </a-input-password>
        </a-form-item>
        
        <a-form-item>
          <a-row :gutter="16">
            <a-col :span="16">
              <a-input
                v-model:value="loginForm.captcha"
                size="large"
                placeholder="验证码"
              >
                <template #prefix>
                  <safety-outlined />
                </template>
              </a-input>
            </a-col>
            <a-col :span="8">
              <div class="captcha-img" @click="refreshCaptcha">
                <img :src="captchaUrl" alt="验证码" />
              </div>
            </a-col>
          </a-row>
        </a-form-item>
        
        <a-form-item>
          <a-checkbox v-model:checked="loginForm.remember">
            记住我
          </a-checkbox>
          <a class="login-form-forgot" href="#">
            忘记密码
          </a>
        </a-form-item>
        
        <a-form-item>
          <a-button
            type="primary"
            html-type="submit"
            size="large"
            :loading="loading"
            block
            class="login-button"
          >
            <transition name="button-text" mode="out-in">
              <span v-if="!loading" key="login-text">登录</span>
              <span v-else key="loading-text">正在登录...</span>
            </transition>
          </a-button>
        </a-form-item>
            </a-form>
            
            <div class="login-extra">
              <p>没有账号？ <a href="#">联系管理员</a></p>
              <p>遇到问题？ <a href="#">查看帮助</a></p>
            </div>
          </div>
        </div>
      </div>
    </div>
    
    <div class="login-footer">
      <p>Copyright © 2025 数据库助手 All Rights Reserved.</p>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive } from 'vue';
import { useRouter } from 'vue-router';
import { message } from 'ant-design-vue';
import { 
  UserOutlined, 
  LockOutlined, 
  SafetyOutlined, 
  CheckCircleOutlined,
  DatabaseOutlined,
  CloudServerOutlined,
  BarChartOutlined
} from '@ant-design/icons-vue';

const router = useRouter();
const loading = ref(false);
const captchaUrl = ref(new URL('../assets/captcha.svg', import.meta.url).href);

const loginForm = reactive({
  username: 'admin',
  password: 'admin123',
  captcha: 'ABC123',
  remember: true
});

// 刷新验证码
const refreshCaptcha = () => {
  // 添加时间戳参数模拟验证码刷新
  captchaUrl.value = new URL('../assets/captcha.svg', import.meta.url).href + '?t=' + Date.now();
};

// 处理登录表单提交
const handleSubmit = async (values) => {
  try {
    loading.value = true;
    
    // 模拟登录请求
    await new Promise(resolve => setTimeout(resolve, 1000));
    
    // 这里应该调用实际的登录API
    // const response = await api.login(values);
    
    // 模拟登录成功
    message.success('登录成功');
    
    // 存储登录状态和token
    localStorage.setItem('token', 'mock-token');
    localStorage.setItem('user', JSON.stringify({
      id: 1,
      username: values.username,
      name: '陈思远',
      role: 'admin'
    }));
    
    // 添加延时，确保状态更新完成
    await new Promise(resolve => setTimeout(resolve, 100));
    
    // 触发一个自定义事件，通知应用登录状态已更新
    window.dispatchEvent(new Event('login-state-changed'));
    
    // 获取重定向地址（如果有）
    const redirectPath = router.currentRoute.value.query.redirect || '/instance/list';
    
    // 跳转到重定向地址或首页
    router.push(redirectPath);
  } catch (error) {
    message.error('登录失败: ' + (error.message || '未知错误'));
  } finally {
    loading.value = false;
  }
};
</script>

<style scoped>
.login-container {
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
  min-height: 100vh;
  background: #f0f2f5;
  padding: 0;
  margin: 0;
  position: relative;
}

.login-content {
  display: flex;
  width: 100%;
  height: 100vh;
  max-height: 100vh;
  overflow: hidden;
}

/* 左侧图片区域样式 */
.login-banner {
  flex: 1;
  background: linear-gradient(135deg, #1890ff 0%, #0050b3 100%);
  display: flex;
  align-items: center;
  justify-content: center;
  position: relative;
  overflow: hidden;
}

.banner-content {
  position: relative;
  width: 100%;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
}

.banner-img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  opacity: 0.8;
}

/* 浮动元素样式 */
.floating-elements {
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  z-index: 1;
  pointer-events: none;
}

.floating-element {
  position: absolute;
  animation: float 6s ease-in-out infinite;
  opacity: 0.6;
}

.floating-element:nth-child(2) {
  animation-delay: 1s;
  animation-duration: 8s;
}

.floating-element:nth-child(3) {
  animation-delay: 2s;
  animation-duration: 7s;
}

.floating-element:nth-child(4) {
  animation-delay: 3s;
  animation-duration: 9s;
}

.icon-large {
  font-size: 36px;
  color: white;
  opacity: 0.7;
}

/* 数据库图标 */
.db-icons {
  position: absolute;
  top: 60%;
  left: 50%;
  transform: translate(-50%, -50%);
  width: 80%;
  max-width: 400px;
  opacity: 0.2;
  animation: pulse 8s ease-in-out infinite;
}

.db-icons-img {
  width: 100%;
  height: auto;
}

/* 文字区域样式 */
.banner-text {
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
  justify-content: center;
  padding-left: 10%;
  color: white;
  z-index: 2;
}

.brand-name {
  display: flex;
  align-items: center;
  gap: 16px;
  margin-bottom: 16px;
}

.brand-icon {
  font-size: 42px;
  color: white;
  animation: pulse 2s ease-in-out infinite;
}

.banner-text h1 {
  font-size: 42px;
  font-weight: 600;
  margin-bottom: 0;
  text-shadow: 0 2px 4px rgba(0, 0, 0, 0.2);
}

.banner-text p {
  font-size: 20px;
  margin-bottom: 40px;
  opacity: 0.9;
  text-shadow: 0 1px 2px rgba(0, 0, 0, 0.2);
}

.banner-features {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.feature-item {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 16px;
  transition: all 0.3s ease;
}

.feature-item:hover {
  transform: translateX(5px);
}

.feature-item .anticon {
  font-size: 18px;
  color: #fff;
  background: rgba(255, 255, 255, 0.2);
  border-radius: 50%;
  padding: 5px;
  display: flex;
  align-items: center;
  justify-content: center;
}

/* 动画定义 */
@keyframes float {
  0% {
    transform: translateY(0px) rotate(0deg);
  }
  50% {
    transform: translateY(-20px) rotate(5deg);
  }
  100% {
    transform: translateY(0px) rotate(0deg);
  }
}

@keyframes pulse {
  0% {
    opacity: 0.2;
    transform: translate(-50%, -50%) scale(1);
  }
  50% {
    opacity: 0.3;
    transform: translate(-50%, -50%) scale(1.05);
  }
  100% {
    opacity: 0.2;
    transform: translate(-50%, -50%) scale(1);
  }
}

/* 右侧登录表单区域样式 */
.login-form-container {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  background: white;
  padding: 40px;
  position: relative;
  overflow: hidden;
}

.login-form-container::before {
  content: '';
  position: absolute;
  top: -10%;
  right: -10%;
  width: 300px;
  height: 300px;
  background: linear-gradient(135deg, rgba(24, 144, 255, 0.1) 0%, rgba(24, 144, 255, 0.05) 100%);
  border-radius: 50%;
  z-index: 0;
}

.login-form-container::after {
  content: '';
  position: absolute;
  bottom: -10%;
  left: -10%;
  width: 200px;
  height: 200px;
  background: linear-gradient(135deg, rgba(24, 144, 255, 0.08) 0%, rgba(24, 144, 255, 0.03) 100%);
  border-radius: 50%;
  z-index: 0;
}

.login-card {
  width: 100%;
  max-width: 420px;
  background: white;
  border-radius: 12px;
  padding: 30px;
  box-shadow: 0 10px 30px rgba(0, 0, 0, 0.05);
  position: relative;
  z-index: 1;
  transition: all 0.3s ease;
}

.login-card:hover {
  box-shadow: 0 15px 35px rgba(0, 0, 0, 0.1);
  transform: translateY(-5px);
}

.login-header {
  text-align: center;
  margin-bottom: 30px;
}

.login-logo {
  width: 80px;
  height: 80px;
  margin-bottom: 16px;
  transition: all 0.3s ease;
}

.login-logo:hover {
  transform: rotate(10deg);
}

.login-title {
  font-size: 28px;
  font-weight: 600;
  color: #1890ff;
  margin-bottom: 8px;
}

.login-subtitle {
  font-size: 16px;
  color: rgba(0, 0, 0, 0.45);
}

.login-card-content {
  position: relative;
}

.login-form {
  margin-top: 24px;
}

.login-form-forgot {
  float: right;
  color: #1890ff;
  transition: all 0.3s;
}

.login-form-forgot:hover {
  color: #40a9ff;
  text-decoration: underline;
}

.captcha-img {
  height: 40px;
  border: 1px solid #d9d9d9;
  border-radius: 4px;
  overflow: hidden;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: all 0.3s;
}

.captcha-img:hover {
  border-color: #40a9ff;
  box-shadow: 0 0 0 2px rgba(24, 144, 255, 0.2);
}

.captcha-img img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: all 0.3s;
}

.captcha-img:hover img {
  filter: brightness(1.05);
  transform: scale(1.02);
}

.login-extra {
  margin-top: 24px;
  text-align: center;
  color: rgba(0, 0, 0, 0.45);
  font-size: 14px;
}

.login-extra p {
  margin-bottom: 8px;
}

.login-extra a {
  color: #1890ff;
  transition: all 0.3s;
}

.login-extra a:hover {
  color: #40a9ff;
  text-decoration: underline;
}

.login-footer {
  position: absolute;
  bottom: 20px;
  width: 100%;
  text-align: center;
  color: rgba(0, 0, 0, 0.45);
  font-size: 14px;
  z-index: 10;
}

/* 登录按钮动画 */
.login-button {
  overflow: hidden;
  position: relative;
  transition: all 0.3s ease;
}

.login-button:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(24, 144, 255, 0.3);
}

.login-button:active {
  transform: translateY(0);
  box-shadow: 0 2px 6px rgba(24, 144, 255, 0.2);
}

/* 按钮文字动画 */
.button-text-enter-active,
.button-text-leave-active {
  transition: all 0.2s ease;
}

.button-text-enter-from,
.button-text-leave-to {
  opacity: 0;
  transform: translateY(5px);
}

/* 添加水波纹效果 */
.login-button::after {
  content: '';
  position: absolute;
  top: 50%;
  left: 50%;
  width: 5px;
  height: 5px;
  background: rgba(255, 255, 255, 0.5);
  opacity: 0;
  border-radius: 100%;
  transform: scale(1, 1) translate(-50%, -50%);
  transform-origin: 50% 50%;
}

.login-button:focus:not(:active)::after {
  animation: ripple 0.6s ease-out;
}

@keyframes ripple {
  0% {
    transform: scale(0, 0);
    opacity: 0.5;
  }
  100% {
    transform: scale(20, 20);
    opacity: 0;
  }
}

@media (max-width: 576px) {
  .login-card {
    padding: 24px;
  }
}
</style>
