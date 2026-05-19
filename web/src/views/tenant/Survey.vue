<template>
  <div v-if="loading" class="page">加载中...</div>
  <div v-else-if="error" class="page">
    <div class="card" style="text-align:center;padding:40px 20px">
      <p style="font-size:48px;margin-bottom:12px">😕</p>
      <p>{{ error }}</p>
    </div>
  </div>
  <div v-else-if="submitted" class="page">
    <div class="card" style="text-align:center;padding:48px 24px">
      <p style="font-size:56px;margin-bottom:16px">✅</p>
      <h2 style="margin-bottom:8px">提交成功</h2>
      <p style="color:var(--text-muted)">已收到您的租房需求，会尽快联系您</p>
    </div>
  </div>
  <div v-else class="page">
    <header class="survey-header">
      <h1>租房需求调研</h1>
      <div class="progress">
        <div class="progress-bar" :style="{ width: progressPercent + '%' }" />
      </div>
      <p class="step-label">第 {{ step + 1 }} / {{ steps.length }} 步 · {{ steps[step].title }}</p>
    </header>

    <div class="card step-card">
      <!-- 位置 -->
      <template v-if="step === 0">
        <p class="hint">可多选</p>
        <div class="chip-group">
          <button
            v-for="loc in options.locations"
            :key="loc"
            type="button"
            class="chip"
            :class="{ active: form.locations.includes(loc) }"
            @click="toggleArray(form.locations, loc)"
          >{{ loc }}</button>
        </div>
        <label class="form-label" style="margin-top:16px">其他位置（选填）</label>
        <input v-model="form.location_other" class="form-input" placeholder="如：XX地铁站附近" />
      </template>

      <!-- 预算 -->
      <template v-if="step === 1">
        <div class="chip-group">
          <button
            v-for="b in options.budget_ranges"
            :key="b.label"
            type="button"
            class="chip"
            :class="{ active: form.budget === b.label }"
            @click="form.budget = b.label"
          >{{ b.label }}</button>
        </div>
      </template>

      <!-- 房屋需求 -->
      <template v-if="step === 2">
        <p class="hint">租赁方式</p>
        <div class="chip-group" style="margin-bottom:16px">
          <button
            v-for="t in options.rent_types"
            :key="t"
            type="button"
            class="chip"
            :class="{ active: form.rent_type === t }"
            @click="form.rent_type = t"
          >{{ t }}</button>
        </div>
        <p class="hint">户型</p>
        <div class="chip-group" style="margin-bottom:16px">
          <button
            v-for="r in options.room_types"
            :key="r"
            type="button"
            class="chip"
            :class="{ active: form.room_types.includes(r) }"
            @click="toggleArray(form.room_types, r)"
          >{{ r }}</button>
        </div>
        <p class="hint">装修</p>
        <div class="chip-group" style="margin-bottom:16px">
          <button
            v-for="f in options.furnish_types"
            :key="f"
            type="button"
            class="chip"
            :class="{ active: form.furnish_types.includes(f) }"
            @click="toggleArray(form.furnish_types, f)"
          >{{ f }}</button>
        </div>
        <p class="hint">其他偏好（可多选）</p>
        <div class="chip-group">
          <button
            v-for="t in options.extra_tags"
            :key="t"
            type="button"
            class="chip"
            :class="{ active: form.extra_tags.includes(t) }"
            @click="toggleArray(form.extra_tags, t)"
          >{{ t }}</button>
        </div>
      </template>

      <!-- 地铁 -->
      <template v-if="step === 3">
        <div class="chip-group">
          <button
            v-for="d in options.subway_distances"
            :key="d"
            type="button"
            class="chip"
            :class="{ active: form.subway_distance === d }"
            @click="form.subway_distance = d"
          >{{ d }}</button>
        </div>
      </template>

      <!-- 入住 -->
      <template v-if="step === 4">
        <div class="chip-group" style="margin-bottom:16px">
          <button
            v-for="m in options.move_in_options"
            :key="m"
            type="button"
            class="chip"
            :class="{ active: form.move_in === m }"
            @click="form.move_in = m"
          >{{ m }}</button>
        </div>
        <template v-if="form.move_in === '指定日期'">
          <label class="form-label">选择日期</label>
          <input v-model="form.move_in_date" type="date" class="form-input" />
        </template>
      </template>

      <!-- 停车 -->
      <template v-if="step === 5">
        <div class="chip-group">
          <button
            v-for="p in options.parking_options"
            :key="p"
            type="button"
            class="chip"
            :class="{ active: form.parking === p }"
            @click="form.parking = p"
          >{{ p }}</button>
        </div>
      </template>

      <!-- 联系方式 -->
      <template v-if="step === 6">
        <p class="hint">选填，填写后更方便联系您</p>
        <label class="form-label">姓名</label>
        <input v-model="form.contact_name" class="form-input" placeholder="您的称呼" style="margin-bottom:12px" />
        <label class="form-label">手机号</label>
        <input v-model="form.contact_phone" type="tel" class="form-input" placeholder="11位手机号" maxlength="11" />
      </template>
    </div>

    <div class="bottom-bar">
      <button v-if="step > 0" type="button" class="btn btn-outline" @click="step--">上一步</button>
      <button
        v-if="step < steps.length - 1"
        type="button"
        class="btn btn-primary"
        :disabled="!canNext"
        @click="step++"
      >下一步</button>
      <button
        v-else
        type="button"
        class="btn btn-primary"
        :disabled="submitting || !canNext"
        @click="submit"
      >{{ submitting ? '提交中...' : '提交' }}</button>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { getPublicSurvey, submitSurvey } from '../../api'

const route = useRoute()
const token = route.params.token

const loading = ref(true)
const error = ref('')
const submitted = ref(false)
const submitting = ref(false)
const options = ref({
  locations: [],
  budget_ranges: [],
  rent_types: [],
  room_types: [],
  furnish_types: [],
  extra_tags: [],
  subway_distances: [],
  move_in_options: [],
  parking_options: [],
})

const steps = [
  { title: '找房位置' },
  { title: '预算范围' },
  { title: '房屋需求' },
  { title: '距地铁' },
  { title: '入住时间' },
  { title: '停车' },
  { title: '联系方式' },
]
const step = ref(0)

const form = ref({
  locations: [],
  location_other: '',
  budget: '',
  rent_type: '',
  room_types: [],
  furnish_types: [],
  extra_tags: [],
  subway_distance: '',
  move_in: '',
  move_in_date: '',
  parking: '',
  contact_name: '',
  contact_phone: '',
})

const progressPercent = computed(() => ((step.value + 1) / steps.length) * 100)

const canNext = computed(() => {
  switch (step.value) {
    case 0:
      return form.value.locations.length > 0 || form.value.location_other.trim()
    case 1:
      return !!form.value.budget
    case 2:
      return !!form.value.rent_type && form.value.room_types.length > 0
    case 3:
      return !!form.value.subway_distance
    case 4:
      if (form.value.move_in === '指定日期') return !!form.value.move_in_date
      return !!form.value.move_in
    case 5:
      return !!form.value.parking
    case 6:
      return true
    default:
      return false
  }
})

function toggleArray(arr, item) {
  const i = arr.indexOf(item)
  if (i >= 0) arr.splice(i, 1)
  else arr.push(item)
}

onMounted(async () => {
  document.title = '租房需求调研'
  const meta = document.querySelector('meta[name="description"]')
  if (meta) meta.content = '填写您的租房需求，将为您精准推荐房源'
  try {
    const { data } = await getPublicSurvey(token)
    options.value = data.options || data
    loading.value = false
  } catch {
    error.value = '链接无效或已过期，请联系获取新链接'
    loading.value = false
  }
})

async function submit() {
  submitting.value = true
  const moveIn = form.value.move_in === '指定日期'
    ? form.value.move_in_date
    : form.value.move_in
  try {
    await submitSurvey(token, {
      answers: {
        locations: form.value.locations,
        location_other: form.value.location_other,
        budget: form.value.budget,
        rent_type: form.value.rent_type,
        room_types: form.value.room_types,
        furnish_types: form.value.furnish_types,
        extra_tags: form.value.extra_tags,
        subway_distance: form.value.subway_distance,
        move_in: moveIn,
        parking: form.value.parking,
      },
      contact_name: form.value.contact_name,
      contact_phone: form.value.contact_phone,
    })
    submitted.value = true
  } catch (e) {
    alert(e.response?.data?.error || '提交失败，请重试')
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped>
.survey-header {
  margin-bottom: 16px;
}
.survey-header h1 {
  font-size: 22px;
  margin-bottom: 4px;
}
.survey-header > p {
  color: var(--text-muted);
  font-size: 14px;
  margin-bottom: 12px;
}
.progress {
  height: 4px;
  background: var(--border);
  border-radius: 2px;
  overflow: hidden;
  margin-bottom: 8px;
}
.progress-bar {
  height: 100%;
  background: var(--primary);
  transition: width 0.2s;
}
.step-label {
  font-size: 13px;
  color: var(--text-muted);
}
.step-card {
  min-height: 200px;
}
.hint {
  font-size: 13px;
  color: var(--text-muted);
  margin-bottom: 10px;
}
</style>
