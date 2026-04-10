<template>
  <p>
    <strong>{{ title }}:</strong> {{ names.join(", ") || "-" }}
  </p>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({ title: String, recipes: Array, recipeMap: Object });

const names = computed(() =>
  (props.recipes || []).map((id) => props.recipeMap?.[id] || id)
)
</script>
