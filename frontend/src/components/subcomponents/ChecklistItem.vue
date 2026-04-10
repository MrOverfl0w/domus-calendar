<template>
  <label class="check-item">
    <input type="checkbox" :checked="item.done" :disabled="locked" @change="$emit('toggle')" />
    <span>{{ item.title }}</span>
  </label>
</template>

<script setup>
defineProps({ item: Object, locked: Boolean });
defineEmits(['toggle']);
</script>
