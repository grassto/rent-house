<template>
  <div class="page login-page">
    <div class="card login-card">
      <h1>中介工作台</h1>
      <p class="subtitle">租房需求调研管理</p>
      <form @submit.prevent="handleLogin">
        <label class="form-label">用户名</label>
        <input v-model="username" class="form-input" placeholder="用户名" required style="margin-bottom:12px" />
        <label class="form-label">密码</label>
        <input v-model="password" type="password" class="form-input" placeholder="密码" required style="margin-bottom:20px" />
        <p v-if="err" class="error">{{ err }}</p>
        <button type="submit" class="btn btn-primary btn-block" :disabled="loading">
          {{ loading ? '登录中...' : '登录' }}
        </button>
      </form>
      <p class="tip">默认账号 admin / admin123（首次启动自动创建）</p>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { login } from '../../api'

const router = useRouter()
const route = useRoute()
const username = ref('')
const password = ref('')
const loading = ref(false)
const err = ref('')

async function handleLogin() {
  loading.value = true
  err.value = ''
  try {
    const { data } = await login(username.value, password.value)
    localStorage.setItem('token', data.token)
    const redirect = route.query.redirect || '/agent'
    router.push(redirect)
  } catch (e) {
    err.value = e.response?.data?.error || '登录失败'
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.login-page {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 100vh;
}
.login-card {
  width: 100%;
  max-width: 400px;
}
.login-card h1 {
  font-size: 22px;
  margin-bottom: 4px;
}
.subtitle {
  color: var(--text-muted);
  font-size: 14px;
  margin-bottom: 24px;
}
.error {
  color: var(--danger);
  font-size: 14px;
  margin-bottom: 12px;
}
.tip {
  margin-top: 16px;
  font-size: 12px;
  color: var(--text-muted);
  text-align: center;
}
</style>
