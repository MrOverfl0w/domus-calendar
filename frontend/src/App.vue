<template>
  <div class="app-shell" :class="{ 'sleep-mode-active': store.isSleepModeNow }">
    <Sidebar />
    <main class="content-area">
      <header class="brand-header">
        <div>
          <h1>Domus Calendar</h1>
          <p>Simplify the day, strengthen the home.</p>
        </div>
        <div class="top-controls">
          <label class="inline-toggle">
            <input
              type="checkbox"
              :checked="store.settings.parentalLock"
              @change="store.setParentalLock($event.target.checked)"
            />
            Parental Lock
          </label>
          <label class="inline-input">
            Sleep Start
            <input type="time" :value="store.settings.sleepStart" @change="setSleepStart" />
          </label>
          <label class="inline-input">
            Sleep End
            <input type="time" :value="store.settings.sleepEnd" @change="setSleepEnd" />
          </label>
          <label class="inline-input">
            Weather Location
            <input type="text" :value="store.settings.weatherLocation" @change="setLocation" />
          </label>
        </div>
      </header>
      <router-view />
    </main>
  </div>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import Sidebar from "./components/Sidebar.vue";
import { useDomusStore } from './store'
import { bootstrapAuth } from './services/api'

const store = useDomusStore()
const sleepStart = ref(store.settings.sleepStart)
const sleepEnd = ref(store.settings.sleepEnd)

const setSleepStart = (event) => {
  sleepStart.value = event.target.value
  store.setSleepWindow(sleepStart.value, sleepEnd.value)
}

const setSleepEnd = (event) => {
  sleepEnd.value = event.target.value
  store.setSleepWindow(sleepStart.value, sleepEnd.value)
}

const setLocation = (event) => {
  store.setWeatherLocation(event.target.value)
}

onMounted(async () => {
  store.hydratePreferences()
  sleepStart.value = store.settings.sleepStart
  sleepEnd.value = store.settings.sleepEnd
  await bootstrapAuth()
  await store.refreshAll()
})
</script>
