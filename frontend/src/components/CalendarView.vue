<template>
  <Dashboard>
    <div class="view-header">
      <div>
        <h3>Calendar</h3>
        <p class="muted">Weather for {{ store.settings.weatherLocation }}</p>
      </div>
      <div class="view-controls">
        <button class="btn" type="button" @click="openCreateModal({}, $event)">Add Event</button>
        <div class="mode-switch">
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

        <div class="period-controls" v-if="selectedMode !== 'schedule'">
          <button class="btn btn-ghost" @click="movePeriod(-1)">Previous</button>
          <span class="period-chip">{{ periodLabel }}</span>
          <button class="btn btn-ghost" @click="movePeriod(1)">Next</button>
          <button class="btn" @click="goToday">Today</button>
        </div>

        <div class="period-controls" v-else>
          <button class="btn" @click="goToday">Today</button>
        </div>
      </div>
    </div>

    <div v-if="createModalOpen && !isEditingEvent" class="quick-create-layer" @click.self="closeCreateModal">
      <div class="quick-create-popover" :style="quickCreateStyle" role="dialog" aria-modal="true" aria-label="Quick add event" @click.stop>
        <div class="quick-create-header">
          <h4>Add Event</h4>
          <button class="btn btn-ghost" type="button" @click="closeCreateModal">Close</button>
        </div>
        <form class="form-grid quick-create-form" @submit.prevent="createEvent">
          <input ref="quickCreateTitleInput" v-model="newEvent.title" type="text" placeholder="Event title" required :disabled="store.settings.parentalLock" />
          <input v-model="newEvent.date" type="date" required :disabled="store.settings.parentalLock" />
          <label>
            <input v-model="newEvent.allDay" type="checkbox" :disabled="store.settings.parentalLock" class="w-auto" />
            All day
          </label>
          <input v-if="!newEvent.allDay" v-model="newEvent.time" type="time" required :disabled="store.settings.parentalLock" />
          <div v-if="!newEvent.allDay" class="duration-field quick-create-duration">
            <input v-model.number="newEvent.durationValue" type="number" min="1" step="1" placeholder="Duration" :disabled="store.settings.parentalLock" />
            <select v-model="newEvent.durationUnit" :disabled="store.settings.parentalLock">
              <option value="minutes">Minutes</option>
              <option value="hours">Hours</option>
            </select>
          </div>
          <div class="quick-create-actions">
            <button class="btn" type="submit" :disabled="store.settings.parentalLock || !newEvent.title || !newEvent.date || (!newEvent.allDay && !newEvent.time)">Add Event</button>
            <button class="btn btn-ghost" type="button" :disabled="store.settings.parentalLock" @click="closeCreateModal">Cancel</button>
          </div>
        </form>
      </div>
    </div>

    <div v-if="isEditingEvent" class="modal-overlay" @click.self="closeEventModal">
      <div class="modal-shell" role="dialog" aria-modal="true" :aria-labelledby="eventModalTitleId">
        <div class="modal-header">
          <h4 :id="eventModalTitleId">{{ isEditingEvent ? 'Edit Event' : 'Add Event' }}</h4>
          <button class="btn btn-ghost" type="button" @click="closeEventModal">Close</button>
        </div>
        <form class="form-grid modal-form">
          <template v-if="isEditingEvent">
            <input v-model="editEvent.title" type="text" placeholder="Event title" required :disabled="store.settings.parentalLock" />
            <input v-model="editEvent.date" type="date" required :disabled="store.settings.parentalLock" />
            <label>
              <input v-model="editEvent.allDay" type="checkbox" :disabled="store.settings.parentalLock" />
              All day
            </label>
            <input v-if="!editEvent.allDay" v-model="editEvent.time" type="time" required :disabled="store.settings.parentalLock" />
            <div v-if="!editEvent.allDay" class="duration-field">
              <input v-model.number="editEvent.durationValue" type="number" min="1" step="1" placeholder="Duration" :disabled="store.settings.parentalLock" />
              <select v-model="editEvent.durationUnit" :disabled="store.settings.parentalLock">
                <option value="minutes">Minutes</option>
                <option value="hours">Hours</option>
              </select>
            </div>
            <label>
              <input v-model="editEvent.useCustomColor" type="checkbox" :disabled="store.settings.parentalLock" />
              Use personalized color
            </label>
            <input v-if="editEvent.useCustomColor" v-model="editEvent.color" type="color" :disabled="store.settings.parentalLock" />
            <select v-model="editEvent.type" :disabled="store.settings.parentalLock">
              <option value="custom">Custom</option>
              <option value="birthday">Birthday</option>
              <option value="birthday-reminder">Birthday Reminder</option>
            </select>
            <div class="member-select-block">
              <div class="member-dropdown">
                <button
                  class="member-dropdown-toggle"
                  type="button"
                  :disabled="store.settings.parentalLock"
                  @click="editMemberOpen = !editMemberOpen"
                >
                  <span>{{ editEvent.assignedMembers.length ? `${editEvent.assignedMembers.length} members selected` : 'Select members' }}</span>
                  <span class="member-dropdown-caret">{{ editMemberOpen ? '▲' : '▼' }}</span>
                </button>
                <div v-if="editMemberOpen" class="member-dropdown-panel">
                  <input
                    v-model="editMemberQuery"
                    class="member-dropdown-search"
                    type="text"
                    placeholder="Search members"
                    :disabled="store.settings.parentalLock"
                  />
                  <button
                    v-for="member in filteredMembers(editMemberQuery, editEvent.assignedMembers)"
                    :key="member.id"
                    class="member-dropdown-option"
                    type="button"
                    :disabled="store.settings.parentalLock"
                    @click="toggleEditEventMember(member.id)"
                  >
                    <span>{{ member.name }}</span>
                    <span class="member-dropdown-check" v-if="editEvent.assignedMembers.includes(member.id)">Selected</span>
                  </button>
                  <p v-if="!filteredMembers(editMemberQuery, editEvent.assignedMembers).length" class="muted member-dropdown-empty">No members match your search.</p>
                </div>
              </div>
              <div class="member-pills" v-if="editEvent.assignedMembers.length">
                <button
                  v-for="memberId in editEvent.assignedMembers"
                  :key="`edit-${memberId}`"
                  class="member-pill"
                  type="button"
                  :disabled="store.settings.parentalLock"
                  @click="removeEditEventMember(memberId)"
                >
                  {{ memberName(memberId) }} x
                </button>
              </div>
            </div>
          </template>
          <div class="modal-actions">
            <button v-if="isEditingEvent" class="btn" type="button" :disabled="store.settings.parentalLock" @click="saveEvent">
              Save Event
            </button>
            <button class="btn btn-ghost" type="button" :disabled="store.settings.parentalLock" @click="closeEventModal">Cancel</button>
          </div>
        </form>
      </div>
    </div>

    <div v-if="selectedMode === 'schedule'" class="calendar-sections">
      <section>
        <h4>Current and Upcoming Agenda</h4>
        <div class="grid">
          <EventCard
            v-for="event in scheduleAgendaEvents"
            :key="event.id"
            :event="event"
            :weather="weatherForEvent(event.date)"
            :locked="store.settings.parentalLock"
            @edit="startEdit"
            @remove="removeEvent"
          />
        </div>
        <p v-if="!scheduleAgendaEvents.length" class="muted">No current or future events.</p>
      </section>
    </div>

    <div v-else-if="selectedMode === 'day'" class="timeline-wrapper tile">
      <h4>Day Timeline</h4>
      <p class="muted">Single-day hourly timeline.</p>
      <div class="timeline-grid timeline-grid-day">
        <div class="timeline-corner">Time</div>
        <div class="timeline-day-header">{{ singleDayLabel(viewDate) }}</div>

        <div class="timeline-time-label timeline-all-day-label">All day</div>
        <div class="timeline-cell timeline-all-day-cell" :class="{ 'is-selected-slot': isSelectedCell(viewDateKey) }" @click.self="openCreateModalForDate(viewDateKey, '', $event, true)">
          <button
            v-for="event in allDayEventsForDay(viewDateKey)"
            :key="event.id"
            class="timeline-event"
            :style="timelineEventStyle(event)"
            :disabled="store.settings.parentalLock"
            @click="startEdit(event)"
          >
            <strong>{{ event.title }}</strong>
            <span>{{ weatherForEvent(event.date) }}</span>
          </button>
        </div>

        <div class="timeline-time-axis" :style="{ height: timelineDayTrackHeight }">
          <div v-for="hour in scheduleHours" :key="`day-hour-${hour}`" class="timeline-time-label timeline-time-label-body">
            {{ hourLabel(hour) }}
          </div>
        </div>
        <div class="timeline-day-track timeline-day-track-single" :style="{ height: timelineDayTrackHeight }" @click.self="openTimedCreateModal(viewDateKey, $event)" @mousemove="updateDayHover($event)" @mouseleave="clearDayHover">
          <div v-if="hoveredDayMinute != null && !createModalOpen" class="timeline-hover-slot timeline-hover-slot-day timeline-hover-slot-preview" :style="hoveredDaySlotStyle" />
          <div v-if="isSelectedTimedSlot(viewDateKey)" class="timeline-hover-slot timeline-hover-slot-day" :style="selectedTimedSlotStyle('day')" />
          <div
            v-for="hour in scheduleHours.slice(1)"
            :key="`day-separator-${hour}`"
            class="timeline-hour-separator"
            :style="{ top: `${dayHourSeparatorTop(hour)}px` }"
          />
          <button
            v-for="event in timedEventsForDay(viewDateKey)"
            :key="event.id"
            class="timeline-event timeline-event-block"
            :style="timelineEventBlockStyle(event)"
            :disabled="store.settings.parentalLock"
            @click="startEdit(event)"
          >
            <strong>{{ event.title }}</strong>
            <span>{{ formatEventTime(event.date, event.durationMinutes) }}</span>
            <span class="timeline-event-duration">{{ formatDurationLabel(event.durationMinutes) }}</span>
          </button>
        </div>
      </div>
    </div>

    <div v-else-if="selectedMode === 'week'" class="timeline-wrapper tile">
      <h4>Week Timeline</h4>
      <p class="muted">Seven-day hourly timeline.</p>

      <div class="timeline-grid">
        <div class="timeline-corner">Time</div>
        <div v-for="day in weekDays" :key="`header-${day.key}`" class="timeline-day-header">
          {{ day.label }}
        </div>

        <div class="timeline-time-label timeline-all-day-label">All day</div>
        <div v-for="day in weekDays" :key="`all-day-${day.key}`" class="timeline-cell" :class="{ 'is-selected-slot': isSelectedCell(day.key) }" @click.self="openCreateModalForDate(day.key, '', $event, true)">
          <button
            v-for="event in allDayEventsForDay(day.key)"
            :key="event.id"
            class="timeline-event"
            :style="timelineEventStyle(event)"
            :disabled="store.settings.parentalLock"
            @click="startEdit(event)"
          >
            <strong>{{ event.title }}</strong>
            <span>{{ weatherForEvent(event.date) }}</span>
          </button>
        </div>

        <div class="timeline-time-axis">
          <div
            v-for="hour in scheduleHours"
            :key="`hour-row-${hour}`"
            class="timeline-time-label timeline-time-label-body"
            :style="{ height: `${weekHourHeight(hour)}px` }"
          >
            {{ hourLabel(hour) }}
          </div>
        </div>
        <div
          v-for="day in weekDays"
          :key="`${day.key}-track`"
          class="timeline-day-track"
          :style="{ gridColumn: day.gridColumn, height: `${weekTimelineTotalHeight}px` }"
          @click.self="openTimedCreateModal(day.key, $event)"
          @mousemove="updateWeekHover(day.key, $event)"
          @mouseleave="clearWeekHover"
        >
          <div v-if="hoveredWeekCell.dayKey === day.key && hoveredWeekCell.hour != null && !createModalOpen" class="timeline-hover-slot timeline-hover-slot-week timeline-hover-slot-preview" :style="hoveredWeekSlotStyle(hoveredWeekCell.hour)" />
          <div v-if="isSelectedTimedSlot(day.key)" class="timeline-hover-slot timeline-hover-slot-week" :style="selectedTimedSlotStyle('week')" />
          <div
            v-for="hour in scheduleHours.slice(1)"
            :key="`${day.key}-separator-${hour}`"
            class="timeline-hour-separator"
            :style="{ top: `${weekHourOffsetForHour(hour)}px` }"
          />
          <button
            v-for="event in timedEventsForDay(day.key)"
            :key="event.id"
            class="timeline-event timeline-event-block"
            :style="timelineWeekEventBlockStyle(event)"
            :disabled="store.settings.parentalLock"
            @click="startEdit(event)"
          >
            <strong>{{ event.title }}</strong>
            <span>{{ formatEventTime(event.date, event.durationMinutes) }}</span>
            <span class="timeline-event-duration">{{ formatDurationLabel(event.durationMinutes) }}</span>
          </button>
        </div>
      </div>
    </div>

    <div v-else class="month-wrapper tile">
      <h4>Month Calendar</h4>
      <p class="muted">Grid view by day.</p>
      <div class="month-grid">
        <div v-for="header in monthHeaders" :key="header" class="month-header">{{ header }}</div>
        <div
          v-for="cell in monthCells"
          :key="cell.key"
          class="month-cell"
          :class="{ 'is-current-month': cell.inCurrentMonth, 'is-selected-slot': isSelectedCell(cell.key) }"
          @click.self="openCreateModalForDate(cell.key, '', $event)"
        >
          <div class="month-day-number">{{ cell.date.getDate() }}</div>
          <button
            v-for="event in eventsForDate(cell.key).slice(0, 4)"
            :key="event.id"
            class="month-event"
            :style="timelineEventStyle(event)"
            :disabled="store.settings.parentalLock"
            @click="startEdit(event)"
          >
            {{ event.title }}
          </button>
          <p v-if="eventsForDate(cell.key).length > 4" class="muted">+{{ eventsForDate(cell.key).length - 4 }} more</p>
        </div>
      </div>
    </div>

  </Dashboard>
</template>

<script setup>
import { computed, nextTick, ref, watch } from 'vue'
import Dashboard from './Dashboard.vue'
import EventCard from './subcomponents/EventCard.vue'
import { useDomusStore } from '../store'
import api from '../services/api'

const store = useDomusStore()
const modes = ['day', 'week', 'month', 'schedule']
const scheduleHours = Array.from({ length: 24 }, (_, hour) => hour)
const monthHeaders = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat']

const createEventTemplate = (date = '', time = '', allDay = false) => ({
  title: '',
  date,
  time,
  allDay,
  durationValue: 1,
  durationUnit: 'hours',
  useCustomColor: false,
  color: '#2C3E50',
  type: 'custom',
  assignedMembers: []
})

const newEvent = ref(createEventTemplate())
const newMemberQuery = ref('')
const newMemberOpen = ref(false)
const createModalOpen = ref(false)
const quickCreatePosition = ref({ top: 120, left: 120 })

const editingEventId = ref('')
const editEvent = ref({
  title: '',
  date: '',
  time: '',
  allDay: false,
  durationValue: 60,
  durationUnit: 'minutes',
  useCustomColor: false,
  color: '#2C3E50',
  type: 'custom',
  assignedMembers: []
})
const editMemberQuery = ref('')
const editMemberOpen = ref(false)
const quickCreateTitleInput = ref(null)

const viewAnchor = ref(new Date())
const selectedMode = computed(() => store.settings.calendarViewMode)
const hoveredDayMinute = ref(null)
const hoveredWeekCell = ref({ dayKey: '', hour: null })
const selectedSlot = ref({ kind: '', dayKey: '', startMinute: 0 })
const quickCreateStyle = computed(() => ({
  top: `${quickCreatePosition.value.top}px`,
  left: `${quickCreatePosition.value.left}px`
}))
const newEventDurationMinutes = computed(() => newEvent.value.allDay ? 0 : durationToMinutes(newEvent.value.durationValue, newEvent.value.durationUnit))

const parseEventDate = (value) => {
  if (!value) {
    return { date: null, hasTime: false }
  }

  if (/^\d{4}-\d{2}-\d{2}$/.test(value)) {
    const [year, month, day] = value.split('-').map(Number)
    return { date: new Date(year, month - 1, day), hasTime: false }
  }

  const parsed = new Date(value)
  if (Number.isNaN(parsed.getTime())) {
    return { date: null, hasTime: false }
  }

  return { date: parsed, hasTime: /T\d{2}:\d{2}/.test(value) }
}

const dateKey = (date) => {
  const year = date.getFullYear()
  const month = `${date.getMonth() + 1}`.padStart(2, '0')
  const day = `${date.getDate()}`.padStart(2, '0')
  return `${year}-${month}-${day}`
}

const composeDateTime = (date, time) => (time ? `${date}T${time}:00` : date)

const clampToMidnight = (date) => {
  const value = new Date(date)
  value.setHours(0, 0, 0, 0)
  return value
}

const clampMinutes = (minutes) => Math.min((24 * 60) - 1, Math.max(0, Math.round(minutes)))

const minutesToTimeValue = (minutes) => {
  const clamped = clampMinutes(minutes)
  const hours = `${Math.floor(clamped / 60)}`.padStart(2, '0')
  const mins = `${clamped % 60}`.padStart(2, '0')
  return `${hours}:${mins}`
}

const timeValueToMinutes = (value) => {
  if (!value || !/^\d{2}:\d{2}$/.test(value)) {
    return null
  }

  const [hours, minutes] = value.split(':').map(Number)
  if (!Number.isFinite(hours) || !Number.isFinite(minutes)) {
    return null
  }

  return clampMinutes((hours * 60) + minutes)
}

const roundMinutesToQuarterHour = (minutes) => Math.round(minutes / 15) * 15
const floorMinutesToHour = (minutes) => Math.floor(Math.max(0, minutes) / 60) * 60

const startOfWeek = (date) => {
  const value = clampToMidnight(date)
  value.setDate(value.getDate() - value.getDay())
  return value
}

const addDays = (date, amount) => {
  const value = new Date(date)
  value.setDate(value.getDate() + amount)
  return value
}

const singleDayLabel = (date) =>
  date.toLocaleDateString(undefined, { weekday: 'long', month: 'short', day: 'numeric' })

const viewDate = computed(() => clampToMidnight(viewAnchor.value))
const viewDateKey = computed(() => dateKey(viewDate.value))

const weekStart = computed(() => startOfWeek(viewDate.value))
const weekDays = computed(() =>
  Array.from({ length: 7 }, (_, offset) => {
    const date = addDays(weekStart.value, offset)
    return {
      date,
      key: dateKey(date),
      gridColumn: `${offset + 2}`,
      label: date.toLocaleDateString(undefined, { weekday: 'short', month: 'short', day: 'numeric' })
    }
  })
)

const monthBase = computed(() => {
  const value = clampToMidnight(viewDate.value)
  value.setDate(1)
  return value
})

const monthCells = computed(() => {
  const first = monthBase.value
  const firstGridDate = addDays(first, -first.getDay())

  return Array.from({ length: 42 }, (_, index) => {
    const date = addDays(firstGridDate, index)
    return {
      date,
      key: dateKey(date),
      inCurrentMonth: date.getMonth() === first.getMonth()
    }
  })
})

const periodLabel = computed(() => {
  if (selectedMode.value === 'month') {
    return monthBase.value.toLocaleDateString(undefined, { month: 'long', year: 'numeric' })
  }

  if (selectedMode.value === 'week') {
    const start = weekStart.value
    const end = addDays(start, 6)
    return `${start.toLocaleDateString(undefined, { month: 'short', day: 'numeric' })} - ${end.toLocaleDateString(undefined, { month: 'short', day: 'numeric' })}`
  }

  return singleDayLabel(viewDate.value)
})

const movePeriod = (direction) => {
  if (selectedMode.value === 'month') {
    const next = new Date(viewAnchor.value)
    next.setMonth(next.getMonth() + direction)
    viewAnchor.value = next
    return
  }

  if (selectedMode.value === 'week') {
    viewAnchor.value = addDays(viewAnchor.value, 7 * direction)
    return
  }

  viewAnchor.value = addDays(viewAnchor.value, direction)
}

const goToday = () => {
  viewAnchor.value = new Date()
}

const focusQuickCreateTitle = async () => {
  await nextTick()
  quickCreateTitleInput.value?.focus?.()
}

const resolveQuickCreatePosition = (triggerEvent) => {
  const popoverWidth = 320
  const popoverHeight = 220
  const margin = 16
  const viewportWidth = typeof window !== 'undefined' ? window.innerWidth : 1280
  const viewportHeight = typeof window !== 'undefined' ? window.innerHeight : 800
  const baseLeft = triggerEvent?.clientX != null ? triggerEvent.clientX - (popoverWidth / 2) : (viewportWidth - popoverWidth) / 2
  const baseTop = triggerEvent?.clientY != null ? triggerEvent.clientY - (popoverHeight / 2) : 120

  return {
    left: Math.min(Math.max(margin, baseLeft), Math.max(margin, viewportWidth - popoverWidth - margin)),
    top: Math.min(Math.max(margin, baseTop), Math.max(margin, viewportHeight - popoverHeight - margin))
  }
}

const openCreateModal = (defaults = {}, triggerEvent = null) => {
  if (store.settings.parentalLock) {
    return
  }

  createModalOpen.value = true
  editingEventId.value = ''
  newMemberOpen.value = false
  newMemberQuery.value = ''
  quickCreatePosition.value = resolveQuickCreatePosition(triggerEvent)
  newEvent.value = createEventTemplate(defaults.date || '', defaults.time || '', Boolean(defaults.allDay))
  void focusQuickCreateTitle()
}

const setSelectedCell = (dayKey) => {
  selectedSlot.value = { kind: 'cell', dayKey, startMinute: 0 }
}

const setSelectedTimedSlot = (dayKey, startMinute) => {
  selectedSlot.value = { kind: 'timed', dayKey, startMinute }
}

const closeCreateModal = () => {
  createModalOpen.value = false
  newMemberOpen.value = false
  newMemberQuery.value = ''
  newEvent.value = createEventTemplate()
  hoveredDayMinute.value = null
  hoveredWeekCell.value = { dayKey: '', hour: null }
  selectedSlot.value = { kind: '', dayKey: '', startMinute: 0 }
}

const openCreateModalForDate = (dateKey, time = '', triggerEvent = null, allDay = false) => {
  setSelectedCell(dateKey)
  openCreateModal({ date: dateKey, time, allDay }, triggerEvent)
}

const openTimedCreateModal = (dateKey, event) => {
  if (store.settings.parentalLock) {
    return
  }

  const target = event?.currentTarget
  if (!target || typeof target.getBoundingClientRect !== 'function') {
    openCreateModalForDate(dateKey, '', event)
    return
  }

  const rect = target.getBoundingClientRect()
  const offsetY = Math.min(Math.max(event.clientY - rect.top, 0), rect.height || 0)
  const isWeekTrack = rect.height > 0 && Math.abs(rect.height - weekTimelineTotalHeight.value) < 2

  if (isWeekTrack) {
    let hour = 0
    for (let candidate = 0; candidate < weekHourHeights.value.length; candidate += 1) {
      const nextOffset = weekHourOffsets.value[candidate + 1]
      if (nextOffset == null || offsetY < nextOffset) {
        hour = candidate
        break
      }
    }

    const hourTop = weekHourOffsetForHour(hour)
    const hourHeight = weekHourHeight(hour) || weekEmptyHourHeight
    const minuteWithinHour = hourHeight > 0 ? ((offsetY - hourTop) / hourHeight) * 60 : 0
    const minuteValue = clampMinutes(floorMinutesToHour(hour * 60 + minuteWithinHour))
    setSelectedTimedSlot(dateKey, minuteValue)
    openCreateModalForDate(dateKey, minutesToTimeValue(minuteValue), event)
    return
  }

  const dayTrackHeight = rect.height || timelineHourHeight * 24
  const minuteValue = clampMinutes(floorMinutesToHour((offsetY / dayTrackHeight) * (24 * 60)))
  setSelectedTimedSlot(dateKey, minuteValue)
  openCreateModalForDate(dateKey, minutesToTimeValue(minuteValue), event)
}

const updateDayHover = (event) => {
  const target = event?.currentTarget
  if (!target || typeof target.getBoundingClientRect !== 'function') {
    return
  }

  const rect = target.getBoundingClientRect()
  const offsetY = Math.min(Math.max(event.clientY - rect.top, 0), rect.height || 0)
  const minuteValue = (offsetY / (rect.height || timelineHourHeight * 24)) * (24 * 60)
  hoveredDayMinute.value = clampMinutes(floorMinutesToHour(minuteValue))
}

const clearDayHover = () => {
  hoveredDayMinute.value = null
}

const isDayHoverHour = (hour) => {
  if (hoveredDayMinute.value == null) {
    return false
  }

  return Math.floor(hoveredDayMinute.value / 60) === hour
}

const updateWeekHover = (dayKey, event) => {
  const target = event?.currentTarget
  if (!target || typeof target.getBoundingClientRect !== 'function') {
    return
  }

  const rect = target.getBoundingClientRect()
  const offsetY = Math.min(Math.max(event.clientY - rect.top, 0), rect.height || 0)

  let hour = 0
  for (let candidate = 0; candidate < weekHourHeights.value.length; candidate += 1) {
    const nextOffset = weekHourOffsets.value[candidate + 1]
    if (nextOffset == null || offsetY < nextOffset) {
      hour = candidate
      break
    }
  }

  hoveredWeekCell.value = { dayKey, hour }
}

const clearWeekHover = () => {
  hoveredWeekCell.value = { dayKey: '', hour: null }
}

const isSelectedCell = (dayKey) => selectedSlot.value.kind === 'cell' && selectedSlot.value.dayKey === dayKey

const activeSelectedTimedSlot = computed(() => {
  if (!createModalOpen.value || isEditingEvent.value || selectedSlot.value.kind !== 'timed' || newEvent.value.allDay) {
    return null
  }

  const formStartMinute = timeValueToMinutes(newEvent.value.time)
  return {
    dayKey: selectedSlot.value.dayKey,
    startMinute: formStartMinute == null ? selectedSlot.value.startMinute : formStartMinute,
    durationMinutes: newEventDurationMinutes.value
  }
})

const isSelectedTimedSlot = (dayKey) => Boolean(activeSelectedTimedSlot.value && activeSelectedTimedSlot.value.dayKey === dayKey)

const hoveredDaySlotStyle = computed(() => {
  if (hoveredDayMinute.value == null) {
    return {}
  }

  return {
    top: `${(hoveredDayMinute.value / 60) * timelineHourHeight + 2}px`,
    height: `${Math.max(timelineHourHeight - 4, 24)}px`
  }
})

const hoveredWeekSlotStyle = (hour) => ({
  top: `${weekHourOffsetForHour(hour) + 2}px`,
  height: `${Math.max(weekHourHeight(hour) - 4, 16)}px`
})

const selectedTimedSlotStyle = (mode) => {
  const selection = activeSelectedTimedSlot.value

  if (!selection) {
    return {}
  }

  if (mode === 'day') {
    return {
      top: `${(selection.startMinute / 60) * timelineHourHeight + 2}px`,
      height: `${Math.max((selection.durationMinutes / 60) * timelineHourHeight - 4, 24)}px`
    }
  }

  const start = selection.startMinute
  const end = clampMinutes(start + selection.durationMinutes)
  return {
    top: `${weekTopForMinute(start) + 2}px`,
    height: `${Math.max(weekTopForMinute(end) - weekTopForMinute(start) - 4, 24)}px`
  }
}

const closeEventModal = () => {
  closeCreateModal()
  cancelEdit()
}

const eventMoment = (event) => {
  const parsed = parseEventDate(event.date)
  const date = parsed.date || new Date(0)
  return { ...parsed, date }
}

const eventsForDate = (key) =>
  [...store.events]
    .filter((event) => {
      const moment = eventMoment(event)
      return dateKey(moment.date) === key
    })
    .sort((a, b) => eventMoment(a).date - eventMoment(b).date)

const memberName = (memberId) =>
  store.members.find((member) => member.id === memberId)?.name || memberId

const filteredMembers = (query, selectedIds) => {
  const normalizedQuery = `${query || ''}`.trim().toLowerCase()
  return store.members.filter((member) => {
    if (selectedIds.includes(member.id)) {
      return true
    }
    if (!normalizedQuery) {
      return true
    }
    return member.name.toLowerCase().includes(normalizedQuery)
  })
}

const toggleNewEventMember = (memberId) => {
  if (!memberId) {
    return
  }

  if (newEvent.value.assignedMembers.includes(memberId)) {
    newEvent.value.assignedMembers = newEvent.value.assignedMembers.filter((id) => id !== memberId)
  } else {
    newEvent.value.assignedMembers.push(memberId)
  }
}

const removeNewEventMember = (memberId) => {
  newEvent.value.assignedMembers = newEvent.value.assignedMembers.filter((id) => id !== memberId)
}

const toggleEditEventMember = (memberId) => {
  if (!memberId) {
    return
  }

  if (editEvent.value.assignedMembers.includes(memberId)) {
    editEvent.value.assignedMembers = editEvent.value.assignedMembers.filter((id) => id !== memberId)
  } else {
    editEvent.value.assignedMembers.push(memberId)
  }
}

const removeEditEventMember = (memberId) => {
  editEvent.value.assignedMembers = editEvent.value.assignedMembers.filter((id) => id !== memberId)
}

const allDayEventsForDay = (key) =>
  eventsForDate(key).filter((event) => Boolean(event?.allDay) || !eventMoment(event).hasTime)

const timedEventsForDay = (key) =>
  eventsForDate(key).filter((event) => {
    const moment = eventMoment(event)
    return moment.hasTime
  })

const minutesSinceMidnight = (date) => date.getHours() * 60 + date.getMinutes()

const timelineHourHeight = 58
const weekActiveHourHeight = 58
const weekEmptyHourHeight = 24

const timelineDayTrackHeight = `${timelineHourHeight * 24}px`

const timedWeekEvents = computed(() =>
  weekDays.value.flatMap((day) => timedEventsForDay(day.key))
)

const eventRangeMinutes = (event) => {
  const moment = eventMoment(event)
  const start = Math.max(0, minutesSinceMidnight(moment.date))
  const duration = Math.max(Number(event?.durationMinutes) || 0, 15)
  const maxMinutes = 24 * 60
  const end = Math.min(start + duration, maxMinutes)
  return { start, end }
}

const hourHasTimedWeekEvents = computed(() => {
  const active = new Set()

  for (const event of timedWeekEvents.value) {
    const range = eventRangeMinutes(event)
    for (let hour = 0; hour < 24; hour += 1) {
      const hourStart = hour * 60
      const hourEnd = hourStart + 60
      if (range.start < hourEnd && range.end > hourStart) {
        active.add(hour)
      }
    }
  }

  return active
})

const weekHourHeights = computed(() =>
  scheduleHours.map((hour) => (hourHasTimedWeekEvents.value.has(hour) ? weekActiveHourHeight : weekEmptyHourHeight))
)

const weekHourOffsets = computed(() => {
  const offsets = []
  let total = 0
  for (let hour = 0; hour < 24; hour += 1) {
    offsets[hour] = total
    total += weekHourHeights.value[hour]
  }
  return offsets
})

const weekTimelineTotalHeight = computed(() =>
  weekHourHeights.value.reduce((sum, height) => sum + height, 0)
)

const weekHourHeight = (hour) => weekHourHeights.value[hour] || weekEmptyHourHeight
const weekHourOffsetForHour = (hour) => weekHourOffsets.value[hour] || 0

const dayHourSeparatorTop = (hour) => hour * timelineHourHeight

const weekTopForMinute = (minute) => {
  const clamped = Math.min(Math.max(0, minute), (24 * 60) - 1)
  const hour = Math.floor(clamped / 60)
  const minuteInHour = clamped % 60
  const hourOffset = weekHourOffsets.value[hour] || 0
  const hourHeight = weekHourHeight(hour)
  return hourOffset + ((minuteInHour / 60) * hourHeight)
}

const scheduleAgendaEvents = computed(() => {
  const now = new Date()
  const todayStart = clampToMidnight(now)
  const currentHourStart = new Date(now)
  currentHourStart.setMinutes(0, 0, 0)

  return [...store.events]
    .filter((event) => {
      const moment = eventMoment(event)
      if (!moment.hasTime) {
        return moment.date >= todayStart
      }
      return moment.date >= currentHourStart
    })
    .sort((a, b) => eventMoment(a).date - eventMoment(b).date)
})

const hexToRgb = (hex) => {
  const value = `${hex || ''}`.trim()
  if (!/^#([0-9a-fA-F]{3}|[0-9a-fA-F]{6})$/.test(value)) {
    return { r: 44, g: 62, b: 80 }
  }

  const normalized = value.length === 4
    ? `#${value[1]}${value[1]}${value[2]}${value[2]}${value[3]}${value[3]}`
    : value

  return {
    r: Number.parseInt(normalized.slice(1, 3), 16),
    g: Number.parseInt(normalized.slice(3, 5), 16),
    b: Number.parseInt(normalized.slice(5, 7), 16)
  }
}

const colorWithAlpha = (color, alpha = 0.7) => {
  const value = `${color || ''}`.trim()
  if (!/^#([0-9a-fA-F]{3}|[0-9a-fA-F]{6})$/.test(value)) {
    return value || `rgba(44, 62, 80, ${alpha})`
  }

  const rgb = hexToRgb(value)
  return `rgba(${rgb.r}, ${rgb.g}, ${rgb.b}, ${alpha})`
}

const paletteForEvent = (event) => {
  const base = (event?.colors || []).filter(Boolean)
  const fallback = base.length ? base : ['#2C3E50']
  const assignedCount = event?.assignedMembers?.length || 0
  const partCount = assignedCount > 1 ? assignedCount : Math.max(fallback.length, 1)

  return Array.from({ length: partCount }, (_, index) => fallback[index % fallback.length])
}

const gradientForPalette = (palette) => {
  if (palette.length === 1) {
    return colorWithAlpha(palette[0])
  }

  const stops = palette.map((color, index) => {
    const position = ((index / (palette.length - 1)) * 100).toFixed(2)
    return `${colorWithAlpha(color)} ${position}%`
  })
  return `linear-gradient(135deg, ${stops.join(', ')})`
}

const timelineEventStyle = (event) => {
  const palette = paletteForEvent(event)
  const durationMinutes = Math.max(Number(event?.durationMinutes) || 0, 15)
  const scaledHeight = Math.max(58, Math.round((durationMinutes / 60) * 58))
  return {
    background: gradientForPalette(palette),
    color: '#1D2430',
    borderLeftColor: 'transparent',
    minHeight: `${scaledHeight}px`
  }
}

const timelineEventBlockStyle = (event) => {
  const range = eventRangeMinutes(event)
  const clampedStart = range.start
  const clampedEnd = range.end
  const top = (clampedStart / 60) * timelineHourHeight
  const height = Math.max(((clampedEnd - clampedStart) / 60) * timelineHourHeight, 28)

  return {
    ...timelineEventStyle(event),
    position: 'absolute',
    left: '6px',
    right: '6px',
    top: `${top}px`,
    height: `${height}px`
  }
}

const timelineWeekEventBlockStyle = (event) => {
  const range = eventRangeMinutes(event)
  const top = weekTopForMinute(range.start)
  const bottom = weekTopForMinute(range.end)
  const height = Math.max(bottom - top, 28)

  return {
    ...timelineEventStyle(event),
    position: 'absolute',
    left: '6px',
    right: '6px',
    top: `${top}px`,
    height: `${height}px`
  }
}

const weatherForEvent = (eventDate) => {
  const parsed = parseEventDate(eventDate)
  const date = parsed.date || new Date()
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

const formatEventTime = (eventDate, durationMinutes = 0, allDay = false) => {
  const parsed = parseEventDate(eventDate)
  if (allDay || !parsed.date || !parsed.hasTime) {
    return 'All day'
  }

  const start = parsed.date.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
  const duration = Number(durationMinutes) || 60
  if (duration <= 0) {
    return start
  }

  const endDate = new Date(parsed.date)
  endDate.setMinutes(endDate.getMinutes() + duration)
  const end = endDate.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
  return `${start} - ${end}`
}

const formatDurationLabel = (durationMinutes) => {
  const minutes = Math.max(Number(durationMinutes) || 0, 0)
  if (!minutes) {
    return 'Duration'
  }

  if (minutes % 60 === 0) {
    const hours = minutes / 60
    return `${hours}h`
  }

  return `${minutes}m`
}

const hourLabel = (hour) => `${`${hour}`.padStart(2, '0')}:00`

const durationToMinutes = (value, unit) => {
  const numericValue = Number(value) || 0
  const minutes = unit === 'hours' ? numericValue * 60 : numericValue
  if (!Number.isFinite(minutes)) {
    return 0
  }

  return Math.max(0, Math.round(minutes))
}

const durationToForm = (durationMinutes, hasTime, allDay = false) => {
  const minutes = Number(durationMinutes) || (hasTime ? 60 : 0)
  if (allDay || !hasTime) {
    return { durationValue: 1, durationUnit: 'hours' }
  }

  if (minutes > 0 && minutes % 60 === 0) {
    return { durationValue: minutes / 60, durationUnit: 'hours' }
  }

  return { durationValue: minutes, durationUnit: 'minutes' }
}

const memberColorsForIds = (memberIds) =>
  [...new Set((memberIds || [])
    .map((memberId) => store.members.find((member) => member.id === memberId)?.color)
    .filter(Boolean)
  )]

const normalizedColorSet = (colors) =>
  [...new Set((colors || []).map((color) => `${color}`.toLowerCase()))].sort()

const useCustomColorForEvent = (event) => {
  if (typeof event?.useCustomColor === 'boolean') {
    return event.useCustomColor
  }

  const memberColors = normalizedColorSet(memberColorsForIds(event?.assignedMembers || []))
  const eventColors = normalizedColorSet(event?.colors || [])

  if (!memberColors.length) {
    return true
  }

  if (!eventColors.length) {
    return false
  }

  if (memberColors.length !== eventColors.length) {
    return true
  }

  return memberColors.some((color, index) => color !== eventColors[index])
}

const applyEditEventFromStoreEvent = (event) => {
  const hasTime = Boolean(event?.date && /T\d{2}:\d{2}/.test(event.date))
  const allDay = Boolean(event?.allDay) || !hasTime
  const duration = durationToForm(event?.durationMinutes, hasTime, allDay)

  editEvent.value = {
    title: event?.title || '',
    date: event?.date ? event.date.slice(0, 10) : '',
    time: hasTime ? event.date.slice(11, 16) : '',
    allDay,
    durationValue: duration.durationValue,
    durationUnit: duration.durationUnit,
    useCustomColor: useCustomColorForEvent(event),
    color: event?.colors?.[0] || '#2C3E50',
    type: event?.type || 'custom',
    assignedMembers: [...(event?.assignedMembers || [])]
  }
}

const resolveEventColors = (assignedMembers, useCustomColor, selectedColor) => {
  if (useCustomColor) {
    return [selectedColor || '#2C3E50']
  }

  const memberColors = memberColorsForIds(assignedMembers)
  return memberColors.length ? memberColors : [selectedColor || '#2C3E50']
}

const editingEventInStore = computed(() =>
  store.events.find((event) => event.id === editingEventId.value)
)
const isEditingEvent = computed(() => Boolean(editingEventId.value))

const buildCreatePayload = () => ({
  title: newEvent.value.title,
  date: newEvent.value.allDay ? newEvent.value.date : composeDateTime(newEvent.value.date, newEvent.value.time),
  durationMinutes: newEvent.value.allDay ? 0 : durationToMinutes(newEvent.value.durationValue, newEvent.value.durationUnit),
  assignedMembers: [...newEvent.value.assignedMembers],
  colors: resolveEventColors(newEvent.value.assignedMembers, newEvent.value.useCustomColor, newEvent.value.color),
  useCustomColor: Boolean(newEvent.value.useCustomColor),
  allDay: Boolean(newEvent.value.allDay),
  type: newEvent.value.type,
  autoGenerated: false
})

const buildEditPayload = (baseEvent) => ({
  ...baseEvent,
  title: editEvent.value.title,
  date: editEvent.value.allDay ? editEvent.value.date : composeDateTime(editEvent.value.date, editEvent.value.time),
  durationMinutes: editEvent.value.allDay ? 0 : durationToMinutes(editEvent.value.durationValue, editEvent.value.durationUnit),
  assignedMembers: [...editEvent.value.assignedMembers],
  colors: resolveEventColors(editEvent.value.assignedMembers, editEvent.value.useCustomColor, editEvent.value.color),
  useCustomColor: Boolean(editEvent.value.useCustomColor),
  allDay: Boolean(editEvent.value.allDay),
  type: editEvent.value.type
})

const createEvent = async () => {
  if (store.settings.parentalLock) {
    return
  }

  if (!newEvent.value.allDay && !newEvent.value.time) {
    return
  }

  await api.post('/events', buildCreatePayload())

  closeCreateModal()
  await store.refreshAll()
}

const removeEvent = async (event) => {
  if (store.settings.parentalLock) {
    return
  }

  if (editingEventId.value === event.id) {
    editingEventId.value = ''
  }

  await api.delete(`/events/${event.id}`)
  await store.refreshAll()
}

const startEdit = (event) => {
  if (store.settings.parentalLock) {
    return
  }

  createModalOpen.value = false
  editingEventId.value = event.id
  applyEditEventFromStoreEvent(event)
  editMemberQuery.value = ''
  editMemberOpen.value = false
}

const cancelEdit = () => {
  editingEventId.value = ''
  editMemberOpen.value = false
  editMemberQuery.value = ''
}

const saveEvent = async () => {
  if (store.settings.parentalLock) {
    return
  }

  if (!editingEventId.value) {
    return
  }

  if (!editEvent.value.title || !editEvent.value.date) {
    return
  }

  if (!editEvent.value.allDay && !editEvent.value.time) {
    return
  }

  const eventInStore = store.events.find((item) => item.id === editingEventId.value)
  const baseEvent = eventInStore || { id: editingEventId.value }

  await api.put(`/events/${editingEventId.value}`, buildEditPayload(baseEvent))

  editingEventId.value = ''
  editMemberOpen.value = false
  editMemberQuery.value = ''
  await store.refreshAll()
}

const eventModalTitleId = computed(() => (isEditingEvent.value ? 'edit-event-title' : 'create-event-title'))

watch(editingEventInStore, (event) => {
  if (!event) {
    return
  }

  applyEditEventFromStoreEvent(event)
  editMemberQuery.value = ''
  editMemberOpen.value = false
})
</script>
