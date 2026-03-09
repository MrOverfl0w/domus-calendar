<template>
  <article class="tile">
    <h4>Shopping List {{ index + 1 }}</h4>
    <p>Products: {{ item.productIds?.length || 0 }}</p>
    <p>Manual: {{ item.manualAdded?.join(", ") || "-" }}</p>
  </article>
</template>

<script setup>
defineProps({ item: Object, index: Number });
</script>
