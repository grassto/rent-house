import axios from 'axios'

const api = axios.create({ baseURL: '/api' })

api.interceptors.request.use((config) => {
  const token = localStorage.getItem('token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

api.interceptors.response.use(
  (res) => res,
  (err) => {
    if (err.response?.status === 401) {
      localStorage.removeItem('token')
      if (window.location.pathname.startsWith('/agent') && !window.location.pathname.includes('/login')) {
        window.location.href = '/agent/login'
      }
    }
    return Promise.reject(err)
  }
)

export const login = (username, password) =>
  api.post('/auth/login', { username, password })

export const getMe = () => api.get('/agent/me')

export const createSurveyLink = (label) =>
  api.post('/survey-links', { label })

export const listSurveyLinks = () => api.get('/survey-links')

export const listSubmissions = (params) =>
  api.get('/submissions', { params })

export const getSubmission = (id) => api.get(`/submissions/${id}`)

export const updateSubmission = (id, data) =>
  api.patch(`/submissions/${id}`, data)

export const getPublicSurvey = (token) =>
  api.get(`/public/survey/${token}`)

export const submitSurvey = (token, data) =>
  api.post(`/public/survey/${token}`, data)

export default api
