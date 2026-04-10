<template>
  <article
    class="tile"
    :style="{ borderLeftColor: event.colors?.[0] || '#2C3E50' }"
  >
    <h4>{{ event.title }}</h4>
    <p>{{ event.date }}</p>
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
defineProps({ event: Object, weather: String, locked: Boolean });
defineEmits(['edit', 'remove']);
</script>
