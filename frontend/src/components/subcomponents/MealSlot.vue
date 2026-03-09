<template>
  <p>
    <strong>{{ title }}:</strong> {{ recipes?.join(", ") || "-" }}
  </p>
</template>

<script setup>
defineProps({ title: String, recipes: Array });
</script>
