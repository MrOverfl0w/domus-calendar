<template>
  <div class="popup" v-if="open">
    <h4>Prepare {{ recipe?.title }}</h4>
    <button class="btn" :disabled="locked" @click="$emit('confirm')">Confirm</button>
    <button class="btn btn-ghost" @click="$emit('close')">Cancel</button>
  </div>
</template>

<script setup>
defineProps({ open: Boolean, recipe: Object, locked: Boolean });
defineEmits(["confirm", "close"]);
</script>
