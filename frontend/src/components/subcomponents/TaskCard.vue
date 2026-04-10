<template>
  <article class="tile">
    <h4>{{ task.title }}</h4>
    <p>
      {{ task.timeOfDay }} <span v-if="task.dueTime">- {{ task.dueTime }}</span>
    </p>
    <button class="btn" :disabled="locked" @click="$emit('complete', task)">
      {{ task.completed ? 'Completed' : 'Mark Complete (+1 Star)' }}
    </button>
    <button class="btn" :disabled="locked" @click="$emit('edit', task)">Edit</button>
    <button class="btn btn-ghost" :disabled="locked" @click="$emit('remove', task)">Delete</button>
  </article>
</template>

<script setup>
defineProps({ task: Object, locked: Boolean });
defineEmits(['complete', 'edit', 'remove']);
</script>
