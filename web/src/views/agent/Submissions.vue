<template>
  <div class="page-wide">
    <header class="top-bar">
      <router-link to="/agent" class="back">← 工作台</router-link>
      <h1>需求列表</h1>
    </header>

    <div class="filter-bar">
      <button
        v-for="f in filters"
        :key="f.value"
        type="button"
        class="chip"
        :class="{ active: status === f.value }"
        @click="setFilter(f.value)"
      >{{ f.label }}</button>
    </div>

    <div class="card">
      <div v-if="loading" class="empty">加载中...</div>
      <div v-else-if="items.length === 0" class="empty">暂无记录</div>
      <ul v-else class="sub-list">
        <li v-for="s in items" :key="s.id" @click="$router.push(`/agent/submissions/${s.id}`)">
          <div class="sub-main">
            <span class="sub-title">{{ s.summary || '新需求' }}</span>
            <span :class="['status-badge', `status-${s.status}`]">{{ statusText(s.status) }}</span>
          </div>
          <p class="sub-meta">
            {{ formatTime(s.created_at) }}
            <span v-if="s.link_label"> · {{ s.link_label }}</span>
            · {{ s.contact_phone || s.contact_name || '未留联系方式' }}
          </p>
        </li>
      </ul>
      <div v-if="total > pageSize" class="pager">
        <button class="btn btn-outline" :disabled="page <= 1" @click="load(page - 1)">上一页</button>
        <span>{{ page }} / {{ totalPages }}</span>
        <button class="btn btn-outline" :disabled="page >= totalPages" @click="load(page + 1)">下一页</button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { listSubmissions } from '../../api'

const filters = [
  { label: '全部', value: '' },
  { label: '待跟进', value: 'pending' },
  { label: '已联系', value: 'contacted' },
  { label: '已成交', value: 'closed' },
]
const status = ref('')
const items = ref([])
const loading = ref(true)
const page = ref(1)
const pageSize = 20
const total = ref(0)

const totalPages = computed(() => Math.max(1, Math.ceil(total.value / pageSize)))
const statusMap = { pending: '待跟进', contacted: '已联系', closed: '已成交' }
function statusText(s) { return statusMap[s] || s }
function formatTime(t) {
  if (!t) return ''
  return new Date(t).toLocaleString('zh-CN')
}

function setFilter(v) {
  status.value = v
  load(1)
}

async function load(p = 1) {
  loading.value = true
  page.value = p
  try {
    const { data } = await listSubmissions({
      status: status.value || undefined,
      page: page.value,
      page_size: pageSize,
    })
    items.value = data.items || []
    total.value = data.total || 0
  } finally {
    loading.value = false
  }
}

onMounted(() => load(1))
</script>

<style scoped>
.top-bar { margin-bottom: 16px; }
.back { color: var(--primary); text-decoration: none; font-size: 14px; display: block; margin-bottom: 8px; }
.top-bar h1 { font-size: 22px; }
.filter-bar {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 16px;
}
.empty { text-align: center; color: var(--text-muted); padding: 32px; }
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
.pager {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 16px;
  margin-top: 16px;
  padding-top: 16px;
  border-top: 1px solid var(--border);
}
</style>
