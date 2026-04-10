import { defineStore } from 'pinia'
import api from '../services/api'

const SETTINGS_KEY = 'domus.settings'
const REWARDS_KEY = 'domus.rewards'

export const useDomusStore = defineStore('domus', {
  state: () => ({
    members: [],
    events: [],
    tasks: [],
    lists: [],
    products: [],
    shoppingLists: [],
    recipes: [],
    mealPlans: [],
    rewards: {
      stars: 0
    },
    settings: {
      parentalLock: false,
      sleepStart: '22:00',
      sleepEnd: '06:30',
      calendarViewMode: 'week',
      weatherLocation: 'Home'
    }
  }),
  getters: {
    isSleepModeNow(state) {
      const now = new Date()
      const currentMinutes = now.getHours() * 60 + now.getMinutes()

      const [startHour, startMinute] = state.settings.sleepStart.split(':').map(Number)
      const [endHour, endMinute] = state.settings.sleepEnd.split(':').map(Number)
      const startMinutes = startHour * 60 + startMinute
      const endMinutes = endHour * 60 + endMinute

      if (startMinutes === endMinutes) {
        return false
      }

      // Supports schedules crossing midnight (e.g., 22:00 -> 06:30).
      if (startMinutes < endMinutes) {
        return currentMinutes >= startMinutes && currentMinutes < endMinutes
      }
      return currentMinutes >= startMinutes || currentMinutes < endMinutes
    }
  },
  actions: {
    hydratePreferences() {
      const savedSettings = localStorage.getItem(SETTINGS_KEY)
      const savedRewards = localStorage.getItem(REWARDS_KEY)

      if (savedSettings) {
        this.settings = { ...this.settings, ...JSON.parse(savedSettings) }
      }
      if (savedRewards) {
        this.rewards = { ...this.rewards, ...JSON.parse(savedRewards) }
      }
    },
    persistPreferences() {
      localStorage.setItem(SETTINGS_KEY, JSON.stringify(this.settings))
      localStorage.setItem(REWARDS_KEY, JSON.stringify(this.rewards))
    },
    setParentalLock(enabled) {
      this.settings.parentalLock = enabled
      this.persistPreferences()
    },
    setSleepWindow(start, end) {
      this.settings.sleepStart = start
      this.settings.sleepEnd = end
      this.persistPreferences()
    },
    setCalendarViewMode(mode) {
      this.settings.calendarViewMode = mode
      this.persistPreferences()
    },
    setWeatherLocation(location) {
      this.settings.weatherLocation = location || 'Home'
      this.persistPreferences()
    },
    addStar(amount = 1) {
      this.rewards.stars += amount
      this.persistPreferences()
    },
    async refreshAll() {
      const [members, events, tasks, lists, products, shoppingLists, recipes, mealPlans] = await Promise.all([
        api.get('/members'),
        api.get('/events'),
        api.get('/tasks'),
        api.get('/lists'),
        api.get('/products'),
        api.get('/shopping-list'),
        api.get('/recipes'),
        api.get('/meal-plans')
      ])

      this.members = members.data
      this.events = events.data
      this.tasks = tasks.data
      this.lists = lists.data
      this.products = products.data
      this.shoppingLists = shoppingLists.data
      this.recipes = recipes.data
      this.mealPlans = mealPlans.data
    }
  }
})
