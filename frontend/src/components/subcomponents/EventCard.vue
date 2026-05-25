<template>
  <article
    class="tile event-card"
    :style="eventCardStyle"
  >
    <h4>{{ event.title }}</h4>
    <p>{{ formatEventRange(event.date, event.durationMinutes, event.allDay) }}</p>
    <p class="muted" v-if="formatDurationLabel(event.durationMinutes, event.allDay)">{{ formatDurationLabel(event.durationMinutes, event.allDay) }}</p>
    <p class="muted" v-if="weather">{{ weather }}</p>
    <div class="chips" v-if="event.colors?.length">
      <span
        v-for="(color, index) in event.colors"
        :key="`${event.id || event.title}-color-${index}`"
        class="member-dot"
        :style="{ backgroundColor: color }"
      />
    </div>
    <div class="inline-actions">
      <button class="btn" :disabled="locked" @click="$emit('edit', event)">Edit</button>
      <button class="btn btn-ghost" :disabled="locked" @click="$emit('remove', event)">Delete</button>
    </div>
  </article>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({ event: Object, weather: String, locked: Boolean });
defineEmits(['edit', 'remove']);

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

const formatEventRange = (eventDate, durationMinutes = 0, allDay = false) => {
  if (!eventDate || allDay) {
    return 'All day'
  }

  if (/^\d{4}-\d{2}-\d{2}$/.test(eventDate)) {
    return 'All day'
  }

  const parsedDate = new Date(eventDate)
  if (Number.isNaN(parsedDate.getTime()) || !/T\d{2}:\d{2}/.test(eventDate)) {
    return 'All day'
  }

  const start = parsedDate.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
  const duration = Number(durationMinutes) || 60
  if (duration <= 0) {
    return start
  }

  const endDate = new Date(parsedDate)
  endDate.setMinutes(endDate.getMinutes() + duration)
  const end = endDate.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
  return `${start} - ${end}`
}

const formatDurationLabel = (durationMinutes, allDay = false) => {
  if (allDay) {
    return ''
  }

  const minutes = Math.max(Number(durationMinutes) || 0, 0)
  if (!minutes) {
    return ''
  }

  if (minutes % 60 === 0) {
    const hours = minutes / 60
    return `${hours}h duration`
  }

  return `${minutes}m duration`
}

const eventCardStyle = computed(() => {
  const palette = paletteForEvent(props.event)
  return {
    background: gradientForPalette(palette),
    color: '#1D2430',
    borderLeftColor: 'transparent'
  }
})
</script>
