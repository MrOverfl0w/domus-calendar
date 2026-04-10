<template>
  <Dashboard>
    <form class="form-grid" @submit.prevent="createEvent">
      <input v-model="newEvent.title" type="text" placeholder="Event title" required :disabled="store.settings.parentalLock" />
      <input v-model="newEvent.date" type="date" required :disabled="store.settings.parentalLock" />
      <input v-model="newEvent.color" type="color" :disabled="store.settings.parentalLock" />
      <select v-model="newEvent.type" :disabled="store.settings.parentalLock">
        <option value="custom">Custom</option>
        <option value="birthday">Birthday</option>
        <option value="birthday-reminder">Birthday Reminder</option>
      </select>
      <input v-model="newEvent.assignedMembers" type="text" placeholder="Assigned member IDs (comma)" :disabled="store.settings.parentalLock" />
      <button class="btn" type="submit" :disabled="store.settings.parentalLock">Add Event</button>
    </form>

    <div class="view-header">
      <div>
        <h3>Calendar</h3>
        <p class="muted">Weather for {{ store.settings.weatherLocation }}</p>
      </div>
      <div class="view-controls">
        <button class="btn" @click="jumpToToday">Today</button>
        <button
          v-for="mode in modes"
          :key="mode"
          class="btn btn-ghost"
          :class="{ 'is-active': selectedMode === mode }"
          @click="store.setCalendarViewMode(mode)"
        >
          {{ mode }}
        </button>
      </div>
    </div>

    <div class="calendar-sections">
      <section v-for="group in groupedEvents" :key="group.label">
        <h4>{{ group.label }}</h4>
        <div class="grid">
          <EventCard
            v-for="event in group.items"
            :key="event.id"
            :event="event"
            :weather="weatherForEvent(event.date)"
            :locked="store.settings.parentalLock"
            @remove="removeEvent"
          />
        </div>
      </section>
    </div>

    <div v-if="selectedMode === 'schedule'" class="schedule-summary tile">
      <h4>Schedule View</h4>
      <p>
        Showing events in chronological order
      </p>
    </div>
  </Dashboard>
</template>

<script setup>
import { computed, ref } from 'vue'
import Dashboard from './Dashboard.vue'
import EventCard from './subcomponents/EventCard.vue'
import { useDomusStore } from '../store'
import api from '../services/api'

const store = useDomusStore()
const modes = ['day', 'week', 'month', 'schedule']
const newEvent = ref({
  title: '',
  date: '',
  color: '#2C3E50',
  type: 'custom',
  assignedMembers: ''
})

const selectedMode = computed(() => store.settings.calendarViewMode)

const dateOnly = (isoDate) => {
  const date = new Date(isoDate)
  date.setHours(0, 0, 0, 0)
  return date
}

const toDayLabel = (dateValue) =>
  dateValue.toLocaleDateString(undefined, { weekday: 'long', month: 'short', day: 'numeric' })

const weekRangeLabel = (dateValue) => {
  const weekStart = new Date(dateValue)
  weekStart.setDate(dateValue.getDate() - dateValue.getDay())
  const weekEnd = new Date(weekStart)
  weekEnd.setDate(weekStart.getDate() + 6)
  return `${weekStart.toLocaleDateString(undefined, { month: 'short', day: 'numeric' })} - ${weekEnd.toLocaleDateString(undefined, { month: 'short', day: 'numeric' })}`
}

const monthLabel = (dateValue) =>
  dateValue.toLocaleDateString(undefined, { month: 'long', year: 'numeric' })

const groupedEvents = computed(() => {
  const sorted = [...store.events].sort((a, b) => new Date(a.date) - new Date(b.date))
  const groups = new Map()

  for (const event of sorted) {
    const dateValue = dateOnly(event.date)
    const labelByMode = {
      day: toDayLabel(dateValue),
      week: `Week ${weekRangeLabel(dateValue)}`,
      month: monthLabel(dateValue),
      schedule: toDayLabel(dateValue)
    }
    const label = labelByMode[selectedMode.value]

    if (!groups.has(label)) {
      groups.set(label, [])
    }
    groups.get(label).push(event)
  }

  return [...groups.entries()].map(([label, items]) => ({ label, items }))
})

const weatherForEvent = (eventDate) => {
  const date = new Date(eventDate)
  const weatherMap = ['Sunny', 'Partly Cloudy', 'Cloudy', 'Rain', 'Sunny', 'Cloudy', 'Breezy']
  const emojiMap = {
    Sunny: 'Sun',
    'Partly Cloudy': 'Cloud Sun',
    Cloudy: 'Cloud',
    Rain: 'Rain',
    Breezy: 'Wind'
  }
  const condition = weatherMap[date.getDay()]
  return `${emojiMap[condition]} ${condition}`
}

const jumpToToday = () => {
  const today = new Date().toLocaleDateString(undefined, { weekday: 'long', month: 'short', day: 'numeric' })
  const section = [...document.querySelectorAll('.calendar-sections h4')].find((el) =>
    el.textContent.includes(today)
  )
  section?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

const createEvent = async () => {
  if (store.settings.parentalLock) {
    return
  }

  await api.post('/events', {
    title: newEvent.value.title,
    date: newEvent.value.date,
    assignedMembers: newEvent.value.assignedMembers
      .split(',')
      .map((item) => item.trim())
      .filter(Boolean),
    colors: [newEvent.value.color],
    type: newEvent.value.type,
    autoGenerated: false
  })

  newEvent.value = { title: '', date: '', color: '#2C3E50', type: 'custom', assignedMembers: '' }
  await store.refreshAll()
}

const removeEvent = async (event) => {
  if (store.settings.parentalLock) {
    return
  }
  await api.delete(`/events/${event.id}`)
  await store.refreshAll()
}
</script>
