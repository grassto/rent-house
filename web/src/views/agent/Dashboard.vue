<template>
  <div class="page-wide">
    <header class="top-bar">
      <div>
        <h1>工作台</h1>
        <p v-if="agent">你好，{{ agent.display_name || agent.username }}</p>
      </div>
      <button class="btn btn-outline btn-sm" @click="logout">退出</button>
    </header>

    <div class="card" style="margin-bottom:16px">
      <h2 class="section-title">生成调研链接</h2>
      <p class="hint">复制链接，租客点选即可完成调研</p>
      <label class="form-label">客户备注（仅自己可见，选填）</label>
      <input v-model="linkLabel" class="form-input" placeholder="如：张先生-5月" style="margin-bottom:12px" />
      <button class="btn btn-primary btn-block" :disabled="creating" @click="createLink">
        {{ creating ? '生成中...' : '生成链接' }}
      </button>
      <div v-if="newLink" class="link-box">
        <p class="link-url">{{ newLink.url }}</p>
        <button class="btn btn-primary" @click="copyLink(newLink.url)">复制链接</button>
      </div>
    </div>

    <div class="card">
      <div class="section-header">
        <h2 class="section-title">最近需求</h2>
        <router-link to="/agent/submissions" class="link-more">查看全部 →</router-link>
      </div>
      <div v-if="loading" class="empty">加载中...</div>
      <div v-else-if="submissions.length === 0" class="empty">暂无提交，快去发链接吧</div>
      <ul v-else class="sub-list">
        <li v-for="s in submissions" :key="s.id" @click="$router.push(`/agent/submissions/${s.id}`)">
          <div class="sub-main">
            <span class="sub-title">{{ s.summary || '新需求' }}</span>
            <span :class="['status-badge', `status-${s.status}`]">{{ statusText(s.status) }}</span>
          </div>
          <p class="sub-meta">{{ formatTime(s.created_at) }} · {{ s.contact_phone || s.contact_name || '未留联系方式' }}</p>
        </li>
      </ul>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { getMe, createSurveyLink, listSubmissions } from '../../api'

const router = useRouter()
const agent = ref(null)
const linkLabel = ref('')
const newLink = ref(null)
const creating = ref(false)
const submissions = ref([])
const loading = ref(true)

const statusMap = { pending: '待跟进', contacted: '已联系', closed: '已成交' }
function statusText(s) { return statusMap[s] || s }
function formatTime(t) {
  if (!t) return ''
  return new Date(t).toLocaleString('zh-CN', { month: 'numeric', day: 'numeric', hour: '2-digit', minute: '2-digit' })
}

async function createLink() {
  creating.value = true
  try {
    const { data } = await createSurveyLink(linkLabel.value)
    newLink.value = data
    linkLabel.value = ''
  } catch (e) {
    alert(e.response?.data?.error || '生成失败')
  } finally {
    creating.value = false
  }
}

async function copyLink(url) {
  try {
    await navigator.clipboard.writeText(url)
    alert('已复制到剪贴板')
  } catch {
    prompt('请手动复制链接：', url)
  }
}

function logout() {
  localStorage.removeItem('token')
  router.push('/agent/login')
}

onMounted(async () => {
  try {
    const [me, subs] = await Promise.all([
      getMe(),
      listSubmissions({ page: 1, page_size: 5 }),
    ])
    agent.value = me.data
    submissions.value = subs.data.items || []
  } catch {
    router.push('/agent/login')
  } finally {
    loading.value = false
  }
})
</script>

<style scoped>
.top-bar {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 20px;
}
.top-bar h1 { font-size: 24px; }
.top-bar p { color: var(--text-muted); font-size: 14px; }
.btn-sm { padding: 8px 14px; font-size: 14px; }
.section-title { font-size: 17px; margin-bottom: 8px; }
.hint { color: var(--text-muted); font-size: 13px; margin-bottom: 12px; }
.link-box {
  margin-top: 16px;
  padding: 12px;
  background: #f9fafb;
  border-radius: 8px;
}
.link-url {
  word-break: break-all;
  font-size: 13px;
  color: var(--primary);
  margin-bottom: 10px;
}
.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
}
.link-more { font-size: 14px; color: var(--primary); text-decoration: none; }
.empty { text-align: center; color: var(--text-muted); padding: 24px; }
.sub-list { list-style: none; }
.sub-list li {
  padding: 14px 0;
  border-bottom: 1px solid var(--border);
  cursor: pointer;
}
.sub-list li:last-child { border-bottom: none; }
.sub-main { display: flex; justify-content: space-between; align-items: center; gap: 8px; }
.sub-title { font-weight: 500; }
.sub-meta { font-size: 13px; color: var(--text-muted); margin-top: 4px; }
</style>
