<template>
  <div class="page-wide">
    <header class="top-bar">
      <router-link to="/agent/submissions" class="back">← 需求列表</router-link>
      <h1>需求详情</h1>
    </header>

    <div v-if="loading" class="card empty">加载中...</div>
    <template v-else-if="sub">
      <div class="card" style="margin-bottom:16px">
        <div class="detail-header">
          <h2>{{ sub.summary || '租房需求' }}</h2>
          <span :class="['status-badge', `status-${sub.status}`]">{{ statusText(sub.status) }}</span>
        </div>
        <p class="meta">提交时间：{{ formatTime(sub.created_at) }}</p>
        <p v-if="sub.link_label" class="meta">链接备注：{{ sub.link_label }}</p>
        <p v-if="sub.contact_name || sub.contact_phone" class="meta contact">
          联系：{{ sub.contact_name }} {{ sub.contact_phone }}
        </p>
      </div>

      <div class="card" style="margin-bottom:16px">
        <h3 class="section-title">调研详情</h3>
        <dl class="detail-list">
          <template v-for="row in detailRows" :key="row.label">
            <dt>{{ row.label }}</dt>
            <dd>{{ row.value || '—' }}</dd>
          </template>
        </dl>
      </div>

      <div class="card">
        <h3 class="section-title">跟进</h3>
        <label class="form-label">状态</label>
        <select v-model="form.status" class="form-input" style="margin-bottom:12px">
          <option value="pending">待跟进</option>
          <option value="contacted">已联系</option>
          <option value="closed">已成交</option>
        </select>
        <label class="form-label">备注</label>
        <textarea v-model="form.agent_note" class="form-input" rows="3" placeholder="跟进记录..." style="margin-bottom:12px;resize:vertical" />
        <button class="btn btn-primary btn-block" :disabled="saving" @click="save">
          {{ saving ? '保存中...' : '保存' }}
        </button>
      </div>
    </template>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { getSubmission, updateSubmission } from '../../api'

const route = useRoute()
const sub = ref(null)
const loading = ref(true)
const saving = ref(false)
const form = ref({ status: 'pending', agent_note: '' })

const statusMap = { pending: '待跟进', contacted: '已联系', closed: '已成交' }
function statusText(s) { return statusMap[s] || s }
function formatTime(t) {
  if (!t) return ''
  return new Date(t).toLocaleString('zh-CN')
}

const answers = computed(() => {
  if (!sub.value?.answers) return {}
  try {
    return typeof sub.value.answers === 'string'
      ? JSON.parse(sub.value.answers)
      : sub.value.answers
  } catch {
    return {}
  }
})

const detailRows = computed(() => {
  const a = answers.value
  return [
    { label: '找房位置', value: formatArray(a.locations, a.location_other) },
    { label: '预算', value: a.budget },
    { label: '租赁方式', value: a.rent_type },
    { label: '户型', value: joinArr(a.room_types) },
    { label: '装修', value: joinArr(a.furnish_types) },
    { label: '其他偏好', value: joinArr(a.extra_tags) },
    { label: '距地铁', value: a.subway_distance },
    { label: '入住时间', value: a.move_in },
    { label: '停车', value: a.parking },
  ]
})

function joinArr(arr) {
  return Array.isArray(arr) && arr.length ? arr.join('、') : ''
}
function formatArray(arr, other) {
  const parts = Array.isArray(arr) ? [...arr] : []
  if (other) parts.push(other)
  return parts.join('、') || ''
}

async function load() {
  loading.value = true
  try {
    const { data } = await getSubmission(route.params.id)
    sub.value = data
    form.value = { status: data.status, agent_note: data.agent_note || '' }
  } catch {
    alert('加载失败')
  } finally {
    loading.value = false
  }
}

async function save() {
  saving.value = true
  try {
    const { data } = await updateSubmission(route.params.id, form.value)
    sub.value = data
    alert('已保存')
  } catch (e) {
    alert(e.response?.data?.error || '保存失败')
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>

<style scoped>
.top-bar { margin-bottom: 16px; }
.back { color: var(--primary); text-decoration: none; font-size: 14px; display: block; margin-bottom: 8px; }
.top-bar h1 { font-size: 22px; }
.detail-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
  margin-bottom: 8px;
}
.detail-header h2 { font-size: 18px; }
.meta { font-size: 14px; color: var(--text-muted); margin-top: 4px; }
.contact { color: var(--text); font-weight: 500; }
.section-title { font-size: 16px; margin-bottom: 12px; }
.detail-list {
  display: grid;
  grid-template-columns: 90px 1fr;
  gap: 10px 12px;
  font-size: 14px;
}
.detail-list dt { color: var(--text-muted); }
.detail-list dd { word-break: break-all; }
.empty { text-align: center; padding: 32px; color: var(--text-muted); }
</style>
