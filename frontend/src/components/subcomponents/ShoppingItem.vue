<template>
  <article class="tile">
    <h4>Shopping List {{ index + 1 }}</h4>
    <p>Products: {{ item.productIds?.length || 0 }}</p>
    <p>Manual: {{ item.manualAdded?.join(", ") || "-" }}</p>
    <button class="btn" :disabled="locked" @click="$emit('edit', item)">Edit List</button>
    <button class="btn btn-ghost" :disabled="locked" @click="$emit('remove', item)">Delete List</button>
  </article>
</template>

<script setup>
defineProps({ item: Object, index: Number, locked: Boolean });
defineEmits(['edit', 'remove']);
</script>
